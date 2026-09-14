package semanticruntime

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func preflightIndexModel(program indexModelProgram) (indexModelPreflight, error) {
	if err := validateIndexModel(program); err != nil {
		return indexModelPreflight{}, err
	}
	result := indexModelPreflight{Executable: 1}
	for _, site := range program.Sites {
		if site.Flags&indexModelSiteDynamic != 0 {
			result.DynamicSites++
			result.Executable = 0
		} else {
			result.StaticSites++
		}
	}
	return result, nil
}

func validateIndexModel(program indexModelProgram) error {
	functions := make(map[uint32]indexModelFunction)
	for _, function := range program.Functions {
		if function.ID == 0 ||
			function.ProtocolID < indexModelProtocolIndex ||
			function.ProtocolID > indexModelProtocolIndexMut ||
			function.RegisterCount < function.ParameterCount ||
			functions[function.ID].ID != 0 {
			return fmt.Errorf("index model: invalid function %d", function.ID)
		}
		functions[function.ID] = function
		for _, instruction := range function.Code {
			if instruction.Opcode < indexModelLoad ||
				instruction.Opcode > indexModelReturn {
				return fmt.Errorf("index model: invalid opcode %d", instruction.Opcode)
			}
		}
	}
	expressions := make(map[uint32]bool)
	for _, expression := range program.Expressions {
		if expression.ID == 0 ||
			expression.Opcode < indexModelLoadState ||
			expression.Opcode > indexModelStoreStateImmediate ||
			expressions[expression.ID] {
			return fmt.Errorf("index model: invalid expression %d", expression.ID)
		}
		expressions[expression.ID] = true
	}
	sites := make(map[uint32]bool)
	for _, site := range program.Sites {
		if site.ID == 0 || sites[site.ID] ||
			site.Mode < indexModelRead ||
			site.Mode > indexModelCompoundAdd ||
			!expressions[site.ReceiverExpression] ||
			!expressions[site.KeyExpression] {
			return fmt.Errorf("index model: invalid site %d", site.ID)
		}
		sites[site.ID] = true
		if site.Flags&indexModelSiteDynamic != 0 {
			continue
		}
		if site.Mode != indexModelRead && !expressions[site.ValueExpression] {
			return fmt.Errorf("index model: site %d has no value expression", site.ID)
		}
		get := functions[site.GetTarget]
		if get.ProtocolID != indexModelProtocolIndex ||
			!indexModelTargetMatches(get, site) {
			return fmt.Errorf("index model: site %d has invalid get target", site.ID)
		}
		if site.Mode != indexModelRead {
			set := functions[site.SetTarget]
			if set.ProtocolID != indexModelProtocolIndexMut ||
				!indexModelTargetMatches(set, site) {
				return fmt.Errorf("index model: site %d has invalid set target", site.ID)
			}
		}
	}
	return nil
}

func indexModelTargetMatches(
	function indexModelFunction,
	site indexModelSite,
) bool {
	return function.ID != 0 &&
		function.ReceiverTypeID == site.ReceiverTypeID &&
		function.KeyTypeID == site.KeyTypeID &&
		function.ValueTypeID == site.ValueTypeID
}

func encodeIndexModel(program indexModelProgram) ([]byte, error) {
	if err := validateIndexModel(program); err != nil {
		return nil, err
	}
	var result bytes.Buffer
	result.WriteString("AIM1")
	writeIndexModelU32(
		&result,
		uint32(len(program.Functions)),
		uint32(len(program.Expressions)),
		uint32(len(program.Sites)),
	)
	for _, function := range program.Functions {
		writeIndexModelU32(
			&result,
			function.ID,
			function.ProtocolID,
			function.ReceiverTypeID,
			function.KeyTypeID,
			function.ValueTypeID,
			function.ParameterCount,
			function.RegisterCount,
			uint32(len(function.Code)),
		)
		for _, instruction := range function.Code {
			result.WriteByte(byte(instruction.Opcode))
			writeIndexModelU32(&result, uint32(len(instruction.Operands)))
			writeIndexModelU32(&result, instruction.Operands...)
		}
	}
	for _, expression := range program.Expressions {
		writeIndexModelU32(
			&result,
			expression.ID,
			uint32(expression.Opcode),
			expression.StateSlot,
		)
		_ = binary.Write(&result, binary.LittleEndian, expression.Immediate)
	}
	for _, site := range program.Sites {
		writeIndexModelU32(
			&result,
			site.ID,
			uint32(site.Mode),
			site.ReceiverTypeID,
			site.KeyTypeID,
			site.ValueTypeID,
			site.ResultTypeID,
			site.ReceiverExpression,
			site.KeyExpression,
			site.ValueExpression,
			site.GetTarget,
			site.SetTarget,
			site.Flags,
		)
	}
	return result.Bytes(), nil
}

