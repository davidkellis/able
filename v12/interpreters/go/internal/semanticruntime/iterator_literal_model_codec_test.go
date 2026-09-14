package semanticruntime

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"
)

var iteratorModelMagic = [4]byte{'A', 'I', 'F', '1'}

func encodeIteratorModel(program iteratorModelProgram) ([]byte, error) {
	if err := validateIteratorModel(program); err != nil {
		return nil, err
	}
	var output bytes.Buffer
	output.Write(iteratorModelMagic[:])
	writeCount := func(length int) { _ = binary.Write(&output, binary.LittleEndian, uint32(length)) }
	write := func(values ...any) {
		for _, value := range values {
			_ = binary.Write(&output, binary.LittleEndian, value)
		}
	}
	writeCount(len(program.Types))
	for _, value := range program.Types {
		write(value.ID, uint8(value.Kind), value.Element)
	}
	writeCount(len(program.Constants))
	for _, value := range program.Constants {
		write(value.ID, value.Type, value.Tag, value.Aux, value.Payload)
	}
	writeCount(len(program.Instructions))
	for _, value := range program.Instructions {
		write(uint8(value.Opcode), value.A, value.B, value.C)
	}
	writeCount(len(program.Captures))
	for _, value := range program.Captures {
		write(uint8(value.Kind), value.SourceSlot)
	}
	writeCount(len(program.Cleanups))
	for _, value := range program.Cleanups {
		write(value.Capture, value.Amount)
	}
	writeCount(len(program.Generators))
	for _, value := range program.Generators {
		write(
			value.ID, value.ElementType, value.InstructionStart,
			value.InstructionCount, value.LocalCount, value.CaptureStart,
			value.CaptureCount, value.CleanupStart, value.CleanupCount,
			value.Flags,
		)
	}
	writeCount(len(program.Sites))
	for _, value := range program.Sites {
		write(value.ID, value.Generator, value.Flags)
	}
	return output.Bytes(), nil
}

type iteratorModelDecoder struct {
	data   []byte
	offset int
}

func decodeIteratorModel(data []byte) (iteratorModelProgram, error) {
	decoder := iteratorModelDecoder{data: data}
	magic, err := decoder.take(len(iteratorModelMagic))
	if err != nil || !bytes.Equal(magic, iteratorModelMagic[:]) {
		return iteratorModelProgram{}, fmt.Errorf("iterator model: invalid image header")
	}
	var program iteratorModelProgram
	if program.Types, err = decodeIteratorModelSlice(&decoder, func() (iteratorModelType, error) {
		id, err := decoder.u32()
		kind, kindErr := decoder.u8()
		element, elementErr := decoder.u32()
		return iteratorModelType{ID: id, Kind: iteratorModelTypeKind(kind), Element: element}, firstIteratorModelError(err, kindErr, elementErr)
	}); err != nil {
		return program, err
	}
	if program.Constants, err = decodeIteratorModelSlice(&decoder, func() (iteratorModelConstant, error) {
		id, first := decoder.u32()
		typeID, second := decoder.u32()
		tag, third := decoder.u32()
		aux, fourth := decoder.u32()
		payload, fifth := decoder.u64()
		return iteratorModelConstant{ID: id, Type: typeID, Tag: tag, Aux: aux, Payload: payload}, firstIteratorModelError(first, second, third, fourth, fifth)
	}); err != nil {
		return program, err
	}
	if program.Instructions, err = decodeIteratorModelSlice(&decoder, func() (iteratorModelInstruction, error) {
		opcode, first := decoder.u8()
		a, second := decoder.u32()
		b, third := decoder.u32()
		c, fourth := decoder.u32()
		return iteratorModelInstruction{Opcode: iteratorModelOpcode(opcode), A: a, B: b, C: c}, firstIteratorModelError(first, second, third, fourth)
	}); err != nil {
		return program, err
	}
	if program.Captures, err = decodeIteratorModelSlice(&decoder, func() (iteratorModelCapture, error) {
		kind, first := decoder.u8()
		slot, second := decoder.u32()
		return iteratorModelCapture{Kind: iteratorModelCaptureKind(kind), SourceSlot: slot}, firstIteratorModelError(first, second)
	}); err != nil {
		return program, err
	}
	if program.Cleanups, err = decodeIteratorModelSlice(&decoder, func() (iteratorModelCleanup, error) {
		capture, first := decoder.u32()
		amount, second := decoder.u32()
		return iteratorModelCleanup{Capture: capture, Amount: amount}, firstIteratorModelError(first, second)
	}); err != nil {
		return program, err
	}
	if program.Generators, err = decodeIteratorModelSlice(&decoder, func() (iteratorModelGenerator, error) {
		values := make([]uint32, 10)
		for index := range values {
			values[index], err = decoder.u32()
			if err != nil {
				return iteratorModelGenerator{}, err
			}
		}
		return iteratorModelGenerator{
			ID: values[0], ElementType: values[1], InstructionStart: values[2],
			InstructionCount: values[3], LocalCount: values[4], CaptureStart: values[5],
			CaptureCount: values[6], CleanupStart: values[7], CleanupCount: values[8], Flags: values[9],
		}, nil
	}); err != nil {
		return program, err
	}
	if program.Sites, err = decodeIteratorModelSlice(&decoder, func() (iteratorModelSite, error) {
		id, first := decoder.u32()
		generator, second := decoder.u32()
		flags, third := decoder.u32()
		return iteratorModelSite{ID: id, Generator: generator, Flags: flags}, firstIteratorModelError(first, second, third)
	}); err != nil {
		return program, err
	}
	if decoder.offset != len(data) {
		return program, fmt.Errorf("iterator model: trailing image bytes")
	}
	if err := validateIteratorModel(program); err != nil {
		return program, err
	}
	return program, nil
}

