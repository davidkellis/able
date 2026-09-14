package semanticruntime

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"
)

func preflightImplicitMemberModel(program implicitMemberModelProgram) (implicitMemberModelPreflight, error) {
	if err := validateImplicitMemberModel(program); err != nil {
		return implicitMemberModelPreflight{}, err
	}
	result := implicitMemberModelPreflight{Executable: 1}
	for _, site := range program.Sites {
		if site.Flags&implicitSiteFlagDynamic != 0 {
			result.DynamicSites++
			result.Executable = 0
		} else {
			result.StaticSites++
		}
	}
	return result, nil
}

func validateImplicitMemberModel(program implicitMemberModelProgram) error {
	members := make(map[uint32]implicitMemberModelMember)
	for _, member := range program.Members {
		if member.ID == 0 || member.ReceiverTypeID == 0 || members[member.ID].ID != 0 ||
			member.Kind < implicitModelField || member.Kind > implicitModelMethod {
			return fmt.Errorf("implicit-member model: invalid member %d", member.ID)
		}
		if member.Kind == implicitModelField && member.MethodTarget != 0 {
			return fmt.Errorf("implicit-member model: field %d has method target", member.ID)
		}
		if member.Kind == implicitModelMethod && member.MethodTarget == 0 {
			return fmt.Errorf("implicit-member model: method %d has no target", member.ID)
		}
		members[member.ID] = member
	}
	functions := make(map[uint32]implicitMemberModelFunction)
	for _, function := range program.Functions {
		end := uint64(function.InstructionStart) + uint64(function.InstructionCount)
		if function.ID == 0 || function.ParameterCount == 0 ||
			function.RegisterCount == 0 || function.InstructionCount == 0 ||
			end > uint64(len(program.Instructions)) || functions[function.ID].ID != 0 {
			return fmt.Errorf("implicit-member model: invalid function %d", function.ID)
		}
		functions[function.ID] = function
	}
	for _, member := range program.Members {
		if member.Kind == implicitModelMethod && functions[member.MethodTarget].ID == 0 {
			return fmt.Errorf("implicit-member model: method %d target is absent", member.ID)
		}
	}
	for _, function := range program.Functions {
		code := program.Instructions[function.InstructionStart : function.InstructionStart+function.InstructionCount]
		for _, instruction := range code {
			if err := validateImplicitMemberInstruction(instruction, function, members); err != nil {
				return err
			}
		}
		if code[len(code)-1].Opcode != implicitModelReturn {
			return fmt.Errorf("implicit-member model: function %d has no return", function.ID)
		}
	}
	sites := make(map[uint32]bool)
	for _, site := range program.Sites {
		if site.ID == 0 || sites[site.ID] ||
			site.ReceiverSource < implicitModelFirstParameter || site.ReceiverSource > implicitModelPipeSubject ||
			site.Flags & ^(implicitSiteFlagDynamic|implicitSiteFlagIteratorAdjacent) != 0 {
			return fmt.Errorf("implicit-member model: invalid site %d", site.ID)
		}
		sites[site.ID] = true
		if site.Flags&implicitSiteFlagDynamic != 0 {
			continue
		}
		if site.ReceiverTypeID == 0 {
			return fmt.Errorf("implicit-member model: site %d has no receiver type", site.ID)
		}
		switch site.ReceiverSource {
		case implicitModelFirstParameter:
			if functions[site.FunctionTarget].ID == 0 || site.MemberTarget != 0 {
				return fmt.Errorf("implicit-member model: site %d has invalid function target", site.ID)
			}
			if receiverType, err := implicitMemberFunctionReceiverType(program, functions[site.FunctionTarget], members); err != nil || receiverType != site.ReceiverTypeID {
				return fmt.Errorf("implicit-member model: site %d receiver target mismatch: %w", site.ID, err)
			}
		case implicitModelPipeSubject:
			member := members[site.MemberTarget]
			if site.FunctionTarget != 0 || member.Kind != implicitModelMethod || member.ReceiverTypeID != site.ReceiverTypeID {
				return fmt.Errorf("implicit-member model: site %d has invalid pipe target", site.ID)
			}
		}
	}
	return nil
}

