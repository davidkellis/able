package semanticruntime

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"
)

func preflightRangeModel(program rangeModelProgram) (rangeModelPreflight, error) {
	if err := validateRangeModel(program); err != nil {
		return rangeModelPreflight{}, err
	}
	result := rangeModelPreflight{Executable: 1}
	for _, site := range program.Sites {
		if site.Flags&rangeModelDynamic != 0 {
			result.DynamicSites++
			result.Executable = 0
		} else {
			result.StaticSites++
		}
	}
	return result, nil
}

func validateRangeModel(program rangeModelProgram) error {
	expressions := make(map[uint32]rangeModelExpression)
	for _, expression := range program.Expressions {
		_, _, supported := rangeModelIntegerKind(expression.Aux)
		if expression.ID == 0 || expressions[expression.ID].ID != 0 || !supported ||
			expression.Aux == 5 || expression.Aux == 10 {
			return fmt.Errorf("range model: invalid endpoint expression %d", expression.ID)
		}
		cellValue := newRangeModelImmediateValue(expression.Aux, expression.Payload)
		bits, signed, _ := rangeModelIntegerKind(expression.Aux)
		if !rangeModelIntegerFits(cellValue, bits, signed) {
			return fmt.Errorf("range model: endpoint expression %d is out of range", expression.ID)
		}
		expressions[expression.ID] = expression
	}
	protocols := make(map[uint32]rangeModelProtocol)
	for _, protocol := range program.Protocols {
		_, _, startOK := rangeModelIntegerKind(protocol.StartAux)
		_, _, endOK := rangeModelIntegerKind(protocol.EndAux)
		_, _, outputOK := rangeModelIntegerKind(protocol.OutputAux)
		if protocol.ID == 0 || protocols[protocol.ID].ID != 0 ||
			!startOK || !endOK || !outputOK ||
			protocol.InclusiveTarget == 0 || protocol.ExclusiveTarget == 0 {
			return fmt.Errorf("range model: invalid protocol %d", protocol.ID)
		}
		protocols[protocol.ID] = protocol
	}
	sites := make(map[uint32]bool)
	for _, site := range program.Sites {
		if site.ID == 0 || sites[site.ID] ||
			site.Context < rangeModelValueContext || site.Context > rangeModelLoopContext ||
			site.Flags & ^(rangeModelInclusive|rangeModelDynamic) != 0 {
			return fmt.Errorf("range model: invalid site %d", site.ID)
		}
		sites[site.ID] = true
		if site.Flags&rangeModelDynamic != 0 {
			if site.StartExpression != 0 || site.EndExpression != 0 || site.Protocol != 0 || site.ElementAux != 0 {
				return fmt.Errorf("range model: dynamic site %d retains static endpoints", site.ID)
			}
			continue
		}
		start := expressions[site.StartExpression]
		end := expressions[site.EndExpression]
		protocol := protocols[site.Protocol]
		if start.ID == 0 || end.ID == 0 || protocol.ID == 0 ||
			start.Aux != protocol.StartAux || end.Aux != protocol.EndAux ||
			site.ElementAux != protocol.OutputAux {
			return fmt.Errorf("range model: site %d endpoint type mismatch", site.ID)
		}
	}
	return nil
}

func encodeRangeModel(program rangeModelProgram) ([]byte, error) {
	if err := validateRangeModel(program); err != nil {
		return nil, err
	}
	var result bytes.Buffer
	result.WriteString("ARM1")
	writeRangeModelU32(&result, uint32(len(program.Expressions)), uint32(len(program.Protocols)), uint32(len(program.Sites)))
	for _, expression := range program.Expressions {
		writeRangeModelU32(&result, expression.ID, expression.Aux)
		writeRangeModelU64(&result, expression.Payload)
		writeRangeModelU32(&result, expression.Event)
	}
	for _, protocol := range program.Protocols {
		writeRangeModelU32(
			&result, protocol.ID, protocol.StartAux, protocol.EndAux,
			protocol.OutputAux, protocol.InclusiveTarget, protocol.ExclusiveTarget,
		)
	}
	for _, site := range program.Sites {
		writeRangeModelU32(
			&result, site.ID, site.StartExpression, site.EndExpression,
			site.Protocol, site.ElementAux, uint32(site.Context), site.Flags,
		)
	}
	return result.Bytes(), nil
}