func decodeIndexModel(encoded []byte) (indexModelProgram, error) {
	reader := bytes.NewReader(encoded)
	magic := make([]byte, 4)
	if _, err := reader.Read(magic); err != nil || string(magic) != "AIM1" {
		return indexModelProgram{}, fmt.Errorf("index model: invalid encoding")
	}
	counts, err := readIndexModelU32(reader, 3)
	if err != nil {
		return indexModelProgram{}, err
	}
	result := indexModelProgram{
		Functions:   make([]indexModelFunction, counts[0]),
		Expressions: make([]indexModelExpression, counts[1]),
		Sites:       make([]indexModelSite, counts[2]),
	}
	for index := range result.Functions {
		values, err := readIndexModelU32(reader, 8)
		if err != nil {
			return indexModelProgram{}, err
		}
		function := &result.Functions[index]
		function.ID, function.ProtocolID = values[0], values[1]
		function.ReceiverTypeID, function.KeyTypeID = values[2], values[3]
		function.ValueTypeID = values[4]
		function.ParameterCount, function.RegisterCount = values[5], values[6]
		function.Code = make([]indexModelInstruction, values[7])
		for instructionIndex := range function.Code {
			opcode, err := reader.ReadByte()
			if err != nil {
				return indexModelProgram{}, err
			}
			operandCount, err := readIndexModelU32(reader, 1)
			if err != nil {
				return indexModelProgram{}, err
			}
			operands, err := readIndexModelU32(reader, int(operandCount[0]))
			if err != nil {
				return indexModelProgram{}, err
			}
			function.Code[instructionIndex] = indexModelInstruction{
				Opcode:   indexModelOpcode(opcode),
				Operands: operands,
			}
		}
	}
	for index := range result.Expressions {
		values, err := readIndexModelU32(reader, 3)
		if err != nil {
			return indexModelProgram{}, err
		}
		result.Expressions[index].ID = values[0]
		result.Expressions[index].Opcode = indexModelExpressionOpcode(values[1])
		result.Expressions[index].StateSlot = values[2]
		if err := binary.Read(
			reader,
			binary.LittleEndian,
			&result.Expressions[index].Immediate,
		); err != nil {
			return indexModelProgram{}, err
		}
	}
	for index := range result.Sites {
		values, err := readIndexModelU32(reader, 12)
		if err != nil {
			return indexModelProgram{}, err
		}
		site := &result.Sites[index]
		site.ID, site.Mode = values[0], indexModelSiteMode(values[1])
		site.ReceiverTypeID, site.KeyTypeID = values[2], values[3]
		site.ValueTypeID, site.ResultTypeID = values[4], values[5]
		site.ReceiverExpression, site.KeyExpression = values[6], values[7]
		site.ValueExpression, site.GetTarget = values[8], values[9]
		site.SetTarget, site.Flags = values[10], values[11]
	}
	if reader.Len() != 0 {
		return indexModelProgram{}, fmt.Errorf("index model: trailing bytes")
	}
	if err := validateIndexModel(result); err != nil {
		return indexModelProgram{}, err
	}
	return result, nil
}

func writeIndexModelU32(buffer *bytes.Buffer, values ...uint32) {
	for _, value := range values {
		_ = binary.Write(buffer, binary.LittleEndian, value)
	}
}

