package semanticruntime

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
)

var placeholderModelMagic = [4]byte{'A', 'P', 'F', '1'}

func TestPlaceholderExpressionCodecRejectsMalformedRecords(t *testing.T) {
	program := placeholderExpressionFeasibilityProgram()
	encoded, err := encodePlaceholderModel(program)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodePlaceholderModel(encoded[:len(encoded)-1]); err == nil {
		t.Fatal("truncated image was accepted")
	}
	if _, err := decodePlaceholderModel(append(append([]byte(nil), encoded...), 0)); err == nil {
		t.Fatal("trailing image byte was accepted")
	}
	invalid := program
	invalid.Sites = append([]placeholderModelSite(nil), program.Sites...)
	invalid.Sites[0].Arity = 0
	if _, err := encodePlaceholderModel(invalid); err == nil {
		t.Fatal("zero-arity placeholder site was accepted")
	}
	invalid = program
	invalid.Instructions = append([]placeholderModelInstruction(nil), program.Instructions...)
	invalid.Instructions[0].B = program.Sites[0].Arity
	if _, err := encodePlaceholderModel(invalid); err == nil {
		t.Fatal("out-of-range placeholder parameter was accepted")
	}
	invalid = program
	invalid.Instructions = append([]placeholderModelInstruction(nil), program.Instructions...)
	invalid.Instructions[0].Opcode = placeholderModelReturn + 1
	if _, err := encodePlaceholderModel(invalid); err == nil {
		t.Fatal("unknown placeholder opcode was accepted")
	}
}

func encodePlaceholderModel(program placeholderModelProgram) ([]byte, error) {
	if err := validatePlaceholderModel(program); err != nil {
		return nil, err
	}
	var output bytes.Buffer
	output.Write(placeholderModelMagic[:])
	write := func(values ...any) {
		for _, value := range values {
			_ = binary.Write(&output, binary.LittleEndian, value)
		}
	}
	write(uint32(len(program.Constants)))
	for _, value := range program.Constants {
		write(value.ID, value.Value)
	}
	write(uint32(len(program.Instructions)))
	for _, value := range program.Instructions {
		write(uint8(value.Opcode), value.A, value.B, value.C)
	}
	write(uint32(len(program.Captures)))
	for _, value := range program.Captures {
		write(value.SourceSlot)
	}
	write(uint32(len(program.Sites)))
	for _, value := range program.Sites {
		write(value.ID, value.Arity, value.RegisterCount, value.InstructionStart,
			value.InstructionCount, value.CaptureStart, value.CaptureCount, value.Flags)
	}
	return output.Bytes(), nil
}

type placeholderModelDecoder struct {
	data   []byte
	offset int
}

func decodePlaceholderModel(data []byte) (placeholderModelProgram, error) {
	decoder := placeholderModelDecoder{data: data}
	magic, err := decoder.take(4)
	if err != nil || !bytes.Equal(magic, placeholderModelMagic[:]) {
		return placeholderModelProgram{}, fmt.Errorf("placeholder model: invalid image header")
	}
	var program placeholderModelProgram
	if program.Constants, err = decodePlaceholderSlice(&decoder, func() (placeholderModelConstant, error) {
		id, first := decoder.u32()
		value, second := decoder.u64()
		return placeholderModelConstant{id, value}, firstPlaceholderError(first, second)
	}); err != nil {
		return program, err
	}
	if program.Instructions, err = decodePlaceholderSlice(&decoder, func() (placeholderModelInstruction, error) {
		opcode, first := decoder.u8()
		a, second := decoder.u32()
		b, third := decoder.u32()
		c, fourth := decoder.u32()
		return placeholderModelInstruction{placeholderModelOpcode(opcode), a, b, c}, firstPlaceholderError(first, second, third, fourth)
	}); err != nil {
		return program, err
	}
	if program.Captures, err = decodePlaceholderSlice(&decoder, func() (placeholderModelCapture, error) {
		slot, err := decoder.u32()
		return placeholderModelCapture{slot}, err
	}); err != nil {
		return program, err
	}
	if program.Sites, err = decodePlaceholderSlice(&decoder, func() (placeholderModelSite, error) {
		values := make([]uint32, 8)
		for index := range values {
			values[index], err = decoder.u32()
			if err != nil {
				return placeholderModelSite{}, err
			}
		}
		return placeholderModelSite{values[0], values[1], values[2], values[3], values[4], values[5], values[6], values[7]}, nil
	}); err != nil {
		return program, err
	}
	if decoder.offset != len(data) {
		return program, fmt.Errorf("placeholder model: trailing image bytes")
	}
	if err := validatePlaceholderModel(program); err != nil {
		return program, err
	}
	return program, nil
}

