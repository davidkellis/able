package semanticruntime

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
)

func preflightUpcastModel(program upcastModelProgram) (upcastModelPreflight, error) {
	if err := validateUpcastModel(program); err != nil {
		return upcastModelPreflight{}, err
	}
	result := upcastModelPreflight{Executable: 1}
	for _, site := range program.Sites {
		if site.Flags&upcastSiteDynamic != 0 {
			result.DynamicSites++
			result.Executable = 0
			continue
		}
		result.StaticSites++
		if _, err := resolveUpcastMethods(program, site); err != nil {
			return upcastModelPreflight{}, err
		}
	}
	for _, dispatch := range program.Dispatches {
		site, _ := upcastSiteByID(program, dispatch.Site)
		function, err := resolveUpcastMethod(program, site, dispatch.Method)
		if err != nil {
			return upcastModelPreflight{}, err
		}
		if function != dispatch.ExpectedFunction {
			return upcastModelPreflight{}, fmt.Errorf(
				"upcast model: dispatch %d resolves %d, want %d",
				dispatch.ID, function, dispatch.ExpectedFunction,
			)
		}
	}
	return result, nil
}

func validateUpcastModel(program upcastModelProgram) error {
	types := make(map[uint32]upcastModelType)
	for _, value := range program.Types {
		if value.ID == 0 || value.Kind < upcastTypePrimitive ||
			value.Kind > upcastTypeGeneric || types[value.ID].ID != 0 ||
			int(value.MemberStart+value.MemberCount) > len(program.TypeMembers) {
			return fmt.Errorf("upcast model: invalid type %d", value.ID)
		}
		types[value.ID] = value
	}
	for _, value := range program.TypeMembers {
		if types[value].ID == 0 {
			return fmt.Errorf("upcast model: unknown type member %d", value)
		}
	}
	methods := make(map[uint32]upcastModelMethod)
	for _, value := range program.Methods {
		if value.ID == 0 || value.Name == 0 || value.ReturnType == 0 ||
			types[value.ReturnType].ID == 0 || methods[value.ID].ID != 0 {
			return fmt.Errorf("upcast model: invalid method %d", value.ID)
		}
		if value.DefaultFunction == 0 && value.Flags&upcastMethodGeneric != 0 &&
			value.GenericCount == 0 {
			return fmt.Errorf("upcast model: generic method %d has no parameter", value.ID)
		}
		methods[value.ID] = value
	}
	interfaces := make(map[uint32]upcastModelInterface)
	for _, value := range program.Interfaces {
		if value.ID == 0 || interfaces[value.ID].ID != 0 ||
			types[value.Type].Kind != upcastTypeInterface ||
			int(value.BaseStart+value.BaseCount) > len(program.InterfaceBases) ||
			int(value.MethodStart+value.MethodCount) > len(program.Methods) {
			return fmt.Errorf("upcast model: invalid interface %d", value.ID)
		}
		interfaces[value.ID] = value
	}
	for _, value := range program.InterfaceBases {
		if interfaces[value].ID == 0 {
			return fmt.Errorf("upcast model: unknown base interface %d", value)
		}
	}
	implementations := make(map[uint32]upcastModelImplementation)
	for _, value := range program.Implementations {
		if value.ID == 0 || implementations[value.ID].ID != 0 ||
			interfaces[value.Interface].ID == 0 || types[value.TargetType].ID == 0 ||
			int(value.MethodStart+value.MethodCount) > len(program.ImplementationMethods) ||
			int(value.ArgumentStart+value.ArgumentCount) > len(program.TypeArguments) {
			return fmt.Errorf("upcast model: invalid implementation %d", value.ID)
		}
		implementations[value.ID] = value
	}
	for _, value := range program.ImplementationMethods {
		if value.Name == 0 || value.Function == 0 {
			return fmt.Errorf("upcast model: invalid implementation method")
		}
	}
	for _, value := range program.TypeArguments {
		if types[value].ID == 0 {
			return fmt.Errorf("upcast model: unknown type argument %d", value)
		}
	}
	for _, value := range program.SiteImplementations {
		if implementations[value].ID == 0 {
			return fmt.Errorf("upcast model: unknown site implementation %d", value)
		}
	}
	sites := make(map[uint32]upcastModelSite)
	for _, value := range program.Sites {
		if value.ID == 0 || sites[value.ID].ID != 0 ||
			types[value.SourceType].ID == 0 || interfaces[value.Interface].ID == 0 ||
			int(value.ImplementationStart+value.ImplementationCount) > len(program.SiteImplementations) ||
			int(value.ArgumentStart+value.ArgumentCount) > len(program.TypeArguments) ||
			value.ValueSlot == 0 {
			return fmt.Errorf("upcast model: invalid site %d", value.ID)
		}
		sites[value.ID] = value
	}
	dispatches := make(map[uint32]bool)
	for _, value := range program.Dispatches {
		if value.ID == 0 || dispatches[value.ID] || sites[value.Site].ID == 0 ||
			value.Method == 0 || value.ExpectedFunction == 0 ||
			types[value.ResultType].ID == 0 ||
			int(value.ArgumentStart+value.ArgumentCount) > len(program.TypeArguments) {
			return fmt.Errorf("upcast model: invalid dispatch %d", value.ID)
		}
		dispatches[value.ID] = true
	}
	return nil
}