func implicitMemberFunctionReceiverType(program implicitMemberModelProgram, function implicitMemberModelFunction, members map[uint32]implicitMemberModelMember) (uint32, error) {
	var receiverType uint32
	code := program.Instructions[function.InstructionStart : function.InstructionStart+function.InstructionCount]
	for _, instruction := range code {
		if instruction.Opcode != implicitModelLoadMember && instruction.Opcode != implicitModelStoreMember {
			continue
		}
		memberType := members[instruction.B].ReceiverTypeID
		if receiverType != 0 && receiverType != memberType {
			return 0, fmt.Errorf("function %d mixes receiver types", function.ID)
		}
		receiverType = memberType
	}
	if receiverType == 0 {
		return 0, fmt.Errorf("function %d has no implicit member", function.ID)
	}
	return receiverType, nil
}

func validateImplicitMemberInstruction(instruction implicitMemberModelInstruction, function implicitMemberModelFunction, members map[uint32]implicitMemberModelMember) error {
	if instruction.Opcode < implicitModelLoadMember || instruction.Opcode > implicitModelReturn || instruction.A >= function.RegisterCount {
		return fmt.Errorf("implicit-member model: invalid instruction in function %d", function.ID)
	}
	switch instruction.Opcode {
	case implicitModelLoadMember, implicitModelStoreMember:
		if members[instruction.B].Kind != implicitModelField {
			return fmt.Errorf("implicit-member model: function %d references invalid field %d", function.ID, instruction.B)
		}
	case implicitModelLoadParameter:
		if instruction.B >= function.ParameterCount {
			return fmt.Errorf("implicit-member model: function %d parameter out of range", function.ID)
		}
	case implicitModelAdd, implicitModelMultiply:
		if instruction.B >= function.RegisterCount || instruction.C >= function.RegisterCount {
			return fmt.Errorf("implicit-member model: function %d operand out of range", function.ID)
		}
	case implicitModelInvokeUnaryParameter:
		if instruction.B >= function.ParameterCount || instruction.C >= function.RegisterCount {
			return fmt.Errorf("implicit-member model: function %d unary invocation out of range", function.ID)
		}
	case implicitModelInvokeBinaryParameter:
		if instruction.B >= function.ParameterCount || instruction.C >= function.RegisterCount || instruction.D >= function.RegisterCount {
			return fmt.Errorf("implicit-member model: function %d binary invocation out of range", function.ID)
		}
	}
	return nil
}

func encodeImplicitMemberModel(program implicitMemberModelProgram) ([]byte, error) {
	if err := validateImplicitMemberModel(program); err != nil {
		return nil, err
	}
	var result bytes.Buffer
	result.WriteString("AIM2")
	writeImplicitMemberU32(&result, uint32(len(program.Members)), uint32(len(program.Instructions)), uint32(len(program.Functions)), uint32(len(program.Sites)))
	for _, member := range program.Members {
		writeImplicitMemberU32(&result, member.ID, member.ReceiverTypeID, uint32(member.Kind), member.FieldIndex, member.MethodTarget)
	}
	for _, instruction := range program.Instructions {
		writeImplicitMemberU32(&result, uint32(instruction.Opcode), instruction.A, instruction.B, instruction.C, instruction.D)
	}
	for _, function := range program.Functions {
		writeImplicitMemberU32(&result, function.ID, function.ParameterCount, function.RegisterCount, function.InstructionStart, function.InstructionCount)
	}
	for _, site := range program.Sites {
		writeImplicitMemberU32(&result, site.ID, uint32(site.ReceiverSource), site.ReceiverTypeID, site.FunctionTarget, site.MemberTarget, site.Flags)
	}
	return result.Bytes(), nil
}

func decodeImplicitMemberModel(encoded []byte) (implicitMemberModelProgram, error) {
	reader := bytes.NewReader(encoded)
	magic := make([]byte, 4)
	if _, err := reader.Read(magic); err != nil || string(magic) != "AIM2" {
		return implicitMemberModelProgram{}, fmt.Errorf("implicit-member model: invalid encoding")
	}
	counts, err := readImplicitMemberU32(reader, 4)
	if err != nil {
		return implicitMemberModelProgram{}, err
	}
	result := implicitMemberModelProgram{
		Members: make([]implicitMemberModelMember, counts[0]), Instructions: make([]implicitMemberModelInstruction, counts[1]),
		Functions: make([]implicitMemberModelFunction, counts[2]), Sites: make([]implicitMemberModelSite, counts[3]),
	}
	for index := range result.Members {
		values, err := readImplicitMemberU32(reader, 5)
		if err != nil {
			return implicitMemberModelProgram{}, err
		}
		result.Members[index] = implicitMemberModelMember{values[0], values[1], implicitMemberModelKind(values[2]), values[3], values[4]}
	}
	for index := range result.Instructions {
		values, err := readImplicitMemberU32(reader, 5)
		if err != nil {
			return implicitMemberModelProgram{}, err
		}
		result.Instructions[index] = implicitMemberModelInstruction{implicitMemberModelOpcode(values[0]), values[1], values[2], values[3], values[4]}
	}
	for index := range result.Functions {
		values, err := readImplicitMemberU32(reader, 5)
		if err != nil {
			return implicitMemberModelProgram{}, err
		}
		result.Functions[index] = implicitMemberModelFunction{values[0], values[1], values[2], values[3], values[4]}
	}
	for index := range result.Sites {
		values, err := readImplicitMemberU32(reader, 6)
		if err != nil {
			return implicitMemberModelProgram{}, err
		}
		result.Sites[index] = implicitMemberModelSite{values[0], implicitMemberReceiverSource(values[1]), values[2], values[3], values[4], values[5]}
	}
	if reader.Len() != 0 {
		return implicitMemberModelProgram{}, fmt.Errorf("implicit-member model: trailing bytes")
	}
	if err := validateImplicitMemberModel(result); err != nil {
		return implicitMemberModelProgram{}, err
	}
	return result, nil
}

