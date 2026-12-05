package semanticruntime

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

var unionInjectionModelMagic = [4]byte{'A', 'U', 'I', '1'}

func preflightUnionInjectionModel(program unionInjectionModelProgram) (unionInjectionModelPreflight, error) {
	if err := validateUnionInjectionModel(program); err != nil {
		return unionInjectionModelPreflight{}, err
	}
	result := unionInjectionModelPreflight{Executable: 1}
	for _, site := range program.Sites {
		if site.Flags&unionInjectionSiteDynamic != 0 {
			result.DynamicSites++
			result.Executable = 0
		} else {
			result.StaticSites++
		}
	}
	return result, nil
}

func validateUnionInjectionModel(program unionInjectionModelProgram) error {
	types := make(map[uint32]unionInjectionModelType, len(program.Types))
	for _, record := range program.Types {
		if record.ID == 0 || record.Symbol == 0 || types[record.ID].ID != 0 ||
			record.Kind < unionInjectionTypePrimitive || record.Kind > unionInjectionTypeUnion ||
			int(record.LinkStart)+int(record.LinkCount) > len(program.TypeLinks) {
			return fmt.Errorf("union injection model: invalid type %d", record.ID)
		}
		if (record.Kind == unionInjectionTypePrimitive || record.Kind == unionInjectionTypeParameter) && record.LinkCount != 0 {
			return fmt.Errorf("union injection model: scalar type %d has arguments", record.ID)
		}
		types[record.ID] = record
	}
	for index, link := range program.TypeLinks {
		if types[link].ID == 0 {
			return fmt.Errorf("union injection model: unknown type link %d at %d", link, index)
		}
	}
	if err := validateUnionInjectionTypeCycles(program, types); err != nil {
		return err
	}
	unions := make(map[uint32]unionInjectionModelUnion, len(program.Unions))
	for _, union := range program.Unions {
		if union.Symbol == 0 || unions[union.Symbol].Symbol != 0 || union.VariantCount == 0 ||
			int(union.ParameterStart)+int(union.ParameterCount) > len(program.Parameters) ||
			int(union.VariantStart)+int(union.VariantCount) > len(program.Variants) {
			return fmt.Errorf("union injection model: invalid union %d", union.Symbol)
		}
		seenParameters := make(map[uint32]bool)
		for _, parameter := range program.Parameters[union.ParameterStart : union.ParameterStart+union.ParameterCount] {
			if parameter == 0 || seenParameters[parameter] {
				return fmt.Errorf("union injection model: invalid parameter %d in union %d", parameter, union.Symbol)
			}
			seenParameters[parameter] = true
		}
		for _, variant := range program.Variants[union.VariantStart : union.VariantStart+union.VariantCount] {
			if types[variant].ID == 0 || types[variant].Kind == unionInjectionTypeUnion {
				return fmt.Errorf("union injection model: invalid variant %d in union %d", variant, union.Symbol)
			}
		}
		unions[union.Symbol] = union
	}
	for _, record := range program.Types {
		if record.Kind != unionInjectionTypeUnion {
			continue
		}
		union := unions[record.Symbol]
		if union.Symbol == 0 || record.LinkCount != union.ParameterCount {
			return fmt.Errorf("union injection model: union type %d has invalid definition or arity", record.ID)
		}
	}
	for index, conformance := range program.Conformances {
		if types[conformance.SourceType].ID == 0 || types[conformance.InterfaceType].Kind != unionInjectionTypeInterface {
			return fmt.Errorf("union injection model: invalid conformance %d", index)
		}
		for prior := 0; prior < index; prior++ {
			if program.Conformances[prior] == conformance {
				return fmt.Errorf("union injection model: duplicate conformance %d", index)
			}
		}
	}
	values := make(map[uint32]unionInjectionModelValue, len(program.Values))
	for _, value := range program.Values {
		typ := types[value.Type]
		descriptor, knownTag := semanticabi.KindByTag(value.Tag)
		if value.Slot == 0 || values[value.Slot].Slot != 0 || typ.ID == 0 ||
			value.Kind < unionInjectionValueImmediate || value.Kind > unionInjectionValueNominal || !knownTag {
			return fmt.Errorf("union injection model: invalid value slot %d", value.Slot)
		}
		if value.Kind == unionInjectionValueImmediate && typ.Kind != unionInjectionTypePrimitive ||
			value.Kind == unionInjectionValueImmediate && descriptor.Class != semanticabi.KindImmediate ||
			value.Kind == unionInjectionValueString && typ.Kind != unionInjectionTypePrimitive ||
			value.Kind == unionInjectionValueString && (value.Tag != semanticabi.TagKindString || value.Aux != 0) ||
			value.Kind == unionInjectionValueNominal && typ.Kind != unionInjectionTypeNominal ||
			value.Kind == unionInjectionValueNominal && (value.Tag != semanticabi.TagKindStructInstance || value.Aux != 0) {
			return fmt.Errorf("union injection model: value slot %d has incompatible carrier", value.Slot)
		}
		values[value.Slot] = value
	}
	sites := make(map[uint32]bool, len(program.Sites))
	for _, site := range program.Sites {
		if site.ID == 0 || sites[site.ID] || site.Flags&^unionInjectionSiteDynamic != 0 {
			return fmt.Errorf("union injection model: invalid site %d", site.ID)
		}
		sites[site.ID] = true
		if site.Flags&unionInjectionSiteDynamic != 0 {
			if site.SourceType != 0 || site.TargetUnionType != 0 || site.ExpectedVariant != 0 || site.ValueSlot != 0 {
				return fmt.Errorf("union injection model: dynamic site %d retains static records", site.ID)
			}
			continue
		}
		if types[site.SourceType].ID == 0 || types[site.TargetUnionType].Kind != unionInjectionTypeUnion ||
			types[site.ExpectedVariant].ID == 0 || values[site.ValueSlot].Type != site.SourceType {
			return fmt.Errorf("union injection model: invalid static site %d", site.ID)
		}
		selected, err := selectUnionInjectionVariantRecords(program, types, unions, site)
		if err != nil {
			return err
		}
		if selected != site.ExpectedVariant {
			return fmt.Errorf("union injection model: site %d selected variant %d, expected %d", site.ID, selected, site.ExpectedVariant)
		}
	}
	return nil
}