func readIndexModelU32(reader *bytes.Reader, count int) ([]uint32, error) {
	result := make([]uint32, count)
	for index := range result {
		if err := binary.Read(reader, binary.LittleEndian, &result[index]); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func assertIndexModelFieldKinds(t *testing.T) {
	t.Helper()
	for _, model := range []reflect.Type{
		reflect.TypeOf(indexModelInstruction{}),
		reflect.TypeOf(indexModelFunction{}),
		reflect.TypeOf(indexModelExpression{}),
		reflect.TypeOf(indexModelSite{}),
		reflect.TypeOf(indexModelProgram{}),
		reflect.TypeOf(indexModelPreflight{}),
	} {
		for index := 0; index < model.NumField(); index++ {
			field := model.Field(index)
			kind := field.Type.Kind()
			if kind == reflect.Uint8 ||
				kind == reflect.Uint32 ||
				kind == reflect.Uint64 {
				continue
			}
			if kind == reflect.Slice {
				element := field.Type.Elem()
				if element.Kind() == reflect.Uint32 ||
					element == reflect.TypeOf(indexModelInstruction{}) ||
					element == reflect.TypeOf(indexModelFunction{}) ||
					element == reflect.TypeOf(indexModelExpression{}) ||
					element == reflect.TypeOf(indexModelSite{}) {
					continue
				}
			}
			t.Fatalf(
				"field %s.%s admits a non-image carrier: %s",
				model.Name(),
				field.Name,
				field.Type,
			)
		}
	}
}

func newIndexModelExecutor(
	t *testing.T,
	program indexModelProgram,
	receiverType uint32,
	values ...uint64,
) (*indexModelExecutor, RootID) {
	t.Helper()
	heap := NewHeap()
	elements := make([]semanticabi.Cell, len(values))
	for index, value := range values {
		elements[index] = indexModelInteger(value)
	}
	receiver := mustIndexModelNominal(t, heap, receiverType, elements...)
	state := mustIndexModelNominal(
		t,
		heap,
		indexModelStateType,
		receiver,
		receiver,
		indexModelInteger(0),
	)
	root, err := heap.Roots().Open(RootFrames, state)
	if err != nil {
		t.Fatal(err)
	}
	return &indexModelExecutor{
		heap: heap, program: program, state: state,
		stats: indexModelStats{ExpressionCounts: make(map[uint32]uint64)},
	}, root
}

func mustIndexModelNominal(
	t *testing.T,
	heap *Heap,
	definitionID uint32,
	values ...semanticabi.Cell,
) semanticabi.Cell {
	t.Helper()
	definition, err := allocate(
		heap,
		semanticabi.LayoutStructDefinition,
		func(fields []FieldValue) error {
			if err := SetScalar(
				semanticabi.LayoutStructDefinition,
				fields,
				"definition",
				uint64(definitionID),
			); err != nil {
				return err
			}
			return SetBytes(
				semanticabi.LayoutStructDefinition,
				fields,
				"field_names",
				nil,
			)
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	instance, err := allocate(
		heap,
		semanticabi.LayoutStructInstance,
		func(fields []FieldValue) error {
			if err := SetObjects(
				semanticabi.LayoutStructInstance,
				fields,
				"definition",
				definition,
			); err != nil {
				return err
			}
			if err := SetCells(
				semanticabi.LayoutStructInstance,
				fields,
				"fields",
				values...,
			); err != nil {
				return err
			}
			return SetScalar(
				semanticabi.LayoutStructInstance,
				fields,
				"type_arguments",
				0,
			)
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	cell, err := heap.Cell(semanticabi.TagKindStructInstance, instance)
	if err != nil {
		t.Fatal(err)
	}
	return cell
}

func indexModelNominalType(
	heap *Heap,
	value semanticabi.Cell,
) (uint32, error) {
	if value.Tag != semanticabi.TagKindStructInstance {
		return 0, fmt.Errorf("index model: receiver is not a nominal instance")
	}
	instance, err := heap.Resolve(semanticabi.ObjectID(value.Payload))
	if err != nil {
		return 0, err
	}
	definitionField, err := fieldIndex(
		semanticabi.LayoutStructInstance,
		instance.Fields,
		"definition",
		semanticabi.FieldObject,
	)
	if err != nil {
		return 0, err
	}
	definition, err := heap.Resolve(instance.Fields[definitionField].Objects[0])
	if err != nil {
		return 0, err
	}
	idField, err := fieldIndex(
		semanticabi.LayoutStructDefinition,
		definition.Fields,
		"definition",
		semanticabi.FieldScalar,
	)
	if err != nil {
		return 0, err
	}
	return uint32(definition.Fields[idField].Scalar), nil
}

func indexModelNominalLength(
	heap *Heap,
	value semanticabi.Cell,
) (int, error) {
	if value.Tag != semanticabi.TagKindStructInstance {
		return 0, fmt.Errorf("index model: receiver is not a nominal instance")
	}
	instance, err := heap.Resolve(semanticabi.ObjectID(value.Payload))
	if err != nil {
		return 0, err
	}
	field, err := fieldIndex(
		semanticabi.LayoutStructInstance,
		instance.Fields,
		"fields",
		semanticabi.FieldCells,
	)
	if err != nil {
		return 0, err
	}
	return len(instance.Fields[field].Cells), nil
}

func indexModelNominalField(
	heap *Heap,
	value semanticabi.Cell,
	index uint32,
) (semanticabi.Cell, error) {
	if value.Tag != semanticabi.TagKindStructInstance {
		return semanticabi.Cell{}, fmt.Errorf(
			"index model: receiver is not a nominal instance",
		)
	}
	instance, err := heap.Resolve(semanticabi.ObjectID(value.Payload))
	if err != nil {
		return semanticabi.Cell{}, err
	}
	field, err := fieldIndex(
		semanticabi.LayoutStructInstance,
		instance.Fields,
		"fields",
		semanticabi.FieldCells,
	)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if int(index) >= len(instance.Fields[field].Cells) {
		return semanticabi.Cell{}, fmt.Errorf("index model: index %d out of bounds", index)
	}
	return instance.Fields[field].Cells[index], nil
}

func indexModelStateField(
	heap *Heap,
	state semanticabi.Cell,
	index uint32,
) (semanticabi.Cell, error) {
	return indexModelNominalField(heap, state, index)
}

func setIndexModelStateField(
	heap *Heap,
	state semanticabi.Cell,
	index uint32,
	value semanticabi.Cell,
) error {
	object, err := heap.Resolve(semanticabi.ObjectID(state.Payload))
	if err != nil {
		return err
	}
	field, err := fieldIndex(
		semanticabi.LayoutStructInstance,
		object.Fields,
		"fields",
		semanticabi.FieldCells,
	)
	if err != nil {
		return err
	}
	if int(index) >= len(object.Fields[field].Cells) {
		return fmt.Errorf("index model: state slot %d out of bounds", index)
	}
	object.Fields[field].Cells[index] = value
	return heap.Mutate(semanticabi.ObjectID(state.Payload), object.Fields)
}

func (executor *indexModelExecutor) function(id uint32) (indexModelFunction, bool) {
	for _, function := range executor.program.Functions {
		if function.ID == id {
			return function, true
		}
	}
	return indexModelFunction{}, false
}

func (executor *indexModelExecutor) expression(
	id uint32,
) (indexModelExpression, bool) {
	for _, expression := range executor.program.Expressions {
		if expression.ID == id {
			return expression, true
		}
	}
	return indexModelExpression{}, false
}

func (executor *indexModelExecutor) site(id uint32) (indexModelSite, bool) {
	for _, site := range executor.program.Sites {
		if site.ID == id {
			return site, true
		}
	}
	return indexModelSite{}, false
}

func indexModelInteger(value uint64) semanticabi.Cell {
	cell, err := semanticabi.ImmediateCell(semanticabi.TagKindInteger, 0, value)
	if err != nil {
		panic(err)
	}
	return cell
}

func indexModelIntegerPayload(value semanticabi.Cell) (uint64, error) {
	if value.Tag != semanticabi.TagKindInteger || value.IsIndirectImmediate() {
		return 0, fmt.Errorf("index model: cell is not an immediate integer")
	}
	return value.Payload, nil
}

func assertIndexModelInteger(
	t *testing.T,
	value semanticabi.Cell,
	want uint64,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	got, err := indexModelIntegerPayload(value)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("integer = %d, want %d", got, want)
	}
}

func closeIndexModel(
	t *testing.T,
	executor *indexModelExecutor,
	root RootID,
	requireInvocation bool,
) {
	t.Helper()
	if executor.stats.OrdinaryCrossings != 0 {
		t.Fatalf(
			"ordinary crossings = %d",
			executor.stats.OrdinaryCrossings,
		)
	}
	if requireInvocation && executor.stats.MaxEnumeratedRoot < 2 {
		t.Fatalf(
			"maximum enumerated roots = %d, want state plus invocation",
			executor.stats.MaxEnumeratedRoot,
		)
	}
	if err := executor.heap.Roots().Close(root); err != nil {
		t.Fatal(err)
	}
	if _, err := executor.heap.Collect(); err != nil {
		t.Fatal(err)
	}
	if got := executor.heap.Stats().LiveObjects; got != 0 {
		t.Fatalf("live objects after collection = %d", got)
	}
	if got := len(executor.heap.EnumerateRoots()); got != 0 {
		t.Fatalf("enumerated roots after collection = %d", got)
	}
}