func decodeRangeModel(encoded []byte) (rangeModelProgram, error) {
	reader := bytes.NewReader(encoded)
	magic := make([]byte, 4)
	if _, err := reader.Read(magic); err != nil || string(magic) != "ARM1" {
		return rangeModelProgram{}, fmt.Errorf("range model: invalid encoding")
	}
	counts, err := readRangeModelU32(reader, 3)
	if err != nil {
		return rangeModelProgram{}, err
	}
	result := rangeModelProgram{
		Expressions: make([]rangeModelExpression, counts[0]),
		Protocols:   make([]rangeModelProtocol, counts[1]),
		Sites:       make([]rangeModelSite, counts[2]),
	}
	for index := range result.Expressions {
		values, err := readRangeModelU32(reader, 2)
		if err != nil {
			return rangeModelProgram{}, err
		}
		payload, err := readRangeModelU64(reader)
		if err != nil {
			return rangeModelProgram{}, err
		}
		event, err := readRangeModelU32(reader, 1)
		if err != nil {
			return rangeModelProgram{}, err
		}
		result.Expressions[index] = rangeModelExpression{values[0], values[1], payload, event[0]}
	}
	for index := range result.Protocols {
		values, err := readRangeModelU32(reader, 6)
		if err != nil {
			return rangeModelProgram{}, err
		}
		result.Protocols[index] = rangeModelProtocol{
			values[0], values[1], values[2], values[3], values[4], values[5],
		}
	}
	for index := range result.Sites {
		values, err := readRangeModelU32(reader, 7)
		if err != nil {
			return rangeModelProgram{}, err
		}
		result.Sites[index] = rangeModelSite{
			values[0], values[1], values[2], values[3], values[4],
			rangeModelContext(values[5]), values[6],
		}
	}
	if reader.Len() != 0 {
		return rangeModelProgram{}, fmt.Errorf("range model: trailing bytes")
	}
	if err := validateRangeModel(result); err != nil {
		return rangeModelProgram{}, err
	}
	return result, nil
}

func writeRangeModelU32(buffer *bytes.Buffer, values ...uint32) {
	for _, value := range values {
		_ = binary.Write(buffer, binary.LittleEndian, value)
	}
}

func writeRangeModelU64(buffer *bytes.Buffer, value uint64) {
	_ = binary.Write(buffer, binary.LittleEndian, value)
}

func readRangeModelU32(reader *bytes.Reader, count int) ([]uint32, error) {
	result := make([]uint32, count)
	for index := range result {
		if err := binary.Read(reader, binary.LittleEndian, &result[index]); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func readRangeModelU64(reader *bytes.Reader) (uint64, error) {
	var result uint64
	if err := binary.Read(reader, binary.LittleEndian, &result); err != nil {
		return 0, err
	}
	return result, nil
}

func assertRangeModelFieldKinds(t *testing.T) {
	t.Helper()
	allowed := map[reflect.Type]bool{
		reflect.TypeOf(rangeModelExpression{}): true,
		reflect.TypeOf(rangeModelProtocol{}):   true,
		reflect.TypeOf(rangeModelSite{}):       true,
	}
	for _, model := range []reflect.Type{
		reflect.TypeOf(rangeModelExpression{}),
		reflect.TypeOf(rangeModelProtocol{}),
		reflect.TypeOf(rangeModelSite{}),
		reflect.TypeOf(rangeModelProgram{}),
	} {
		for index := 0; index < model.NumField(); index++ {
			field := model.Field(index)
			if field.Type.Kind() == reflect.Uint8 || field.Type.Kind() == reflect.Uint32 || field.Type.Kind() == reflect.Uint64 {
				continue
			}
			if field.Type.Kind() == reflect.Slice && allowed[field.Type.Elem()] {
				continue
			}
			t.Fatalf("field %s.%s admits non-image carrier %s", model.Name(), field.Name, field.Type)
		}
	}
}

func TestRangeModelCodecRejectsMalformedRecords(t *testing.T) {
	base := rangeFeasibilityProgram()
	tests := []struct {
		name   string
		mutate func(*rangeModelProgram)
	}{
		{"duplicate_expression", func(p *rangeModelProgram) { p.Expressions[1].ID = p.Expressions[0].ID }},
		{"unknown_integer_format", func(p *rangeModelProgram) { p.Expressions[0].Aux = 99 }},
		{"unknown_endpoint", func(p *rangeModelProgram) { p.Sites[0].EndExpression = 999999 }},
		{"mismatched_endpoint_type", func(p *rangeModelProgram) { p.Sites[0].ElementAux = 4 }},
		{"missing_protocol_target", func(p *rangeModelProgram) { p.Protocols[0].InclusiveTarget = 0 }},
		{"unknown_protocol", func(p *rangeModelProgram) { p.Sites[0].Protocol = 999999 }},
		{"invalid_context", func(p *rangeModelProgram) { p.Sites[0].Context = 0 }},
		{"dynamic_retains_endpoint", func(p *rangeModelProgram) { p.Sites[10].StartExpression = rangeModelExprOne }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := base
			program.Expressions = append([]rangeModelExpression(nil), base.Expressions...)
			program.Protocols = append([]rangeModelProtocol(nil), base.Protocols...)
			program.Sites = append([]rangeModelSite(nil), base.Sites...)
			test.mutate(&program)
			if _, err := encodeRangeModel(program); err == nil {
				t.Fatal("malformed range model encoded")
			}
		})
	}
	encoded, err := encodeRangeModel(base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeRangeModel(encoded[:len(encoded)-1]); err == nil {
		t.Fatal("truncated range model decoded")
	}
	if _, err := decodeRangeModel(append(encoded, 0)); err == nil {
		t.Fatal("range model with trailing byte decoded")
	}
}