func selectUnionInjectionVariant(program unionInjectionModelProgram, site unionInjectionModelSite) (uint32, error) {
	types := make(map[uint32]unionInjectionModelType, len(program.Types))
	for _, record := range program.Types {
		types[record.ID] = record
	}
	unions := make(map[uint32]unionInjectionModelUnion, len(program.Unions))
	for _, union := range program.Unions {
		unions[union.Symbol] = union
	}
	return selectUnionInjectionVariantRecords(program, types, unions, site)
}

func selectUnionInjectionVariantRecords(program unionInjectionModelProgram, types map[uint32]unionInjectionModelType, unions map[uint32]unionInjectionModelUnion, site unionInjectionModelSite) (uint32, error) {
	target := types[site.TargetUnionType]
	definition := unions[target.Symbol]
	bindings := make(map[uint32]uint32, definition.ParameterCount)
	for offset := uint32(0); offset < definition.ParameterCount; offset++ {
		parameter := program.Parameters[definition.ParameterStart+offset]
		argument := program.TypeLinks[target.LinkStart+offset]
		bindings[parameter] = argument
	}
	selected := uint32(0)
	for _, variant := range program.Variants[definition.VariantStart : definition.VariantStart+definition.VariantCount] {
		matches, err := unionInjectionTypeEquivalent(program, types, site.SourceType, variant, bindings, make(map[[2]uint32]bool))
		if err != nil {
			return 0, err
		}
		if !matches && types[variant].Kind == unionInjectionTypeInterface {
			for _, conformance := range program.Conformances {
				sourceMatches, sourceErr := unionInjectionTypeEquivalent(program, types, site.SourceType, conformance.SourceType, nil, make(map[[2]uint32]bool))
				interfaceMatches, interfaceErr := unionInjectionTypeEquivalent(program, types, conformance.InterfaceType, variant, bindings, make(map[[2]uint32]bool))
				if sourceErr != nil || interfaceErr != nil {
					return 0, fmt.Errorf("union injection model: invalid conformance comparison")
				}
				if sourceMatches && interfaceMatches {
					matches = true
					break
				}
			}
		}
		if !matches {
			continue
		}
		if selected != 0 {
			return 0, fmt.Errorf("union injection model: site %d ambiguously matches variants %d and %d", site.ID, selected, variant)
		}
		selected = variant
	}
	if selected == 0 {
		return 0, fmt.Errorf("union injection model: site %d source is not a union member", site.ID)
	}
	return selected, nil
}