func decodePlaceholderSlice[T any](decoder *placeholderModelDecoder, read func() (T, error)) ([]T, error) {
	count, err := decoder.u32()
	if err != nil {
		return nil, err
	}
	if count > 1<<20 {
		return nil, fmt.Errorf("placeholder model: unreasonable record count %d", count)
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

func (decoder *placeholderModelDecoder) take(length int) ([]byte, error) {
	if length < 0 || decoder.offset+length > len(decoder.data) {
		return nil, fmt.Errorf("placeholder model: truncated image")
	}
	value := decoder.data[decoder.offset : decoder.offset+length]
	decoder.offset += length
	return value, nil
}

func (decoder *placeholderModelDecoder) u8() (uint8, error) {
	value, err := decoder.take(1)
	if err != nil {
		return 0, err
	}
	return value[0], nil
}

func (decoder *placeholderModelDecoder) u32() (uint32, error) {
	value, err := decoder.take(4)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(value), nil
}

func (decoder *placeholderModelDecoder) u64() (uint64, error) {
	value, err := decoder.take(8)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint64(value), nil
}

func firstPlaceholderError(errors ...error) error {
	for _, err := range errors {
		if err != nil {
			return err
		}
	}
	return nil
}

func preflightPlaceholderModel(program placeholderModelProgram) (placeholderModelPreflight, error) {
	if err := validatePlaceholderModel(program); err != nil {
		return placeholderModelPreflight{}, err
	}
	var result placeholderModelPreflight
	for _, site := range program.Sites {
		if site.Flags&placeholderModelSiteDynamic != 0 {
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

func validatePlaceholderModel(program placeholderModelProgram) error {
	constants := make(map[uint32]bool, len(program.Constants))
	for _, value := range program.Constants {
		if value.ID == 0 || constants[value.ID] {
			return fmt.Errorf("placeholder model: invalid constant %d", value.ID)
		}
		constants[value.ID] = true
	}
	sites := make(map[uint32]bool, len(program.Sites))
	for _, site := range program.Sites {
		if site.ID == 0 || site.Arity == 0 || sites[site.ID] ||
			site.InstructionStart+site.InstructionCount > uint32(len(program.Instructions)) ||
			site.CaptureStart+site.CaptureCount > uint32(len(program.Captures)) ||
			site.Flags & ^placeholderModelSiteDynamic != 0 {
			return fmt.Errorf("placeholder model: invalid site %d", site.ID)
		}
		sites[site.ID] = true
		for _, instruction := range program.Instructions[site.InstructionStart : site.InstructionStart+site.InstructionCount] {
			if instruction.Opcode < placeholderModelLoadParameter || instruction.Opcode > placeholderModelReturn {
				return fmt.Errorf("placeholder model: invalid opcode %d", instruction.Opcode)
			}
			switch instruction.Opcode {
			case placeholderModelLoadParameter:
				if instruction.A >= site.RegisterCount || instruction.B >= site.Arity {
					return fmt.Errorf("placeholder model: parameter range at site %d", site.ID)
				}
			case placeholderModelLoadConstant:
				if instruction.A >= site.RegisterCount || !constants[instruction.B] {
					return fmt.Errorf("placeholder model: constant range at site %d", site.ID)
				}
			case placeholderModelLoadCapture:
				if instruction.A >= site.RegisterCount || instruction.B >= site.CaptureCount {
					return fmt.Errorf("placeholder model: capture range at site %d", site.ID)
				}
			case placeholderModelAdd, placeholderModelMultiply:
				if instruction.A >= site.RegisterCount || instruction.B >= site.RegisterCount || instruction.C >= site.RegisterCount {
					return fmt.Errorf("placeholder model: register range at site %d", site.ID)
				}
			case placeholderModelReturn:
				if instruction.A >= site.RegisterCount {
					return fmt.Errorf("placeholder model: return range at site %d", site.ID)
				}
			}
		}
		if site.Flags == 0 && (site.InstructionCount == 0 || program.Instructions[site.InstructionStart+site.InstructionCount-1].Opcode != placeholderModelReturn) {
			return fmt.Errorf("placeholder model: static site %d has no return", site.ID)
		}
	}
	return nil
}
