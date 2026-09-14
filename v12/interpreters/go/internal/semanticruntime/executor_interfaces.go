package semanticruntime

import (
	"fmt"
	"strings"

	"able/interpreter-go/internal/semanticabi"
)

func (executor *Executor) selectInterfaceUpcast(
	value executionValue,
	methodName string,
	candidates []uint32,
) (uint32, error) {
	actual, err := executor.interfaceReceiverTypeName(value)
	if err != nil {
		return 0, err
	}
	actual = baseTypeName(actual)
	found := semanticabi.NoIndex
	foundScore := -1
	for _, candidate := range candidates {
		if int(candidate) >= len(executor.program.Upcasts) {
			continue
		}
		record := executor.program.Upcasts[candidate]
		source := executor.symbol(
			executor.program.Types[record.SourceType].Name,
		)
		score := -1
		for _, member := range strings.Split(source, "|") {
			if baseTypeName(member) != actual {
				continue
			}
			score = 1
			if baseTypeName(source) == actual {
				score = 2
			}
			break
		}
		if score < 0 {
			continue
		}
		hasMethod := false
		for method := record.MethodStart; method < record.MethodStart+record.MethodCount; method++ {
			if executor.symbol(
				executor.program.UpcastMethods[method].Name,
			) == methodName {
				hasMethod = true
				break
			}
		}
		if !hasMethod {
			continue
		}
		if score > foundScore {
			found = candidate
			foundScore = score
			continue
		}
		if score == foundScore && found != candidate &&
			!executor.equivalentInterfaceUpcasts(found, candidate) {
			return 0, fmt.Errorf(
				"ambiguous frozen interface upcast for %s.%s",
				actual,
				methodName,
			)
		}
	}
	if found == semanticabi.NoIndex {
		return 0, fmt.Errorf(
			"no frozen interface upcast accepts %s.%s",
			actual,
			methodName,
		)
	}
	return found, nil
}

func (executor *Executor) interfaceReceiverTypeName(value executionValue) (string, error) {
	switch value.tag() {
	case semanticabi.TagKindString:
		return "String", nil
	case semanticabi.TagKindBool:
		return "bool", nil
	case semanticabi.TagKindChar:
		return "char", nil
	case semanticabi.TagKindNil:
		return "nil", nil
	case semanticabi.TagKindInteger:
		spec := integerKind(value.aux())
		if spec.signed {
			return fmt.Sprintf("i%d", spec.bits), nil
		}
		return fmt.Sprintf("u%d", spec.bits), nil
	case semanticabi.TagKindFloat:
		if value.aux()&^semanticabi.CellAuxIndirect == 1 {
			return "f32", nil
		}
		return "f64", nil
	case semanticabi.TagKindHashMap:
		return "HashMap", nil
	case semanticabi.TagKindHasher:
		return "Hasher", nil
	default:
		return executor.nominalName(value)
	}
}

func (executor *Executor) equivalentInterfaceUpcasts(left, right uint32) bool {
	if int(left) >= len(executor.program.Upcasts) || int(right) >= len(executor.program.Upcasts) {
		return false
	}
	a := executor.program.Upcasts[left]
	b := executor.program.Upcasts[right]
	if a.SourceType != b.SourceType || a.TargetType != b.TargetType ||
		a.InterfaceDefinition != b.InterfaceDefinition ||
		a.MethodCount != b.MethodCount || a.TypeArgumentCount != b.TypeArgumentCount {
		return false
	}
	for offset := uint32(0); offset < a.MethodCount; offset++ {
		leftMethod := executor.program.UpcastMethods[a.MethodStart+offset]
		rightMethod := executor.program.UpcastMethods[b.MethodStart+offset]
		if leftMethod != rightMethod {
			return false
		}
	}
	for offset := uint32(0); offset < a.TypeArgumentCount; offset++ {
		if executor.program.UpcastTypeArguments[a.TypeArgumentStart+offset] !=
			executor.program.UpcastTypeArguments[b.TypeArgumentStart+offset] {
			return false
		}
	}
	return true
}