func unionInjectionTypeEquivalent(program unionInjectionModelProgram, types map[uint32]unionInjectionModelType, leftID, rightID uint32, bindings map[uint32]uint32, active map[[2]uint32]bool) (bool, error) {
	right := types[rightID]
	if right.Kind == unionInjectionTypeParameter {
		bound := bindings[right.Symbol]
		if bound == 0 {
			return false, fmt.Errorf("union injection model: unresolved parameter %d", right.Symbol)
		}
		return unionInjectionTypeEquivalent(program, types, leftID, bound, nil, active)
	}
	left := types[leftID]
	if left.Kind == unionInjectionTypeParameter {
		bound := bindings[left.Symbol]
		if bound == 0 {
			return false, fmt.Errorf("union injection model: unresolved parameter %d", left.Symbol)
		}
		return unionInjectionTypeEquivalent(program, types, bound, rightID, nil, active)
	}
	if left.Kind != right.Kind || left.Symbol != right.Symbol || left.LinkCount != right.LinkCount {
		return false, nil
	}
	pair := [2]uint32{leftID, rightID}
	if active[pair] {
		return false, fmt.Errorf("union injection model: recursive comparison %d/%d", leftID, rightID)
	}
	active[pair] = true
	defer delete(active, pair)
	for offset := uint32(0); offset < left.LinkCount; offset++ {
		leftArg := program.TypeLinks[left.LinkStart+offset]
		rightArg := program.TypeLinks[right.LinkStart+offset]
		equal, err := unionInjectionTypeEquivalent(program, types, leftArg, rightArg, bindings, active)
		if err != nil || !equal {
			return equal, err
		}
	}
	return true, nil
}