func decodeIteratorModelSlice[T any](decoder *iteratorModelDecoder, read func() (T, error)) ([]T, error) {
	count, err := decoder.u32()
	if err != nil {
		return nil, err
	}
	if count > 1<<20 {
		return nil, fmt.Errorf("iterator model: unreasonable record count %d", count)
	}
	values := make([]T, count)
	for index := range values {
		values[index], err = read()
		if err != nil {
			return nil, err
		}
	}
	return values, nil
}

func (decoder *iteratorModelDecoder) take(length int) ([]byte, error) {
	if length < 0 || decoder.offset+length > len(decoder.data) {
		return nil, fmt.Errorf("iterator model: truncated image")
	}
	value := decoder.data[decoder.offset : decoder.offset+length]
	decoder.offset += length
	return value, nil
}

func (decoder *iteratorModelDecoder) u8() (uint8, error) {
	data, err := decoder.take(1)
	if err != nil {
		return 0, err
	}
	return data[0], nil
}

func (decoder *iteratorModelDecoder) u32() (uint32, error) {
	data, err := decoder.take(4)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(data), nil
}

func (decoder *iteratorModelDecoder) u64() (uint64, error) {
	data, err := decoder.take(8)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint64(data), nil
}

func firstIteratorModelError(errors ...error) error {
	for _, err := range errors {
		if err != nil {
			return err
		}
	}
	return nil
}

func preflightIteratorModel(program iteratorModelProgram) (iteratorModelPreflight, error) {
	if err := validateIteratorModel(program); err != nil {
		return iteratorModelPreflight{}, err
	}
	var result iteratorModelPreflight
	for _, site := range program.Sites {
		if site.Flags&iteratorModelSiteFlagDynamic != 0 {
			result.DynamicSites++
		} else {
			result.StaticSites++
		}
	}
	if result.DynamicSites == 0 {
		result.Executable = 1
	}
	return result, nil
}

func validateIteratorModel(program iteratorModelProgram) error {
	types := make(map[uint32]iteratorModelType, len(program.Types))
	for _, value := range program.Types {
		if value.ID == 0 || types[value.ID].ID != 0 {
			return fmt.Errorf("iterator model: invalid or duplicate type %d", value.ID)
		}
		if value.Kind != iteratorModelTypePrimitive && value.Kind != iteratorModelTypeArray {
			return fmt.Errorf("iterator model: invalid type kind %d", value.Kind)
		}
		types[value.ID] = value
	}
	for _, value := range program.Types {
		if value.Kind == iteratorModelTypeArray {
			if _, ok := types[value.Element]; !ok {
				return fmt.Errorf("iterator model: Array element type %d is missing", value.Element)
			}
		} else if value.Element != 0 {
			return fmt.Errorf("iterator model: primitive type has element")
		}
	}
	constants := make(map[uint32]bool, len(program.Constants))
	for _, value := range program.Constants {
		if value.ID == 0 || constants[value.ID] {
			return fmt.Errorf("iterator model: invalid or duplicate constant %d", value.ID)
		}
		if _, ok := types[value.Type]; !ok {
			return fmt.Errorf("iterator model: constant type %d is missing", value.Type)
		}
		constants[value.ID] = true
	}
	for _, capture := range program.Captures {
		if capture.Kind != iteratorModelCaptureCell && capture.Kind != iteratorModelCaptureBinding {
			return fmt.Errorf("iterator model: invalid capture kind %d", capture.Kind)
		}
	}
	generators := make(map[uint32]bool, len(program.Generators))
	for _, generator := range program.Generators {
		if generator.ID == 0 || generators[generator.ID] {
			return fmt.Errorf("iterator model: invalid or duplicate generator %d", generator.ID)
		}
		if _, ok := types[generator.ElementType]; !ok {
			return fmt.Errorf("iterator model: generator element type %d is missing", generator.ElementType)
		}
		if generator.Flags != 0 || generator.InstructionCount == 0 || generator.LocalCount == 0 {
			return fmt.Errorf("iterator model: invalid generator %d header", generator.ID)
		}
		if !iteratorModelRange(generator.InstructionStart, generator.InstructionCount, len(program.Instructions)) ||
			!iteratorModelRange(generator.CaptureStart, generator.CaptureCount, len(program.Captures)) ||
			!iteratorModelRange(generator.CleanupStart, generator.CleanupCount, len(program.Cleanups)) {
			return fmt.Errorf("iterator model: generator %d range is invalid", generator.ID)
		}
		for offset := uint32(0); offset < generator.CleanupCount; offset++ {
			cleanup := program.Cleanups[generator.CleanupStart+offset]
			if cleanup.Capture >= generator.CaptureCount || program.Captures[generator.CaptureStart+cleanup.Capture].Kind != iteratorModelCaptureBinding {
				return fmt.Errorf("iterator model: generator %d cleanup capture is invalid", generator.ID)
			}
		}
		for pc := generator.InstructionStart; pc < generator.InstructionStart+generator.InstructionCount; pc++ {
			if err := validateIteratorModelInstruction(program.Instructions[pc], generator, constants); err != nil {
				return fmt.Errorf("iterator model: generator %d pc %d: %w", generator.ID, pc, err)
			}
		}
		generators[generator.ID] = true
	}
	sites := make(map[uint32]bool, len(program.Sites))
	for _, site := range program.Sites {
		if site.ID == 0 || sites[site.ID] || site.Flags&^iteratorModelSiteFlagDynamic != 0 {
			return fmt.Errorf("iterator model: invalid or duplicate site %d", site.ID)
		}
		if site.Flags&iteratorModelSiteFlagDynamic != 0 {
			if site.Generator != 0 {
				return fmt.Errorf("iterator model: dynamic site %d has generator", site.ID)
			}
		} else if !generators[site.Generator] {
			return fmt.Errorf("iterator model: static site %d generator is missing", site.ID)
		}
		sites[site.ID] = true
	}
	return nil
}