func (executor *Executor) programUpcast(
	caller uint32,
	initializer uint32,
	site uint32,
) (uint32, error) {
	found := semanticabi.NoIndex
	for index, record := range executor.program.Upcasts {
		if record.OwnerFunction != caller ||
			record.OwnerInitializer != initializer ||
			record.Site != site {
			continue
		}
		if found != semanticabi.NoIndex {
			return 0, fmt.Errorf(
				"semanticruntime: ambiguous interface upcast site %d",
				site,
			)
		}
		found = uint32(index)
	}
	if found == semanticabi.NoIndex {
		return 0, fmt.Errorf(
			"semanticruntime: interface upcast site %d is not frozen",
			site,
		)
	}
	return found, nil
}

func (executor *Executor) interfaceDefinitionCell(
	definition uint32,
) (semanticabi.Cell, error) {
	if cell, ok := executor.interfaceDefinitions[definition]; ok {
		return cell, nil
	}
	if int(definition) >= len(executor.program.Definitions) ||
		executor.program.Definitions[definition].Kind !=
			semanticabi.ProgramDefinitionInterface {
		return semanticabi.Cell{}, fmt.Errorf(
			"semanticruntime: interface definition %d is invalid",
			definition,
		)
	}
	record := executor.program.Definitions[definition]
	qualified := executor.symbol(record.Name)
	if packageName := executor.symbol(record.Package); packageName != "" {
		qualified = packageName + "." + qualified
	}
	fields, err := NewFields(semanticabi.LayoutInterfaceDefinition)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetScalar(
		semanticabi.LayoutInterfaceDefinition,
		fields,
		"definition",
		uint64(definition),
	); err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetObjects(
		semanticabi.LayoutInterfaceDefinition,
		fields,
		"environment",
		0,
	); err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetBytes(
		semanticabi.LayoutInterfaceDefinition,
		fields,
		"qualified_name",
		[]byte(qualified),
	); err != nil {
		return semanticabi.Cell{}, err
	}
	object, err := executor.allocateLayout(
		semanticabi.LayoutInterfaceDefinition,
		fields,
	)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	cell, err := semanticabi.ReferenceCell(
		semanticabi.TagKindInterfaceDefinition,
		definition+1,
		object,
	)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	executor.interfaceDefinitions[definition] = cell
	return cell, nil
}

func (executor *Executor) interfaceMethodCell(
	function uint32,
) (semanticabi.Cell, error) {
	if int(function) >= len(executor.program.Functions) ||
		executor.functions[function] == nil {
		return semanticabi.Cell{}, fmt.Errorf(
			"semanticruntime: interface method function %d is not executable",
			function,
		)
	}
	fields, err := NewFields(semanticabi.LayoutFunction)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetScalar(
		semanticabi.LayoutFunction,
		fields,
		"declaration",
		uint64(function)+1,
	); err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetObjects(
		semanticabi.LayoutFunction,
		fields,
		"environment",
		0,
	); err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetObjects(
		semanticabi.LayoutFunction,
		fields,
		"method_set",
		0,
	); err != nil {
		return semanticabi.Cell{}, err
	}
	object, err := executor.allocateLayout(
		semanticabi.LayoutFunction,
		fields,
	)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return executor.instance.Heap().Cell(
		semanticabi.TagKindFunction,
		object,
	)
}