func writeImplicitMemberU32(buffer *bytes.Buffer, values ...uint32) {
	for _, value := range values {
		_ = binary.Write(buffer, binary.LittleEndian, value)
	}
}

func readImplicitMemberU32(reader *bytes.Reader, count int) ([]uint32, error) {
	result := make([]uint32, count)
	for index := range result {
		if err := binary.Read(reader, binary.LittleEndian, &result[index]); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func assertImplicitMemberModelFieldKinds(t *testing.T) {
	t.Helper()
	allowed := map[reflect.Type]bool{
		reflect.TypeOf(implicitMemberModelMember{}):      true,
		reflect.TypeOf(implicitMemberModelInstruction{}): true,
		reflect.TypeOf(implicitMemberModelFunction{}):    true,
		reflect.TypeOf(implicitMemberModelSite{}):        true,
	}
	for _, model := range []reflect.Type{
		reflect.TypeOf(implicitMemberModelMember{}), reflect.TypeOf(implicitMemberModelInstruction{}),
		reflect.TypeOf(implicitMemberModelFunction{}), reflect.TypeOf(implicitMemberModelSite{}),
		reflect.TypeOf(implicitMemberModelProgram{}),
	} {
		for index := 0; index < model.NumField(); index++ {
			field := model.Field(index)
			if field.Type.Kind() == reflect.Uint8 || field.Type.Kind() == reflect.Uint32 {
				continue
			}
			if field.Type.Kind() == reflect.Slice && allowed[field.Type.Elem()] {
				continue
			}
			t.Fatalf("field %s.%s admits non-image carrier %s", model.Name(), field.Name, field.Type)
		}
	}
}

func TestImplicitMemberModelCodecRejectsMalformedRecords(t *testing.T) {
	base := implicitMemberFeasibilityProgram()
	tests := []struct {
		name   string
		mutate func(*implicitMemberModelProgram)
	}{
		{"missing_method_target", func(p *implicitMemberModelProgram) { p.Members[1].MethodTarget = 0 }},
		{"bad_instruction_window", func(p *implicitMemberModelProgram) { p.Functions[0].InstructionCount = uint32(len(p.Instructions) + 1) }},
		{"zero_parameter_receiver", func(p *implicitMemberModelProgram) { p.Functions[0].ParameterCount = 0 }},
		{"invalid_pipe_field", func(p *implicitMemberModelProgram) { p.Sites[1].MemberTarget = implicitMemberBoxValue }},
		{"unknown_static_function", func(p *implicitMemberModelProgram) { p.Sites[0].FunctionTarget = 999999 }},
		{"receiver_target_mismatch", func(p *implicitMemberModelProgram) { p.Sites[0].ReceiverTypeID = implicitTypeBox }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := base
			program.Members = append([]implicitMemberModelMember(nil), base.Members...)
			program.Functions = append([]implicitMemberModelFunction(nil), base.Functions...)
			program.Sites = append([]implicitMemberModelSite(nil), base.Sites...)
			test.mutate(&program)
			if _, err := encodeImplicitMemberModel(program); err == nil {
				t.Fatal("malformed model encoded")
			}
		})
	}
	encoded, err := encodeImplicitMemberModel(base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeImplicitMemberModel(encoded[:len(encoded)-1]); err == nil {
		t.Fatal("truncated model decoded")
	}
	if _, err := decodeImplicitMemberModel(append(encoded, 0)); err == nil {
		t.Fatal("model with trailing byte decoded")
	}
}