func validateUnionInjectionTypeCycles(program unionInjectionModelProgram, types map[uint32]unionInjectionModelType) error {
	state := make(map[uint32]uint8, len(types))
	var visit func(uint32) error
	visit = func(id uint32) error {
		if state[id] == 1 {
			return fmt.Errorf("union injection model: type cycle at %d", id)
		}
		if state[id] == 2 {
			return nil
		}
		state[id] = 1
		record := types[id]
		for _, child := range program.TypeLinks[record.LinkStart : record.LinkStart+record.LinkCount] {
			if err := visit(child); err != nil {
				return err
			}
		}
		state[id] = 2
		return nil
	}
	for id := range types {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}

func encodeUnionInjectionModel(program unionInjectionModelProgram) ([]byte, error) {
	if err := validateUnionInjectionModel(program); err != nil {
		return nil, err
	}
	var result bytes.Buffer
	result.Write(unionInjectionModelMagic[:])
	counts := []int{len(program.Types), len(program.TypeLinks), len(program.Unions), len(program.Parameters), len(program.Variants), len(program.Conformances), len(program.Values), len(program.Sites)}
	for _, count := range counts {
		if err := binary.Write(&result, binary.LittleEndian, uint32(count)); err != nil {
			return nil, err
		}
	}
	write := func(value uint32) { _ = binary.Write(&result, binary.LittleEndian, value) }
	for _, record := range program.Types {
		write(record.ID)
		write(record.Kind)
		write(record.Symbol)
		write(record.LinkStart)
		write(record.LinkCount)
	}
	for _, link := range program.TypeLinks {
		write(link)
	}
	for _, union := range program.Unions {
		write(union.Symbol)
		write(union.ParameterStart)
		write(union.ParameterCount)
		write(union.VariantStart)
		write(union.VariantCount)
	}
	for _, parameter := range program.Parameters {
		write(parameter)
	}
	for _, variant := range program.Variants {
		write(variant)
	}
	for _, conformance := range program.Conformances {
		write(conformance.SourceType)
		write(conformance.InterfaceType)
	}
	for _, value := range program.Values {
		write(value.Slot)
		write(value.Type)
		write(value.Kind)
		write(value.Tag)
		write(value.Aux)
		_ = binary.Write(&result, binary.LittleEndian, value.Payload)
	}
	for _, site := range program.Sites {
		write(site.ID)
		write(site.SourceType)
		write(site.TargetUnionType)
		write(site.ExpectedVariant)
		write(site.ValueSlot)
		write(site.Flags)
	}
	return result.Bytes(), nil
}

func decodeUnionInjectionModel(data []byte) (unionInjectionModelProgram, error) {
	reader := bytes.NewReader(data)
	var magic [4]byte
	if _, err := reader.Read(magic[:]); err != nil || magic != unionInjectionModelMagic {
		return unionInjectionModelProgram{}, fmt.Errorf("union injection model: invalid magic")
	}
	counts := make([]uint32, 8)
	for index := range counts {
		if err := binary.Read(reader, binary.LittleEndian, &counts[index]); err != nil {
			return unionInjectionModelProgram{}, fmt.Errorf("union injection model: truncated counts")
		}
		if counts[index] > 10000 {
			return unionInjectionModelProgram{}, fmt.Errorf("union injection model: unreasonable count")
		}
	}
	read := func() (uint32, error) {
		var value uint32
		err := binary.Read(reader, binary.LittleEndian, &value)
		return value, err
	}
	program := unionInjectionModelProgram{
		Types: make([]unionInjectionModelType, counts[0]), TypeLinks: make([]uint32, counts[1]),
		Unions: make([]unionInjectionModelUnion, counts[2]), Parameters: make([]uint32, counts[3]),
		Variants: make([]uint32, counts[4]), Conformances: make([]unionInjectionModelConformance, counts[5]),
		Values: make([]unionInjectionModelValue, counts[6]), Sites: make([]unionInjectionModelSite, counts[7]),
	}
	for index := range program.Types {
		fields := []*uint32{&program.Types[index].ID, &program.Types[index].Kind, &program.Types[index].Symbol, &program.Types[index].LinkStart, &program.Types[index].LinkCount}
		for _, field := range fields {
			value, err := read()
			if err != nil {
				return unionInjectionModelProgram{}, fmt.Errorf("union injection model: truncated types")
			}
			*field = value
		}
	}
	for index := range program.TypeLinks {
		value, err := read()
		if err != nil {
			return unionInjectionModelProgram{}, fmt.Errorf("union injection model: truncated links")
		}
		program.TypeLinks[index] = value
	}
	for index := range program.Unions {
		fields := []*uint32{&program.Unions[index].Symbol, &program.Unions[index].ParameterStart, &program.Unions[index].ParameterCount, &program.Unions[index].VariantStart, &program.Unions[index].VariantCount}
		for _, field := range fields {
			value, err := read()
			if err != nil {
				return unionInjectionModelProgram{}, fmt.Errorf("union injection model: truncated unions")
			}
			*field = value
		}
	}
	for index := range program.Parameters {
		value, err := read()
		if err != nil {
			return unionInjectionModelProgram{}, fmt.Errorf("union injection model: truncated parameters")
		}
		program.Parameters[index] = value
	}
	for index := range program.Variants {
		value, err := read()
		if err != nil {
			return unionInjectionModelProgram{}, fmt.Errorf("union injection model: truncated variants")
		}
		program.Variants[index] = value
	}
	for index := range program.Conformances {
		var err error
		program.Conformances[index].SourceType, err = read()
		if err != nil {
			return unionInjectionModelProgram{}, fmt.Errorf("union injection model: truncated conformances")
		}
		program.Conformances[index].InterfaceType, err = read()
		if err != nil {
			return unionInjectionModelProgram{}, fmt.Errorf("union injection model: truncated conformances")
		}
	}
	for index := range program.Values {
		fields := []*uint32{&program.Values[index].Slot, &program.Values[index].Type, &program.Values[index].Kind, &program.Values[index].Tag, &program.Values[index].Aux}
		for _, field := range fields {
			value, err := read()
			if err != nil {
				return unionInjectionModelProgram{}, fmt.Errorf("union injection model: truncated values")
			}
			*field = value
		}
		if err := binary.Read(reader, binary.LittleEndian, &program.Values[index].Payload); err != nil {
			return unionInjectionModelProgram{}, fmt.Errorf("union injection model: truncated values")
		}
	}
	for index := range program.Sites {
		fields := []*uint32{&program.Sites[index].ID, &program.Sites[index].SourceType, &program.Sites[index].TargetUnionType, &program.Sites[index].ExpectedVariant, &program.Sites[index].ValueSlot, &program.Sites[index].Flags}
		for _, field := range fields {
			value, err := read()
			if err != nil {
				return unionInjectionModelProgram{}, fmt.Errorf("union injection model: truncated sites")
			}
			*field = value
		}
	}
	if reader.Len() != 0 {
		return unionInjectionModelProgram{}, fmt.Errorf("union injection model: trailing bytes")
	}
	if err := validateUnionInjectionModel(program); err != nil {
		return unionInjectionModelProgram{}, err
	}
	return program, nil
}

func assertUnionInjectionModelFieldKinds(t *testing.T) {
	t.Helper()
	for _, value := range []reflect.Type{
		reflect.TypeOf(unionInjectionModelType{}), reflect.TypeOf(unionInjectionModelUnion{}),
		reflect.TypeOf(unionInjectionModelConformance{}), reflect.TypeOf(unionInjectionModelValue{}),
		reflect.TypeOf(unionInjectionModelSite{}),
	} {
		for index := 0; index < value.NumField(); index++ {
			kind := value.Field(index).Type.Kind()
			if kind != reflect.Uint32 && kind != reflect.Uint64 {
				t.Fatalf("%s.%s uses non-numeric %s", value.Name(), value.Field(index).Name, kind)
			}
		}
	}
}

func TestUnionInjectionModelRejectsMalformedRecords(t *testing.T) {
	base := unionInjectionFeasibilityProgram()
	cases := map[string]func(*unionInjectionModelProgram){
		"duplicate type":    func(program *unionInjectionModelProgram) { program.Types[1].ID = program.Types[0].ID },
		"unknown type link": func(program *unionInjectionModelProgram) { program.TypeLinks[0] = 999999 },
		"type cycle":        func(program *unionInjectionModelProgram) { program.TypeLinks[0] = uiTypeSomeT },
		"bad union arity":   func(program *unionInjectionModelProgram) { program.Types[9].LinkCount = 0 },
		"foreign variant":   func(program *unionInjectionModelProgram) { program.Variants[0] = 999999 },
		"duplicate conformance": func(program *unionInjectionModelProgram) {
			program.Conformances = append(program.Conformances, program.Conformances[0])
		},
		"invariant mismatch": func(program *unionInjectionModelProgram) { program.TypeLinks[10] = uiTypeString },
		"missing member": func(program *unionInjectionModelProgram) {
			program.Sites[0].SourceType = uiTypeDivisionError
			program.Values[0].Type = uiTypeDivisionError
		},
		"wrong selected member":  func(program *unionInjectionModelProgram) { program.Sites[0].ExpectedVariant = uiTypeNeg },
		"ambiguous member":       func(program *unionInjectionModelProgram) { program.Variants[1] = uiTypeAdd },
		"foreign value":          func(program *unionInjectionModelProgram) { program.Sites[0].ValueSlot = 999999 },
		"dynamic retains static": func(program *unionInjectionModelProgram) { program.Sites[len(program.Sites)-1].SourceType = uiTypeI32 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			program := unionInjectionFeasibilityProgram()
			mutate(&program)
			if _, err := encodeUnionInjectionModel(program); err == nil {
				t.Fatal("malformed model encoded")
			}
		})
	}
	encoded, err := encodeUnionInjectionModel(base)
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"bad magic": append([]byte(nil), encoded...),
		"truncated": append([]byte(nil), encoded[:len(encoded)-1]...),
		"trailing":  append(append([]byte(nil), encoded...), 0),
	} {
		if name == "bad magic" {
			data[0] = 'X'
		}
		t.Run(name, func(t *testing.T) {
			if _, err := decodeUnionInjectionModel(data); err == nil {
				t.Fatal("malformed bytes decoded")
			}
		})
	}
}