func (executor *Executor) interfaceUpcast(
	value executionValue,
	upcast uint32,
) (executionValue, error) {
	if int(upcast) >= len(executor.program.Upcasts) {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: interface upcast %d is outside program",
			upcast,
		)
	}
	record := executor.program.Upcasts[upcast]

	// The definition and method cells are not independently visible in a
	// frame while the existential is being assembled. Defer collection until
	// the completed InterfaceValue can be stored in its destination register.
	executor.collectionDeferrals++
	defer func() { executor.collectionDeferrals-- }()

	underlying, err := executor.materializeValue(value)
	if err != nil {
		return executionValue{}, err
	}
	definition, err := executor.interfaceDefinitionCell(
		record.InterfaceDefinition,
	)
	if err != nil {
		return executionValue{}, err
	}
	methods := make([]semanticabi.Cell, 0, record.MethodCount)
	for index := record.MethodStart; index < record.MethodStart+record.MethodCount; index++ {
		method := executor.program.UpcastMethods[index]
		var cell semanticabi.Cell
		var cellErr error
		if method.Flags&semanticabi.ProgramUpcastMethodBuiltin != 0 {
			cell, cellErr = semanticabi.ImmediateCell(
				semanticabi.TagKindVoid, 0, 0,
			)
		} else {
			cell, cellErr = executor.interfaceMethodCell(method.Function)
		}
		if cellErr != nil {
			return executionValue{}, cellErr
		}
		methods = append(methods, cell)
	}
	return executor.newInterfaceValue(
		record.InterfaceDefinition,
		upcast,
		definition,
		underlying,
		methods,
	)
}

func (executor *Executor) newInterfaceValue(
	interfaceDefinition uint32,
	upcast uint32,
	definition semanticabi.Cell,
	underlying semanticabi.Cell,
	methods []semanticabi.Cell,
) (executionValue, error) {
	fields, err := NewFields(semanticabi.LayoutInterfaceValue)
	if err != nil {
		return executionValue{}, err
	}
	if err := SetObjects(
		semanticabi.LayoutInterfaceValue,
		fields,
		"interface",
		semanticabi.ObjectID(definition.Payload),
	); err != nil {
		return executionValue{}, err
	}
	if err := SetCells(
		semanticabi.LayoutInterfaceValue,
		fields,
		"underlying",
		underlying,
	); err != nil {
		return executionValue{}, err
	}
	if err := SetCells(
		semanticabi.LayoutInterfaceValue,
		fields,
		"methods",
		methods...,
	); err != nil {
		return executionValue{}, err
	}
	if err := SetScalar(
		semanticabi.LayoutInterfaceValue,
		fields,
		"type_arguments",
		uint64(upcast)+1,
	); err != nil {
		return executionValue{}, err
	}
	object, err := executor.allocateLayout(
		semanticabi.LayoutInterfaceValue,
		fields,
	)
	if err != nil {
		return executionValue{}, err
	}
	cell, err := semanticabi.ReferenceCell(
		semanticabi.TagKindInterfaceValue,
		interfaceDefinition+1,
		object,
	)
	return executionCell(cell), err
}

func (executor *Executor) interfaceValueRecord(
	value executionValue,
) (
	semanticabi.ProgramUpcast,
	semanticabi.ObjectID,
	semanticabi.Cell,
	[]semanticabi.Cell,
	uint32,
	error,
) {
	if value.tag() != semanticabi.TagKindInterfaceValue {
		return semanticabi.ProgramUpcast{}, 0, semanticabi.Cell{}, nil, 0,
			fmt.Errorf("semanticruntime: value is not an interface existential")
	}
	objectID := semanticabi.ObjectID(value.payload())
	object, _, err := executor.instance.Heap().resolveImmutableLayout(
		objectID,
		semanticabi.LayoutInterfaceValue,
	)
	if err != nil {
		return semanticabi.ProgramUpcast{}, 0, semanticabi.Cell{}, nil, 0, err
	}
	if object == nil ||
		len(object.Fields) != 4 ||
		len(object.Fields[0].Objects) != 1 ||
		len(object.Fields[1].Cells) != 1 ||
		object.Fields[3].Scalar == 0 {
		return semanticabi.ProgramUpcast{}, 0, semanticabi.Cell{}, nil, 0,
			fmt.Errorf("semanticruntime: malformed InterfaceValue")
	}
	upcast := uint32(object.Fields[3].Scalar - 1)
	if int(upcast) >= len(executor.program.Upcasts) {
		return semanticabi.ProgramUpcast{}, 0, semanticabi.Cell{}, nil, 0,
			fmt.Errorf(
				"semanticruntime: InterfaceValue upcast %d is outside program",
				upcast,
			)
	}
	return executor.program.Upcasts[upcast],
		object.Fields[0].Objects[0],
		object.Fields[1].Cells[0],
		object.Fields[2].Cells,
		upcast,
		nil
}