func resolveUpcastMethods(program upcastModelProgram, site upcastModelSite) ([]uint32, error) {
	names, err := interfaceMethodNames(program, site.Interface)
	if err != nil {
		return nil, err
	}
	result := make([]uint32, len(names))
	for index, name := range names {
		result[index], err = resolveUpcastMethod(program, site, name)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

func resolveUpcastMethod(program upcastModelProgram, site upcastModelSite, name uint32) (uint32, error) {
	interfaces, err := interfaceClosure(program, site.Interface, nil)
	if err != nil {
		return 0, err
	}
	for _, interfaceID := range interfaces {
		for offset := uint32(0); offset < site.ImplementationCount; offset++ {
			implementation, _ := upcastImplementationByID(
				program,
				program.SiteImplementations[site.ImplementationStart+offset],
			)
			if implementation.Interface != interfaceID ||
				!upcastAssignable(program, site.SourceType, implementation.TargetType) {
				continue
			}
			for index := implementation.MethodStart; index < implementation.MethodStart+implementation.MethodCount; index++ {
				method := program.ImplementationMethods[index]
				if method.Name == name {
					return method.Function, nil
				}
			}
		}
	}
	for _, interfaceID := range interfaces {
		current, _ := upcastInterfaceByID(program, interfaceID)
		for index := current.MethodStart; index < current.MethodStart+current.MethodCount; index++ {
			method := program.Methods[index]
			if method.Name == name && method.DefaultFunction != 0 {
				return method.DefaultFunction, nil
			}
		}
	}
	return 0, fmt.Errorf(
		"upcast model: source %d has no frozen method %d for interface %d",
		site.SourceType, name, site.Interface,
	)
}

func interfaceMethodNames(program upcastModelProgram, interfaceID uint32) ([]uint32, error) {
	closure, err := interfaceClosure(program, interfaceID, nil)
	if err != nil {
		return nil, err
	}
	var result []uint32
	seen := make(map[uint32]bool)
	for _, currentID := range closure {
		current, _ := upcastInterfaceByID(program, currentID)
		for index := current.MethodStart; index < current.MethodStart+current.MethodCount; index++ {
			name := program.Methods[index].Name
			if !seen[name] {
				seen[name] = true
				result = append(result, name)
			}
		}
	}
	return result, nil
}

func interfaceClosure(program upcastModelProgram, interfaceID uint32, path map[uint32]bool) ([]uint32, error) {
	if path == nil {
		path = make(map[uint32]bool)
	}
	if path[interfaceID] {
		return nil, fmt.Errorf("upcast model: cyclic interface %d", interfaceID)
	}
	current, ok := upcastInterfaceByID(program, interfaceID)
	if !ok {
		return nil, fmt.Errorf("upcast model: unknown interface %d", interfaceID)
	}
	next := make(map[uint32]bool, len(path)+1)
	for key := range path {
		next[key] = true
	}
	next[interfaceID] = true
	result := []uint32{interfaceID}
	for index := current.BaseStart; index < current.BaseStart+current.BaseCount; index++ {
		nested, err := interfaceClosure(program, program.InterfaceBases[index], next)
		if err != nil {
			return nil, err
		}
		result = append(result, nested...)
	}
	return result, nil
}

func upcastAssignable(program upcastModelProgram, source, target uint32) bool {
	if source == target {
		return true
	}
	record, ok := upcastTypeByID(program, target)
	if !ok || record.Kind != upcastTypeUnion {
		return false
	}
	for index := record.MemberStart; index < record.MemberStart+record.MemberCount; index++ {
		if upcastAssignable(program, source, program.TypeMembers[index]) {
			return true
		}
	}
	return false
}

func encodeUpcastModel(program upcastModelProgram) ([]byte, error) {
	if err := validateUpcastModel(program); err != nil {
		return nil, err
	}
	var result bytes.Buffer
	result.WriteString("AUI1")
	writeUpcastU32(&result,
		uint32(len(program.Types)), uint32(len(program.TypeMembers)),
		uint32(len(program.Interfaces)), uint32(len(program.InterfaceBases)),
		uint32(len(program.Methods)), uint32(len(program.Implementations)),
		uint32(len(program.ImplementationMethods)), uint32(len(program.TypeArguments)),
		uint32(len(program.SiteImplementations)), uint32(len(program.Sites)),
		uint32(len(program.Dispatches)),
	)
	for _, value := range program.Types {
		writeUpcastU32(&result, value.ID, uint32(value.Kind), value.MemberStart, value.MemberCount)
	}
	writeUpcastU32(&result, program.TypeMembers...)
	for _, value := range program.Interfaces {
		writeUpcastU32(&result, value.ID, value.Type, value.BaseStart, value.BaseCount, value.MethodStart, value.MethodCount)
	}
	writeUpcastU32(&result, program.InterfaceBases...)
	for _, value := range program.Methods {
		writeUpcastU32(&result, value.ID, value.Name, value.DefaultFunction, value.ReturnType, value.GenericCount, value.Flags)
	}
	for _, value := range program.Implementations {
		writeUpcastU32(&result, value.ID, value.Interface, value.TargetType, value.MethodStart, value.MethodCount, value.ArgumentStart, value.ArgumentCount)
	}
	for _, value := range program.ImplementationMethods {
		writeUpcastU32(&result, value.Name, value.Function)
	}
	writeUpcastU32(&result, program.TypeArguments...)
	writeUpcastU32(&result, program.SiteImplementations...)
	for _, value := range program.Sites {
		writeUpcastU32(&result, value.ID, value.SourceType, value.Interface, value.ImplementationStart, value.ImplementationCount, value.ArgumentStart, value.ArgumentCount, value.ValueSlot, value.Flags)
	}
	for _, value := range program.Dispatches {
		writeUpcastU32(&result, value.ID, value.Site, value.Method, value.ArgumentStart, value.ArgumentCount, value.ExpectedFunction, value.ResultType, value.Flags)
	}
	return result.Bytes(), nil
}

func decodeUpcastModel(encoded []byte) (upcastModelProgram, error) {
	reader := bytes.NewReader(encoded)
	magic := make([]byte, 4)
	if _, err := reader.Read(magic); err != nil || string(magic) != "AUI1" {
		return upcastModelProgram{}, fmt.Errorf("upcast model: invalid encoding")
	}
	counts, err := readUpcastU32(reader, 11)
	if err != nil {
		return upcastModelProgram{}, err
	}
	result := upcastModelProgram{
		Types:                 make([]upcastModelType, counts[0]),
		TypeMembers:           make([]uint32, counts[1]),
		Interfaces:            make([]upcastModelInterface, counts[2]),
		InterfaceBases:        make([]uint32, counts[3]),
		Methods:               make([]upcastModelMethod, counts[4]),
		Implementations:       make([]upcastModelImplementation, counts[5]),
		ImplementationMethods: make([]upcastModelImplementationMethod, counts[6]),
		TypeArguments:         make([]uint32, counts[7]),
		SiteImplementations:   make([]uint32, counts[8]),
		Sites:                 make([]upcastModelSite, counts[9]),
		Dispatches:            make([]upcastModelDispatch, counts[10]),
	}
	for index := range result.Types {
		values, err := readUpcastU32(reader, 4)
		if err != nil {
			return upcastModelProgram{}, err
		}
		result.Types[index] = upcastModelType{ID: values[0], Kind: upcastModelTypeKind(values[1]), MemberStart: values[2], MemberCount: values[3]}
	}
	if values, err := readUpcastU32(reader, len(result.TypeMembers)); err != nil {
		return upcastModelProgram{}, err
	} else {
		copy(result.TypeMembers, values)
	}
	for index := range result.Interfaces {
		values, err := readUpcastU32(reader, 6)
		if err != nil {
			return upcastModelProgram{}, err
		}
		result.Interfaces[index] = upcastModelInterface{ID: values[0], Type: values[1], BaseStart: values[2], BaseCount: values[3], MethodStart: values[4], MethodCount: values[5]}
	}
	if values, err := readUpcastU32(reader, len(result.InterfaceBases)); err != nil {
		return upcastModelProgram{}, err
	} else {
		copy(result.InterfaceBases, values)
	}
	for index := range result.Methods {
		values, err := readUpcastU32(reader, 6)
		if err != nil {
			return upcastModelProgram{}, err
		}
		result.Methods[index] = upcastModelMethod{ID: values[0], Name: values[1], DefaultFunction: values[2], ReturnType: values[3], GenericCount: values[4], Flags: values[5]}
	}
	for index := range result.Implementations {
		values, err := readUpcastU32(reader, 7)
		if err != nil {
			return upcastModelProgram{}, err
		}
		result.Implementations[index] = upcastModelImplementation{ID: values[0], Interface: values[1], TargetType: values[2], MethodStart: values[3], MethodCount: values[4], ArgumentStart: values[5], ArgumentCount: values[6]}
	}
	for index := range result.ImplementationMethods {
		values, err := readUpcastU32(reader, 2)
		if err != nil {
			return upcastModelProgram{}, err
		}
		result.ImplementationMethods[index] = upcastModelImplementationMethod{Name: values[0], Function: values[1]}
	}
	if values, err := readUpcastU32(reader, len(result.TypeArguments)); err != nil {
		return upcastModelProgram{}, err
	} else {
		copy(result.TypeArguments, values)
	}
	if values, err := readUpcastU32(reader, len(result.SiteImplementations)); err != nil {
		return upcastModelProgram{}, err
	} else {
		copy(result.SiteImplementations, values)
	}
	for index := range result.Sites {
		values, err := readUpcastU32(reader, 9)
		if err != nil {
			return upcastModelProgram{}, err
		}
		result.Sites[index] = upcastModelSite{ID: values[0], SourceType: values[1], Interface: values[2], ImplementationStart: values[3], ImplementationCount: values[4], ArgumentStart: values[5], ArgumentCount: values[6], ValueSlot: values[7], Flags: values[8]}
	}
	for index := range result.Dispatches {
		values, err := readUpcastU32(reader, 8)
		if err != nil {
			return upcastModelProgram{}, err
		}
		result.Dispatches[index] = upcastModelDispatch{ID: values[0], Site: values[1], Method: values[2], ArgumentStart: values[3], ArgumentCount: values[4], ExpectedFunction: values[5], ResultType: values[6], Flags: values[7]}
	}
	if reader.Len() != 0 {
		return upcastModelProgram{}, fmt.Errorf("upcast model: trailing bytes")
	}
	if err := validateUpcastModel(result); err != nil {
		return upcastModelProgram{}, err
	}
	return result, nil
}

func writeUpcastU32(buffer *bytes.Buffer, values ...uint32) {
	for _, value := range values {
		_ = binary.Write(buffer, binary.LittleEndian, value)
	}
}

func readUpcastU32(reader *bytes.Reader, count int) ([]uint32, error) {
	result := make([]uint32, count)
	for index := range result {
		if err := binary.Read(reader, binary.LittleEndian, &result[index]); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func assertUpcastModelFieldKinds(t interface {
	Helper()
	Fatalf(string, ...any)
}) {
	t.Helper()
	records := []reflect.Type{
		reflect.TypeOf(upcastModelType{}),
		reflect.TypeOf(upcastModelInterface{}),
		reflect.TypeOf(upcastModelMethod{}),
		reflect.TypeOf(upcastModelImplementation{}),
		reflect.TypeOf(upcastModelImplementationMethod{}),
		reflect.TypeOf(upcastModelSite{}),
		reflect.TypeOf(upcastModelDispatch{}),
	}
	for _, record := range records {
		for index := 0; index < record.NumField(); index++ {
			field := record.Field(index)
			if field.Type.Kind() != reflect.Uint8 &&
				field.Type.Kind() != reflect.Uint32 {
				t.Fatalf("field %s.%s admits a non-image carrier: %s", record.Name(), field.Name, field.Type)
			}
		}
	}
}

func upcastTypeByID(program upcastModelProgram, id uint32) (upcastModelType, bool) {
	for _, value := range program.Types {
		if value.ID == id {
			return value, true
		}
	}
	return upcastModelType{}, false
}

func upcastInterfaceByID(program upcastModelProgram, id uint32) (upcastModelInterface, bool) {
	for _, value := range program.Interfaces {
		if value.ID == id {
			return value, true
		}
	}
	return upcastModelInterface{}, false
}

func upcastImplementationByID(program upcastModelProgram, id uint32) (upcastModelImplementation, bool) {
	for _, value := range program.Implementations {
		if value.ID == id {
			return value, true
		}
	}
	return upcastModelImplementation{}, false
}

func upcastSiteByID(program upcastModelProgram, id uint32) (upcastModelSite, bool) {
	for _, value := range program.Sites {
		if value.ID == id {
			return value, true
		}
	}
	return upcastModelSite{}, false
}

func upcastDispatchBySiteAndName(program upcastModelProgram, site, name uint32) (upcastModelDispatch, bool) {
	for _, value := range program.Dispatches {
		if value.Site == site && value.Method == name {
			return value, true
		}
	}
	return upcastModelDispatch{}, false
}