func validateIteratorModelInstruction(instruction iteratorModelInstruction, generator iteratorModelGenerator, constants map[uint32]bool) error {
	local := func(value uint32) bool { return value < generator.LocalCount }
	target := func(value uint32) bool {
		return value >= generator.InstructionStart && value < generator.InstructionStart+generator.InstructionCount
	}
	switch instruction.Opcode {
	case iteratorModelLoadConst:
		if !local(instruction.A) || !constants[instruction.B] {
			return fmt.Errorf("invalid load-constant operands")
		}
	case iteratorModelLoadCapture:
		if !local(instruction.A) || instruction.B >= generator.CaptureCount {
			return fmt.Errorf("invalid load-capture operands")
		}
	case iteratorModelAddConst, iteratorModelLessConst, iteratorModelEqualConst:
		if !local(instruction.A) || !local(instruction.B) || !constants[instruction.C] {
			return fmt.Errorf("invalid arithmetic operands")
		}
	case iteratorModelBranch:
		if !local(instruction.A) || !target(instruction.B) || !target(instruction.C) {
			return fmt.Errorf("invalid branch operands")
		}
	case iteratorModelJump:
		if !target(instruction.A) {
			return fmt.Errorf("invalid jump target")
		}
	case iteratorModelYield:
		if !local(instruction.A) {
			return fmt.Errorf("invalid yield operand")
		}
	case iteratorModelStop, iteratorModelReturn, iteratorModelReenter, iteratorModelRaise:
	default:
		return fmt.Errorf("unknown opcode %d", instruction.Opcode)
	}
	return nil
}

func iteratorModelRange(start uint32, count uint32, length int) bool {
	end := uint64(start) + uint64(count)
	return end <= uint64(length)
}

func assertIteratorModelFieldKinds(t *testing.T) {
	t.Helper()
	allowed := map[reflect.Kind]bool{
		reflect.Uint8: true, reflect.Uint32: true, reflect.Uint64: true,
	}
	var inspect func(reflect.Type)
	inspect = func(current reflect.Type) {
		for current.Kind() == reflect.Slice {
			current = current.Elem()
		}
		if current.Kind() != reflect.Struct {
			if !allowed[current.Kind()] {
				t.Fatalf("iterator model contains non-numeric field kind %s", current.Kind())
			}
			return
		}
		for index := 0; index < current.NumField(); index++ {
			inspect(current.Field(index).Type)
		}
	}
	inspect(reflect.TypeOf(iteratorModelProgram{}))
}

func TestIteratorLiteralModelCodecRejectsMalformedImages(t *testing.T) {
	encoded, err := encodeIteratorModel(iteratorLiteralFeasibilityProgram())
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"header":    append([]byte(nil), encoded[1:]...),
		"truncated": append([]byte(nil), encoded[:len(encoded)-1]...),
		"trailing":  append(append([]byte(nil), encoded...), 0),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := decodeIteratorModel(data); err == nil {
				t.Fatal("malformed image decoded")
			}
		})
	}
	invalid := iteratorLiteralFeasibilityProgram()
	invalid.Instructions[0].Opcode = 0
	if _, err := encodeIteratorModel(invalid); err == nil {
		t.Fatal("invalid instruction encoded")
	}
}
