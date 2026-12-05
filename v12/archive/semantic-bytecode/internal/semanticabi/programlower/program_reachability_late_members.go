package programlower

import (
	"sort"

	"able/interpreter-go/internal/semanticabi"
)

type frozenReceiverOrigin struct {
	kind     string
	typeName string
}

func frozenExactLateMemberFunction(
	program *semanticabi.ProgramImage,
	image *semanticabi.Image,
	caller,
	receiver uint32,
	before int,
	memberName string,
	arity uint32,
) (uint32, bool) {
	origins := frozenReceiverOrigins(
		program, image, caller, receiver, before, make(map[uint32]bool),
	)
	definitions := frozenOriginDefinitions(program, origins)
	if len(definitions) != 1 {
		return 0, false
	}
	functions := frozenDefinitionMemberFunctions(
		program, definitions[0], memberName, arity,
	)
	if len(functions) != 1 {
		return 0, false
	}
	return functions[0], true
}

func frozenReceiverOrigins(
	program *semanticabi.ProgramImage,
	image *semanticabi.Image,
	caller,
	register uint32,
	before int,
	visiting map[uint32]bool,
) []frozenReceiverOrigin {
	if visiting[register] {
		return nil
	}
	visiting[register] = true
	defer delete(visiting, register)

	result := make([]frozenReceiverOrigin, 0)
	registerType := frozenRegisterType(image, register)
	switch programBaseTypeName(registerType) {
	case "", "dynamic":
	case "Self":
		for _, owner := range frozenFunctionOwnerTypes(program, caller) {
			result = append(result, frozenReceiverOrigin{kind: "self", typeName: owner})
		}
	default:
		result = append(result, frozenReceiverOrigin{kind: "register", typeName: registerType})
	}

	for index := before - 1; index >= 0; index-- {
		instruction := image.Instructions[index]
		descriptor, ok := semanticabi.OpByCode(instruction.Opcode)
		if !ok || !frozenInstructionWritesRegister(descriptor, instruction, register) {
			continue
		}
		switch instruction.Opcode {
		case semanticabi.OpLoadGlobal:
			if len(instruction.Operands) >= 3 {
				name := frozenImageSymbol(image, instruction.Operands[2])
				if !frozenProgramHasGlobal(program, name) {
					result = append(result, frozenReceiverOrigin{kind: "type-ref", typeName: name})
				}
			}
		case semanticabi.OpMoveValue:
			if len(instruction.Operands) >= 2 {
				result = append(result, frozenReceiverOrigins(
					program, image, caller, instruction.Operands[1], index, visiting,
				)...)
			}
		case semanticabi.OpGetMemberValue:
			if len(instruction.Operands) >= 4 {
				owners := frozenReceiverOrigins(
					program, image, caller, instruction.Operands[2], index, visiting,
				)
				member := frozenImageSymbol(image, instruction.Operands[3])
				for _, owner := range owners {
					for _, fieldType := range frozenFieldTypes(program, owner.typeName, member) {
						result = append(result, frozenReceiverOrigin{kind: "field", typeName: fieldType})
					}
				}
			}
		}
	}
	return frozenUniqueOrigins(result)
}

func frozenInstructionWritesRegister(
	descriptor semanticabi.OpDescriptor,
	instruction semanticabi.Instruction,
	register uint32,
) bool {
	for _, operand := range descriptor.Writes {
		if int(operand) < len(instruction.Operands) &&
			instruction.Operands[operand] == register {
			return true
		}
	}
	return false
}

func frozenRegisterType(image *semanticabi.Image, register uint32) string {
	if len(image.Functions) == 0 {
		return ""
	}
	index := image.Functions[0].RegisterStart + register
	if int(index) >= len(image.RegisterTypes) {
		return ""
	}
	return frozenImageType(image, image.RegisterTypes[index])
}

func frozenImageType(image *semanticabi.Image, index uint32) string {
	if index == semanticabi.NoIndex || int(index) >= len(image.Types) {
		return ""
	}
	return frozenImageSymbol(image, image.Types[index].Name)
}

func frozenImageSymbol(image *semanticabi.Image, index uint32) string {
	if index == semanticabi.NoIndex || int(index) >= len(image.Strings) {
		return ""
	}
	return image.Strings[index]
}

