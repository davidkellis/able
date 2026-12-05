package programlower

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

// frozenNominalMemberEdges closes the reachability graph over calls embedded
// in nested AST-free callable images. Those calls execute under their owning
// program function, but their method-selection nodes can be absent from the
// checker's top-level selection map when placeholder syntax created the
// callable scope.
func frozenNominalMemberEdges(
	program *semanticabi.ProgramImage,
) (map[uint32][]uint32, error) {
	result := make(map[uint32][]uint32)
	for functionIndex, function := range program.Functions {
		if len(function.Code) == 0 ||
			function.Flags&semanticabi.ProgramFunctionFlowValidated == 0 {
			continue
		}
		image, err := semanticabi.Decode(function.Code)
		if err != nil {
			return nil, fmt.Errorf(
				"semanticabi program lowering: decode function %d reachability: %w",
				functionIndex,
				err,
			)
		}
		targets, err := frozenImageNominalMembers(program, uint32(functionIndex), image)
		if err != nil {
			return nil, fmt.Errorf(
				"semanticabi program lowering: function %d reachability: %w",
				functionIndex,
				err,
			)
		}
		result[uint32(functionIndex)] = targets
	}
	return result, nil
}

func frozenImageNominalMembers(
	program *semanticabi.ProgramImage,
	caller uint32,
	image *semanticabi.Image,
) ([]uint32, error) {
	seen := make(map[uint32]bool)
	var visit func(*semanticabi.Image) error
	visit = func(current *semanticabi.Image) error {
		for instructionIndex, instruction := range current.Instructions {
			if instruction.Opcode != semanticabi.OpInvoke ||
				len(instruction.Operands) < 4 ||
				int(instruction.Operands[1]) >= len(current.CallTargets) {
				continue
			}
			target := current.CallTargets[instruction.Operands[1]]
			if target.Kind != semanticabi.CallTargetMember ||
				target.OwnerType == semanticabi.NoIndex ||
				programBaseTypeName(current.Strings[current.Types[target.OwnerType].Name]) != "dynamic" {
				continue
			}
			if function, ok := frozenExactLateMemberFunction(
				program,
				current,
				caller,
				instruction.Operands[3],
				instructionIndex,
				current.Strings[target.Name],
				target.Arity,
			); ok {
				seen[function] = true
			}
		}
		for _, target := range current.CallTargets {
			if target.Kind != semanticabi.CallTargetMember ||
				target.OwnerType == semanticabi.NoIndex {
				continue
			}
			owner := programBaseTypeName(
				current.Strings[current.Types[target.OwnerType].Name],
			)
			if owner == "" || owner == "dynamic" {
				continue
			}
			name := current.Strings[target.Name]
			if function, ok := frozenProgramNominalMember(
				program,
				owner,
				name,
			); ok {
				seen[function] = true
			}
		}
		encodedChildren := make([][]byte, 0, len(current.Closures)+len(current.Callables))
		encodedChildren = append(encodedChildren, current.Closures...)
		for _, callable := range current.Callables {
			encodedChildren = append(encodedChildren, callable.Code)
		}
		for _, encoded := range encodedChildren {
			child, err := semanticabi.Decode(encoded)
			if err != nil {
				return err
			}
			if err := visit(child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(image); err != nil {
		return nil, err
	}
	result := make([]uint32, 0, len(seen))
	for function := range seen {
		result = append(result, function)
	}
	return result, nil
}

func frozenProgramNominalMember(
	program *semanticabi.ProgramImage,
	owner,
	name string,
) (uint32, bool) {
	found := semanticabi.NoIndex
	for _, definition := range program.Definitions {
		if definition.TargetType == semanticabi.NoIndex ||
			programBaseTypeName(program.Strings[program.Types[definition.TargetType].Name]) != owner {
			continue
		}
		for offset := definition.MemberStart; offset < definition.MemberStart+definition.MemberCount; offset++ {
			member := program.DefinitionMembers[offset]
			if member.Kind != semanticabi.ProgramDefinitionMemberMethod ||
				member.Function == semanticabi.NoIndex ||
				program.Strings[member.Name] != name {
				continue
			}
			if found != semanticabi.NoIndex && found != member.Function {
				return 0, false
			}
			found = member.Function
		}
	}
	return found, found != semanticabi.NoIndex
}
