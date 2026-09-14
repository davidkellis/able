package semanticruntime

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func preflightArrayAssignmentModel(program arrayAssignmentModelProgram) (arrayAssignmentModelPreflight, error) {
	if err := validateArrayAssignmentModel(program); err != nil {
		return arrayAssignmentModelPreflight{}, err
	}
	result := arrayAssignmentModelPreflight{Executable: 1}
	for _, site := range program.Sites {
		if site.Flags&arrayAssignmentSiteDynamic != 0 {
			result.DynamicSites++
			result.Executable = 0
		} else {
			result.StaticSites++
		}
	}
	return result, nil
}

func validateArrayAssignmentModel(program arrayAssignmentModelProgram) error {
	types := make(map[uint32]arrayAssignmentModelType)
	for _, record := range program.Types {
		if record.ID == 0 || types[record.ID].ID != 0 || record.Kind < arrayAssignmentTypePrimitive || record.Kind > arrayAssignmentTypeArrayKind {
			return fmt.Errorf("array assignment model: invalid type %d", record.ID)
		}
		if record.Kind == arrayAssignmentTypePrimitive && record.Tag == 0 ||
			record.Kind == arrayAssignmentTypeArrayKind && record.Tag != semanticabi.TagKindArray ||
			record.Kind == arrayAssignmentTypeNominal && (record.Tag != 0 || record.Aux != 0) {
			return fmt.Errorf("array assignment model: invalid type carrier %d", record.ID)
		}
		types[record.ID] = record
	}
	for index, binding := range program.Bindings {
		if binding.Name == 0 || types[binding.Type].ID == 0 {
			return fmt.Errorf("array assignment model: invalid binding %d", index)
		}
	}
	for index, pattern := range program.Patterns {
		if pattern.Kind < semanticabi.PatternWildcard || pattern.Kind > semanticabi.PatternArray ||
			pattern.Flags&^semanticabi.PatternKnownFlags != 0 {
			return fmt.Errorf("array assignment model: invalid pattern %d", index)
		}
		if pattern.Type != semanticabi.NoIndex && types[pattern.Type].ID == 0 ||
			pattern.Binding != semanticabi.NoIndex && int(pattern.Binding) >= len(program.Bindings) ||
			pattern.RestBinding != semanticabi.NoIndex && int(pattern.RestBinding) >= len(program.Bindings) ||
			pattern.Child != semanticabi.NoIndex && int(pattern.Child) >= len(program.Patterns) ||
			int(pattern.EdgeStart)+int(pattern.EdgeCount) > len(program.Edges) {
			return fmt.Errorf("array assignment model: pattern %d references invalid record", index)
		}
		if err := validateArrayAssignmentPatternShape(index, pattern); err != nil {
			return err
		}
	}
	for index, edge := range program.Edges {
		if edge.Kind < semanticabi.PatternSelectorNamedField || edge.Kind > semanticabi.PatternSelectorArrayElement ||
			int(edge.Pattern) >= len(program.Patterns) || edge.Binding != semanticabi.NoIndex || edge.Type != semanticabi.NoIndex {
			return fmt.Errorf("array assignment model: invalid edge %d", index)
		}
	}
	if err := validateArrayAssignmentPatternCycles(program); err != nil {
		return err
	}
	values := make(map[uint32]arrayAssignmentModelValue)
	for _, value := range program.Values {
		if value.ID == 0 || values[value.ID].ID != 0 || types[value.TypeID].ID == 0 ||
			value.Kind < arrayAssignmentValueImmediate || value.Kind > arrayAssignmentValueArray ||
			int(value.ChildStart)+int(value.ChildCount) > len(program.ValueChildren) {
			return fmt.Errorf("array assignment model: invalid value %d", value.ID)
		}
		if value.Kind == arrayAssignmentValueImmediate && value.ChildCount != 0 ||
			value.Kind == arrayAssignmentValueArray && types[value.TypeID].Kind != arrayAssignmentTypeArrayKind ||
			value.Kind == arrayAssignmentValueStruct && types[value.TypeID].Kind != arrayAssignmentTypeNominal {
			return fmt.Errorf("array assignment model: invalid value shape %d", value.ID)
		}
		values[value.ID] = value
	}
	for _, child := range program.ValueChildren {
		if values[child].ID == 0 {
			return fmt.Errorf("array assignment model: unknown value child %d", child)
		}
	}
	expressions := make(map[uint32]arrayAssignmentModelExpression)
	for _, expression := range program.Expressions {
		if expression.ID == 0 || expressions[expression.ID].ID != 0 || values[expression.Value].ID == 0 || expression.Event == 0 {
			return fmt.Errorf("array assignment model: invalid expression %d", expression.ID)
		}
		expressions[expression.ID] = expression
	}
	sites := make(map[uint32]bool)
	for _, site := range program.Sites {
		if site.ID == 0 || sites[site.ID] || site.Flags&^arrayAssignmentSiteDynamic != 0 {
			return fmt.Errorf("array assignment model: invalid site %d", site.ID)
		}
		sites[site.ID] = true
		if site.Flags&arrayAssignmentSiteDynamic != 0 {
			if site.Pattern != 0 || site.BindingStart != 0 || site.BindingCount != 0 || site.Expression != 0 || site.Operator != 0 {
				return fmt.Errorf("array assignment model: dynamic site %d retains executable records", site.ID)
			}
			continue
		}
		if int(site.Pattern) >= len(program.Patterns) || expressions[site.Expression].ID == 0 ||
			site.Operator < arrayAssignmentDeclare || site.Operator > arrayAssignmentAssign ||
			site.BindingCount == 0 || int(site.BindingStart)+int(site.BindingCount) > len(program.Bindings) {
			return fmt.Errorf("array assignment model: invalid static site %d", site.ID)
		}
		seen := make(map[uint32]bool)
		if err := walkArrayAssignmentPattern(program, site.Pattern, func(binding uint32) error {
			if binding == semanticabi.NoIndex {
				return nil
			}
			if binding < site.BindingStart || binding >= site.BindingStart+site.BindingCount || seen[binding] {
				return fmt.Errorf("array assignment model: site %d has foreign or duplicate binding %d", site.ID, binding)
			}
			seen[binding] = true
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

func validateArrayAssignmentPatternShape(index int, pattern semanticabi.PatternRecord) error {
	badScalar := pattern.Constant != semanticabi.NoIndex || pattern.EdgeCount != 0 || pattern.RestBinding != semanticabi.NoIndex
	switch pattern.Kind {
	case semanticabi.PatternWildcard:
		if badScalar || pattern.Binding != semanticabi.NoIndex || pattern.Child != semanticabi.NoIndex {
			return fmt.Errorf("array assignment model: malformed wildcard %d", index)
		}
	case semanticabi.PatternBinding:
		if badScalar || pattern.Binding == semanticabi.NoIndex || pattern.Child != semanticabi.NoIndex {
			return fmt.Errorf("array assignment model: malformed binding %d", index)
		}
	case semanticabi.PatternTyped:
		if pattern.Type == semanticabi.NoIndex || pattern.Child == semanticabi.NoIndex || badScalar || pattern.Binding != semanticabi.NoIndex {
			return fmt.Errorf("array assignment model: malformed typed pattern %d", index)
		}
	case semanticabi.PatternStruct:
		if pattern.Type == semanticabi.NoIndex || pattern.Child != semanticabi.NoIndex || pattern.Constant != semanticabi.NoIndex || pattern.Binding != semanticabi.NoIndex || pattern.RestBinding != semanticabi.NoIndex {
			return fmt.Errorf("array assignment model: malformed struct pattern %d", index)
		}
	case semanticabi.PatternArray:
		if pattern.Child != semanticabi.NoIndex || pattern.Constant != semanticabi.NoIndex || pattern.Binding != semanticabi.NoIndex ||
			pattern.Flags&semanticabi.PatternFlagHasRest == 0 && pattern.RestBinding != semanticabi.NoIndex {
			return fmt.Errorf("array assignment model: malformed Array pattern %d", index)
		}
	default:
		return fmt.Errorf("array assignment model: unsupported pattern %d", index)
	}
	return nil
}

func validateArrayAssignmentPatternCycles(program arrayAssignmentModelProgram) error {
	state := make([]uint8, len(program.Patterns))
	var visit func(uint32) error
	visit = func(id uint32) error {
		if state[id] == 1 {
			return fmt.Errorf("array assignment model: pattern cycle at %d", id)
		}
		if state[id] == 2 {
			return nil
		}
		state[id] = 1
		pattern := program.Patterns[id]
		if pattern.Child != semanticabi.NoIndex {
			if err := visit(pattern.Child); err != nil {
				return err
			}
		}
		for offset := uint32(0); offset < pattern.EdgeCount; offset++ {
			if err := visit(program.Edges[pattern.EdgeStart+offset].Pattern); err != nil {
				return err
			}
		}
		state[id] = 2
		return nil
	}
	for id := range program.Patterns {
		if err := visit(uint32(id)); err != nil {
			return err
		}
	}
	return nil
}

func walkArrayAssignmentPattern(program arrayAssignmentModelProgram, id uint32, visit func(uint32) error) error {
	pattern := program.Patterns[id]
	if err := visit(pattern.Binding); err != nil {
		return err
	}
	if err := visit(pattern.RestBinding); err != nil {
		return err
	}
	if pattern.Child != semanticabi.NoIndex {
		if err := walkArrayAssignmentPattern(program, pattern.Child, visit); err != nil {
			return err
		}
	}
	for offset := uint32(0); offset < pattern.EdgeCount; offset++ {
		if err := walkArrayAssignmentPattern(program, program.Edges[pattern.EdgeStart+offset].Pattern, visit); err != nil {
			return err
		}
	}
	return nil
}

func encodeArrayAssignmentModel(program arrayAssignmentModelProgram) ([]byte, error) {
	if err := validateArrayAssignmentModel(program); err != nil {
		return nil, err
	}
	var result bytes.Buffer
	result.WriteString("AAP1")
	writeArrayAssignmentU32(&result,
		uint32(len(program.Types)), uint32(len(program.Patterns)), uint32(len(program.Edges)),
		uint32(len(program.Bindings)), uint32(len(program.Values)), uint32(len(program.ValueChildren)),
		uint32(len(program.Expressions)), uint32(len(program.Sites)),
	)
	for _, record := range program.Types {
		writeArrayAssignmentU32(&result, record.ID, uint32(record.Kind), record.Tag, record.Aux)
	}
	for _, record := range program.Patterns {
		writeArrayAssignmentU32(&result, uint32(record.Kind), record.Flags, record.Type, record.Constant, record.Binding, record.Child, record.EdgeStart, record.EdgeCount, record.RestBinding)
	}
	for _, record := range program.Edges {
		writeArrayAssignmentU32(&result, uint32(record.Kind), record.Selector, record.Pattern, record.Binding, record.Type)
	}
	for _, record := range program.Bindings {
		writeArrayAssignmentU32(&result, record.Name, record.Type)
	}
	for _, record := range program.Values {
		writeArrayAssignmentU32(&result, record.ID, record.TypeID, uint32(record.Kind), record.Aux)
		writeArrayAssignmentU64(&result, record.Payload)
		writeArrayAssignmentU32(&result, record.ChildStart, record.ChildCount)
	}
	writeArrayAssignmentU32(&result, program.ValueChildren...)
	for _, record := range program.Expressions {
		writeArrayAssignmentU32(&result, record.ID, record.Value, record.Event)
	}
	for _, record := range program.Sites {
		writeArrayAssignmentU32(&result, record.ID, record.Pattern, record.BindingStart, record.BindingCount, record.Expression, uint32(record.Operator), record.Flags)
	}
	return result.Bytes(), nil
}

func decodeArrayAssignmentModel(encoded []byte) (arrayAssignmentModelProgram, error) {
	reader := bytes.NewReader(encoded)
	magic := make([]byte, 4)
	if _, err := reader.Read(magic); err != nil || string(magic) != "AAP1" {
		return arrayAssignmentModelProgram{}, fmt.Errorf("array assignment model: invalid encoding")
	}
	counts, err := readArrayAssignmentU32(reader, 8)
	if err != nil {
		return arrayAssignmentModelProgram{}, err
	}
	result := arrayAssignmentModelProgram{
		Types: make([]arrayAssignmentModelType, counts[0]), Patterns: make([]semanticabi.PatternRecord, counts[1]),
		Edges: make([]semanticabi.PatternEdge, counts[2]), Bindings: make([]semanticabi.PatternBindingRecord, counts[3]),
		Values: make([]arrayAssignmentModelValue, counts[4]), ValueChildren: make([]uint32, counts[5]),
		Expressions: make([]arrayAssignmentModelExpression, counts[6]), Sites: make([]arrayAssignmentModelSite, counts[7]),
	}
	for index := range result.Types {
		values, err := readArrayAssignmentU32(reader, 4)
		if err != nil {
			return arrayAssignmentModelProgram{}, err
		}
		result.Types[index] = arrayAssignmentModelType{values[0], arrayAssignmentModelTypeKind(values[1]), values[2], values[3]}
	}
	for index := range result.Patterns {
		values, err := readArrayAssignmentU32(reader, 9)
		if err != nil {
			return arrayAssignmentModelProgram{}, err
		}
		result.Patterns[index] = semanticabi.PatternRecord{Kind: semanticabi.PatternKind(values[0]), Flags: values[1], Type: values[2], Constant: values[3], Binding: values[4], Child: values[5], EdgeStart: values[6], EdgeCount: values[7], RestBinding: values[8]}
	}
	for index := range result.Edges {
		values, err := readArrayAssignmentU32(reader, 5)
		if err != nil {
			return arrayAssignmentModelProgram{}, err
		}
		result.Edges[index] = semanticabi.PatternEdge{Kind: semanticabi.PatternSelectorKind(values[0]), Selector: values[1], Pattern: values[2], Binding: values[3], Type: values[4]}
	}
	for index := range result.Bindings {
		values, err := readArrayAssignmentU32(reader, 2)
		if err != nil {
			return arrayAssignmentModelProgram{}, err
		}
		result.Bindings[index] = semanticabi.PatternBindingRecord{Name: values[0], Type: values[1]}
	}
	for index := range result.Values {
		values, err := readArrayAssignmentU32(reader, 4)
		if err != nil {
			return arrayAssignmentModelProgram{}, err
		}
		payload, err := readArrayAssignmentU64(reader)
		if err != nil {
			return arrayAssignmentModelProgram{}, err
		}
		children, err := readArrayAssignmentU32(reader, 2)
		if err != nil {
			return arrayAssignmentModelProgram{}, err
		}
		result.Values[index] = arrayAssignmentModelValue{values[0], values[1], arrayAssignmentModelValueKind(values[2]), values[3], payload, children[0], children[1]}
	}
	children, err := readArrayAssignmentU32(reader, len(result.ValueChildren))
	if err != nil {
		return arrayAssignmentModelProgram{}, err
	}
	copy(result.ValueChildren, children)
	for index := range result.Expressions {
		values, err := readArrayAssignmentU32(reader, 3)
		if err != nil {
			return arrayAssignmentModelProgram{}, err
		}
		result.Expressions[index] = arrayAssignmentModelExpression{values[0], values[1], values[2]}
	}
	for index := range result.Sites {
		values, err := readArrayAssignmentU32(reader, 7)
		if err != nil {
			return arrayAssignmentModelProgram{}, err
		}
		result.Sites[index] = arrayAssignmentModelSite{values[0], values[1], values[2], values[3], values[4], arrayAssignmentModelOperator(values[5]), values[6]}
	}
	if reader.Len() != 0 {
		return arrayAssignmentModelProgram{}, fmt.Errorf("array assignment model: trailing bytes")
	}
	if err := validateArrayAssignmentModel(result); err != nil {
		return arrayAssignmentModelProgram{}, err
	}
	return result, nil
}

func writeArrayAssignmentU32(buffer *bytes.Buffer, values ...uint32) {
	for _, value := range values {
		_ = binary.Write(buffer, binary.LittleEndian, value)
	}
}

func writeArrayAssignmentU64(buffer *bytes.Buffer, value uint64) {
	_ = binary.Write(buffer, binary.LittleEndian, value)
}

func readArrayAssignmentU32(reader *bytes.Reader, count int) ([]uint32, error) {
	result := make([]uint32, count)
	for index := range result {
		if err := binary.Read(reader, binary.LittleEndian, &result[index]); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func readArrayAssignmentU64(reader *bytes.Reader) (uint64, error) {
	var result uint64
	if err := binary.Read(reader, binary.LittleEndian, &result); err != nil {
		return 0, err
	}
	return result, nil
}

func assertArrayAssignmentModelFieldKinds(t *testing.T) {
	t.Helper()
	allowed := map[reflect.Type]bool{
		reflect.TypeOf(arrayAssignmentModelType{}): true, reflect.TypeOf(semanticabi.PatternRecord{}): true,
		reflect.TypeOf(semanticabi.PatternEdge{}): true, reflect.TypeOf(semanticabi.PatternBindingRecord{}): true,
		reflect.TypeOf(arrayAssignmentModelValue{}): true, reflect.TypeOf(arrayAssignmentModelExpression{}): true,
		reflect.TypeOf(arrayAssignmentModelSite{}): true,
	}
	for _, model := range []reflect.Type{
		reflect.TypeOf(arrayAssignmentModelType{}), reflect.TypeOf(arrayAssignmentModelValue{}),
		reflect.TypeOf(arrayAssignmentModelExpression{}), reflect.TypeOf(arrayAssignmentModelSite{}),
		reflect.TypeOf(arrayAssignmentModelProgram{}),
	} {
		for index := 0; index < model.NumField(); index++ {
			field := model.Field(index)
			if field.Type.Kind() == reflect.Uint8 || field.Type.Kind() == reflect.Uint32 || field.Type.Kind() == reflect.Uint64 {
				continue
			}
			if field.Type.Kind() == reflect.Slice && (field.Type.Elem().Kind() == reflect.Uint32 || allowed[field.Type.Elem()]) {
				continue
			}
			t.Fatalf("field %s.%s admits non-image carrier %s", model.Name(), field.Name, field.Type)
		}
	}
}

func TestArrayAssignmentModelCodecRejectsMalformedRecords(t *testing.T) {
	base := arrayAssignmentFeasibilityProgram()
	tests := []struct {
		name   string
		mutate func(*arrayAssignmentModelProgram)
	}{
		{"duplicate_type", func(p *arrayAssignmentModelProgram) { p.Types[1].ID = p.Types[0].ID }},
		{"bad_pattern_binding", func(p *arrayAssignmentModelProgram) { p.Patterns[0].Binding = 9999 }},
		{"pattern_cycle", func(p *arrayAssignmentModelProgram) {
			p.Patterns[0].Kind = semanticabi.PatternTyped
			p.Patterns[0].Type = arrayAssignmentTypeI32
			p.Patterns[0].Child = 0
		}},
		{"unknown_value_child", func(p *arrayAssignmentModelProgram) { p.ValueChildren[0] = 9999 }},
		{"unknown_expression", func(p *arrayAssignmentModelProgram) { p.Sites[0].Expression = 9999 }},
		{"foreign_binding_window", func(p *arrayAssignmentModelProgram) { p.Sites[0].BindingStart++ }},
		{"invalid_operator", func(p *arrayAssignmentModelProgram) { p.Sites[0].Operator = 0 }},
		{"dynamic_retains_pattern", func(p *arrayAssignmentModelProgram) { p.Sites[8].Pattern = 1 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := cloneArrayAssignmentModel(base)
			test.mutate(&program)
			if _, err := encodeArrayAssignmentModel(program); err == nil {
				t.Fatal("malformed array assignment model encoded")
			}
		})
	}
	encoded, err := encodeArrayAssignmentModel(base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeArrayAssignmentModel(encoded[:len(encoded)-1]); err == nil {
		t.Fatal("truncated model decoded")
	}
	if _, err := decodeArrayAssignmentModel(append(encoded, 0)); err == nil {
		t.Fatal("model with trailing byte decoded")
	}
}

func cloneArrayAssignmentModel(source arrayAssignmentModelProgram) arrayAssignmentModelProgram {
	result := source
	result.Types = append([]arrayAssignmentModelType(nil), source.Types...)
	result.Patterns = append([]semanticabi.PatternRecord(nil), source.Patterns...)
	result.Edges = append([]semanticabi.PatternEdge(nil), source.Edges...)
	result.Bindings = append([]semanticabi.PatternBindingRecord(nil), source.Bindings...)
	result.Values = append([]arrayAssignmentModelValue(nil), source.Values...)
	result.ValueChildren = append([]uint32(nil), source.ValueChildren...)
	result.Expressions = append([]arrayAssignmentModelExpression(nil), source.Expressions...)
	result.Sites = append([]arrayAssignmentModelSite(nil), source.Sites...)
	return result
}

type arrayAssignmentPatternBuilder struct {
	patterns []semanticabi.PatternRecord
	edges    []semanticabi.PatternEdge
}

func emptyArrayAssignmentPattern(kind semanticabi.PatternKind) semanticabi.PatternRecord {
	return semanticabi.PatternRecord{Kind: kind, Type: semanticabi.NoIndex, Constant: semanticabi.NoIndex, Binding: semanticabi.NoIndex, Child: semanticabi.NoIndex, RestBinding: semanticabi.NoIndex}
}

func (builder *arrayAssignmentPatternBuilder) binding(binding uint32) uint32 {
	record := emptyArrayAssignmentPattern(semanticabi.PatternBinding)
	record.Binding = binding
	return builder.add(record)
}

func (builder *arrayAssignmentPatternBuilder) wildcard() uint32 {
	return builder.add(emptyArrayAssignmentPattern(semanticabi.PatternWildcard))
}

func (builder *arrayAssignmentPatternBuilder) typed(typeID, child uint32) uint32 {
	record := emptyArrayAssignmentPattern(semanticabi.PatternTyped)
	record.Type, record.Child = typeID, child
	return builder.add(record)
}

func (builder *arrayAssignmentPatternBuilder) composite(kind semanticabi.PatternKind, typeID uint32, selectors, children []uint32, rest uint32, hasRest bool) uint32 {
	record := emptyArrayAssignmentPattern(kind)
	record.Type = typeID
	record.EdgeStart, record.EdgeCount = uint32(len(builder.edges)), uint32(len(children))
	for index, child := range children {
		edgeKind := semanticabi.PatternSelectorArrayElement
		if kind == semanticabi.PatternStruct {
			edgeKind = semanticabi.PatternSelectorNamedField
		}
		builder.edges = append(builder.edges, semanticabi.PatternEdge{Kind: edgeKind, Selector: selectors[index], Pattern: child, Binding: semanticabi.NoIndex, Type: semanticabi.NoIndex})
	}
	if hasRest {
		record.Flags = semanticabi.PatternFlagHasRest
		record.RestBinding = rest
	}
	return builder.add(record)
}

func (builder *arrayAssignmentPatternBuilder) add(record semanticabi.PatternRecord) uint32 {
	id := uint32(len(builder.patterns))
	builder.patterns = append(builder.patterns, record)
	return id
}

type arrayAssignmentValueBuilder struct {
	values   []arrayAssignmentModelValue
	children []uint32
	next     uint32
}

func (builder *arrayAssignmentValueBuilder) immediate(typeID uint32, payload uint64) uint32 {
	builder.next++
	id := builder.next
	builder.values = append(builder.values, arrayAssignmentModelValue{ID: id, TypeID: typeID, Kind: arrayAssignmentValueImmediate, Payload: payload})
	return id
}

func (builder *arrayAssignmentValueBuilder) composite(typeID uint32, kind arrayAssignmentModelValueKind, children ...uint32) uint32 {
	builder.next++
	id := builder.next
	start := uint32(len(builder.children))
	builder.children = append(builder.children, children...)
	builder.values = append(builder.values, arrayAssignmentModelValue{ID: id, TypeID: typeID, Kind: kind, ChildStart: start, ChildCount: uint32(len(children))})
	return id
}

func arrayAssignmentFeasibilityProgram() arrayAssignmentModelProgram {
	bindings := []semanticabi.PatternBindingRecord{
		{Name: arrayAssignmentNameFirst, Type: arrayAssignmentTypeI32}, {Name: arrayAssignmentNameSecond, Type: arrayAssignmentTypeI32}, {Name: arrayAssignmentNameTail, Type: arrayAssignmentTypeArray},
		{Name: arrayAssignmentNameX1, Type: arrayAssignmentTypeI32}, {Name: arrayAssignmentNameY1, Type: arrayAssignmentTypeI32}, {Name: arrayAssignmentNameX2, Type: arrayAssignmentTypeI32}, {Name: arrayAssignmentNameY2, Type: arrayAssignmentTypeI32}, {Name: arrayAssignmentNameRest, Type: arrayAssignmentTypeArray},
		{Name: arrayAssignmentNameMiddle, Type: arrayAssignmentTypeI32},
		{Name: arrayAssignmentNameA, Type: arrayAssignmentTypeI32}, {Name: arrayAssignmentNameB, Type: arrayAssignmentTypeI32},
		{Name: arrayAssignmentNameErrorFirst, Type: arrayAssignmentTypeI32}, {Name: arrayAssignmentNameErrorSecond, Type: arrayAssignmentTypeI32}, {Name: arrayAssignmentNameErrorThird, Type: arrayAssignmentTypeI32},
		{Name: arrayAssignmentNameRestFirst, Type: arrayAssignmentTypeI32}, {Name: arrayAssignmentNameRestSecond, Type: arrayAssignmentTypeI32}, {Name: arrayAssignmentNameRestTail, Type: arrayAssignmentTypeArray},
		{Name: arrayAssignmentNameTypedFirst, Type: arrayAssignmentTypeI32}, {Name: arrayAssignmentNameTypedSecond, Type: arrayAssignmentTypeI32},
	}
	p := &arrayAssignmentPatternBuilder{}
	flat := p.composite(semanticabi.PatternArray, arrayAssignmentTypeArray, []uint32{0, 1}, []uint32{p.binding(0), p.binding(1)}, 2, true)
	pointOne := p.composite(semanticabi.PatternStruct, arrayAssignmentTypePoint, []uint32{1, 2}, []uint32{p.binding(3), p.binding(4)}, semanticabi.NoIndex, false)
	pointTwo := p.composite(semanticabi.PatternStruct, arrayAssignmentTypePoint, []uint32{1, 2}, []uint32{p.binding(5), p.binding(6)}, semanticabi.NoIndex, false)
	nested := p.composite(semanticabi.PatternArray, arrayAssignmentTypeArray, []uint32{0, 1}, []uint32{pointOne, pointTwo}, 7, true)
	middleTyped := p.typed(arrayAssignmentTypeI32, p.binding(8))
	wildcard := p.composite(semanticabi.PatternArray, arrayAssignmentTypeArray, []uint32{0, 1, 2}, []uint32{p.wildcard(), middleTyped, p.wildcard()}, semanticabi.NoIndex, false)
	pair := p.composite(semanticabi.PatternArray, arrayAssignmentTypeArray, []uint32{0, 1}, []uint32{p.binding(9), p.binding(10)}, semanticabi.NoIndex, false)
	exactError := p.composite(semanticabi.PatternArray, arrayAssignmentTypeArray, []uint32{0, 1, 2}, []uint32{p.binding(11), p.binding(12), p.binding(13)}, semanticabi.NoIndex, false)
	restError := p.composite(semanticabi.PatternArray, arrayAssignmentTypeArray, []uint32{0, 1}, []uint32{p.binding(14), p.binding(15)}, 16, true)
	typedError := p.composite(semanticabi.PatternArray, arrayAssignmentTypeArray, []uint32{0, 1}, []uint32{p.typed(arrayAssignmentTypeI32, p.binding(17)), p.typed(arrayAssignmentTypeI32, p.binding(18))}, semanticabi.NoIndex, false)

	v := &arrayAssignmentValueBuilder{next: 4000}
	integer := func(value uint64) uint32 { return v.immediate(arrayAssignmentTypeI32, value) }
	boolean := func(value bool) uint32 {
		if value {
			return v.immediate(arrayAssignmentTypeBool, 1)
		}
		return v.immediate(arrayAssignmentTypeBool, 0)
	}
	array := func(children ...uint32) uint32 {
		return v.composite(arrayAssignmentTypeArray, arrayAssignmentValueArray, children...)
	}
	point := func(x, y uint64) uint32 {
		return v.composite(arrayAssignmentTypePoint, arrayAssignmentValueStruct, integer(x), integer(y))
	}
	rhs := []uint32{
		array(integer(10), integer(20), integer(30), integer(40)),
		array(point(1, 2), point(3, 4), point(5, 6)),
		array(integer(1), integer(2), integer(3)),
		array(integer(1), integer(11)), array(integer(2), integer(12)),
		array(integer(1), integer(2)), array(integer(1)),
		array(integer(1), boolean(true)),
	}
	expressions := make([]arrayAssignmentModelExpression, len(rhs))
	for index, value := range rhs {
		expressions[index] = arrayAssignmentModelExpression{ID: uint32(5001 + index), Value: value, Event: uint32(index + 1)}
	}
	return arrayAssignmentModelProgram{
		Types: []arrayAssignmentModelType{
			{arrayAssignmentTypeI32, arrayAssignmentTypePrimitive, semanticabi.TagKindInteger, 3},
			{arrayAssignmentTypeBool, arrayAssignmentTypePrimitive, semanticabi.TagKindBool, 0},
			{arrayAssignmentTypePoint, arrayAssignmentTypeNominal, 0, 0},
			{arrayAssignmentTypeArray, arrayAssignmentTypeArrayKind, semanticabi.TagKindArray, 0},
		},
		Patterns: p.patterns, Edges: p.edges, Bindings: bindings, Values: v.values, ValueChildren: v.children, Expressions: expressions,
		Sites: []arrayAssignmentModelSite{
			{arrayAssignmentSiteFlatRest, flat, 0, 3, 5001, arrayAssignmentDeclare, 0},
			{arrayAssignmentSiteNestedPoints, nested, 3, 5, 5002, arrayAssignmentDeclare, 0},
			{arrayAssignmentSiteWildcardTyped, wildcard, 8, 1, 5003, arrayAssignmentDeclare, 0},
			{arrayAssignmentSitePairDeclare, pair, 9, 2, 5004, arrayAssignmentDeclare, 0},
			{arrayAssignmentSitePairAssign, pair, 9, 2, 5005, arrayAssignmentAssign, 0},
			{arrayAssignmentSiteExactArityError, exactError, 11, 3, 5006, arrayAssignmentDeclare, 0},
			{arrayAssignmentSiteRestArityError, restError, 14, 3, 5007, arrayAssignmentDeclare, 0},
			{arrayAssignmentSiteTransactionalTypedError, typedError, 17, 2, 5008, arrayAssignmentDeclare, 0},
			{ID: arrayAssignmentSiteRejectedDynamic, Flags: arrayAssignmentSiteDynamic},
		},
	}
}
