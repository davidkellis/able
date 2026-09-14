package semanticabi

import "fmt"

func validateUnionInjectionRecords(image *Image) error {
	seenTypes := make(map[uint32]bool, len(image.UnionTypes))
	membersByUnion := make(map[uint32]map[uint32]bool, len(image.UnionTypes))
	expectedStart := uint32(0)
	for index, record := range image.UnionTypes {
		if int(record.Type) >= len(image.Types) || seenTypes[record.Type] ||
			record.MemberCount == 0 || record.MemberStart != expectedStart {
			return fmt.Errorf(
				"semanticabi: union type record %d has invalid or duplicate type %d or noncanonical member range",
				index,
				record.Type,
			)
		}
		if err := validateRange(
			"union type member",
			index,
			record.MemberStart,
			record.MemberCount,
			len(image.UnionMembers),
		); err != nil {
			return err
		}
		seenTypes[record.Type] = true
		members := make(map[uint32]bool, record.MemberCount)
		for offset := uint32(0); offset < record.MemberCount; offset++ {
			member := image.UnionMembers[record.MemberStart+offset]
			if int(member) >= len(image.Types) || members[member] {
				return fmt.Errorf(
					"semanticabi: union type record %d has invalid or duplicate member %d",
					index,
					member,
				)
			}
			members[member] = true
		}
		membersByUnion[record.Type] = members
		expectedStart += record.MemberCount
	}
	if expectedStart != uint32(len(image.UnionMembers)) {
		return fmt.Errorf("semanticabi: union member table has unowned records")
	}
	seenInjections := make(map[[2]uint32]bool, len(image.UnionInjections))
	for index, record := range image.UnionInjections {
		key := [2]uint32{record.UnionType, record.SourceType}
		members := membersByUnion[record.UnionType]
		if int(record.UnionType) >= len(image.Types) ||
			int(record.SourceType) >= len(image.Types) ||
			int(record.MemberType) >= len(image.Types) ||
			record.UnionType == record.SourceType || members == nil ||
			!members[record.MemberType] || seenInjections[key] {
			return fmt.Errorf(
				"semanticabi: union injection record %d is invalid or duplicate",
				index,
			)
		}
		seenInjections[key] = true
	}
	return nil
}

func unionInjectionVariant(image *Image, target, source uint32) (uint32, bool) {
	for _, record := range image.UnionInjections {
		if record.UnionType == target && record.SourceType == source {
			return record.MemberType, true
		}
	}
	return 0, false
}

func validateUnionInjectionOwnership(image *Image) error {
	usedTypes := make(map[uint32]bool)
	usedInjections := make(map[[2]uint32]uint32)
	for _, function := range image.Functions {
		if function.Flags&FunctionFlagFlowValidated == 0 {
			continue
		}
		for index := function.InstructionStart; index < function.InstructionStart+function.InstructionCount; index++ {
			instruction := image.Instructions[index]
			if instruction.Opcode != OpMoveValue {
				continue
			}
			target := image.RegisterTypes[function.RegisterStart+instruction.Operands[0]]
			source := image.RegisterTypes[function.RegisterStart+instruction.Operands[1]]
			if target == source ||
				typeNameAt(image, target) == "dynamic" ||
				typeNameAt(image, source) == "dynamic" {
				continue
			}
			variant, ok := unionInjectionVariant(image, target, source)
			if !ok {
				continue
			}
			usedTypes[target] = true
			usedInjections[[2]uint32{target, source}] = variant
		}
	}
	for index, record := range image.UnionTypes {
		if !usedTypes[record.Type] {
			return fmt.Errorf(
				"semanticabi: union type record %d is not owned by a union injection move",
				index,
			)
		}
	}
	for index, record := range image.UnionInjections {
		variant, ok := usedInjections[[2]uint32{
			record.UnionType,
			record.SourceType,
		}]
		if !ok || variant != record.MemberType {
			return fmt.Errorf(
				"semanticabi: union injection record %d is not owned by its move",
				index,
			)
		}
	}
	return nil
}