func frozenProgramHasGlobal(program *semanticabi.ProgramImage, name string) bool {
	for _, global := range program.Globals {
		if program.Strings[global.Name] == name {
			return true
		}
	}
	return false
}

func frozenFunctionOwnerTypes(program *semanticabi.ProgramImage, function uint32) []string {
	result := make([]string, 0)
	for _, definition := range program.Definitions {
		if definition.TargetType == semanticabi.NoIndex {
			continue
		}
		for index := definition.MemberStart; index < definition.MemberStart+definition.MemberCount; index++ {
			member := program.DefinitionMembers[index]
			if member.Kind == semanticabi.ProgramDefinitionMemberMethod &&
				member.Function == function {
				result = append(result, program.Strings[program.Types[definition.TargetType].Name])
			}
		}
	}
	return frozenUniqueStrings(result)
}

func frozenFieldTypes(
	program *semanticabi.ProgramImage,
	owner,
	memberName string,
) []string {
	owner = programBaseTypeName(owner)
	result := make([]string, 0)
	for _, definition := range program.Definitions {
		if definition.Kind != semanticabi.ProgramDefinitionStruct ||
			programBaseTypeName(program.Strings[definition.Name]) != owner {
			continue
		}
		for index := definition.MemberStart; index < definition.MemberStart+definition.MemberCount; index++ {
			member := program.DefinitionMembers[index]
			if member.Kind == semanticabi.ProgramDefinitionMemberField &&
				program.Strings[member.Name] == memberName &&
				member.Type != semanticabi.NoIndex {
				result = append(result, program.Strings[program.Types[member.Type].Name])
			}
		}
	}
	return frozenUniqueStrings(result)
}

func frozenOriginDefinitions(
	program *semanticabi.ProgramImage,
	origins []frozenReceiverOrigin,
) []uint32 {
	seen := make(map[uint32]bool)
	for _, origin := range origins {
		name := programBaseTypeName(origin.typeName)
		for index, definition := range program.Definitions {
			if (definition.Kind == semanticabi.ProgramDefinitionStruct ||
				definition.Kind == semanticabi.ProgramDefinitionUnion) &&
				programBaseTypeName(program.Strings[definition.Name]) == name {
				seen[uint32(index)] = true
			}
		}
	}
	result := make([]uint32, 0, len(seen))
	for definition := range seen {
		result = append(result, definition)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func frozenDefinitionMemberFunctions(
	program *semanticabi.ProgramImage,
	nominalIndex uint32,
	memberName string,
	arity uint32,
) []uint32 {
	if int(nominalIndex) >= len(program.Definitions) {
		return nil
	}
	nominal := program.Definitions[nominalIndex]
	owner := programBaseTypeName(program.Strings[nominal.Name])
	seen := make(map[uint32]bool)
	for _, definition := range program.Definitions {
		if definition.TargetType == semanticabi.NoIndex ||
			definition.Package != nominal.Package ||
			programBaseTypeName(program.Strings[program.Types[definition.TargetType].Name]) != owner {
			continue
		}
		for index := definition.MemberStart; index < definition.MemberStart+definition.MemberCount; index++ {
			member := program.DefinitionMembers[index]
			if member.Kind != semanticabi.ProgramDefinitionMemberMethod ||
				member.Function == semanticabi.NoIndex ||
				program.Strings[member.Name] != memberName {
				continue
			}
			parameters := program.Functions[member.Function].ParameterCount
			if parameters == arity || parameters+1 == arity {
				seen[member.Function] = true
			}
		}
	}
	result := make([]uint32, 0, len(seen))
	for function := range seen {
		result = append(result, function)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func frozenUniqueOrigins(values []frozenReceiverOrigin) []frozenReceiverOrigin {
	seen := make(map[string]frozenReceiverOrigin)
	for _, value := range values {
		if value.typeName != "" {
			seen[value.kind+"\x00"+value.typeName] = value
		}
	}
	result := make([]frozenReceiverOrigin, 0, len(seen))
	for _, value := range seen {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].kind+"\x00"+result[i].typeName <
			result[j].kind+"\x00"+result[j].typeName
	})
	return result
}

func frozenUniqueStrings(values []string) []string {
	seen := make(map[string]bool)
	for _, value := range values {
		if value != "" {
			seen[value] = true
		}
	}
	result := make([]string, 0, len(seen))
	for value := range seen {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