func (executor *Executor) invokeInterfaceMember(
	receiver executionValue,
	name string,
	arguments []executionValue,
) (executionValue, error) {
	record, definition, underlying, methods, upcast, err :=
		executor.interfaceValueRecord(receiver)
	if err != nil {
		return executionValue{}, err
	}
	methodOffset := semanticabi.NoIndex
	for offset := uint32(0); offset < record.MethodCount; offset++ {
		method := executor.program.UpcastMethods[record.MethodStart+offset]
		if executor.symbol(method.Name) == name {
			methodOffset = offset
			break
		}
	}
	if methodOffset == semanticabi.NoIndex ||
		int(methodOffset) >= len(methods) {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: interface has no method %s",
			name,
		)
	}
	method := executor.program.UpcastMethods[record.MethodStart+methodOffset]
	callArguments := append([]executionValue(nil), arguments...)
	if len(callArguments) == 0 {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: interface method %s has no receiver",
			name,
		)
	}
	var result executionValue
	if method.Flags&semanticabi.ProgramUpcastMethodBuiltin != 0 {
		result, err = executor.invokeBuiltinInterfaceMethod(
			name,
			executionCell(underlying),
			callArguments[1:],
		)
	} else {
		functionObject, _, resolveErr := executor.instance.Heap().resolveImmutableLayout(
			semanticabi.ObjectID(methods[methodOffset].Payload),
			semanticabi.LayoutFunction,
		)
		if resolveErr != nil {
			return executionValue{}, resolveErr
		}
		if methods[methodOffset].Tag != semanticabi.TagKindFunction ||
			functionObject == nil ||
			len(functionObject.Fields) == 0 ||
			functionObject.Fields[0].Scalar != uint64(method.Function)+1 {
			return executionValue{}, fmt.Errorf(
				"semanticruntime: malformed interface method %s",
				name,
			)
		}
		if method.Flags&semanticabi.ProgramUpcastMethodDefault != 0 {
			callArguments[0] = receiver
		} else {
			callArguments[0] = executionCell(underlying)
		}
		result, err = executor.callFunction(method.Function, callArguments)
	}
	if err != nil {
		return executionValue{}, err
	}
	if method.Flags&semanticabi.ProgramUpcastMethodReturnsSelf == 0 {
		return result, nil
	}
	if result == receiver ||
		result == executionCell(underlying) {
		return receiver, nil
	}
	if result.tag() == semanticabi.TagKindInterfaceValue {
		_, _, resultUnderlying, _, _, resultErr :=
			executor.interfaceValueRecord(result)
		if resultErr != nil {
			return executionValue{}, resultErr
		}
		result = executionCell(resultUnderlying)
	}
	materialized, err := executor.materializeValue(result)
	if err != nil {
		return executionValue{}, err
	}
	definitionCell, err := semanticabi.ReferenceCell(
		semanticabi.TagKindInterfaceDefinition,
		record.InterfaceDefinition+1,
		definition,
	)
	if err != nil {
		return executionValue{}, err
	}
	executor.collectionDeferrals++
	defer func() { executor.collectionDeferrals-- }()
	return executor.newInterfaceValue(
		record.InterfaceDefinition,
		upcast,
		definitionCell,
		materialized,
		methods,
	)
}

func (executor *Executor) invokeBuiltinInterfaceMethod(
	name string,
	receiver executionValue,
	arguments []executionValue,
) (executionValue, error) {
	if len(arguments) != 0 {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: builtin interface method %s expects no arguments",
			name,
		)
	}
	switch name {
	case "clone":
		return receiver, nil
	case "to_string":
		formatted, err := executor.formatValue(receiver)
		if err != nil {
			return executionValue{}, err
		}
		cell, err := executor.newString(formatted)
		return executionCell(cell), err
	default:
		return executionValue{}, fmt.Errorf(
			"semanticruntime: unsupported builtin interface method %s",
			name,
		)
	}
}
