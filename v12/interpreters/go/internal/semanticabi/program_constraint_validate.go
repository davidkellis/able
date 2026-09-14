package semanticabi

import (
	"fmt"
	"strings"
)

func validateProgramConstraints(program *ProgramImage) error {
	generics := make(map[[3]uint32]bool, len(program.GenericParameters))
	for index, record := range program.GenericParameters {
		if int(record.OwnerFunction) >= len(program.Functions) ||
			int(record.Scope) >= len(program.Sources) ||
			int(record.Name) >= len(program.Strings) ||
			int(record.Source) >= len(program.Sources) ||
			record.Flags&^ProgramGenericParameterKnownFlags != 0 {
			return fmt.Errorf("semanticabi: program generic parameter %d is invalid", index)
		}
		key := [3]uint32{record.OwnerFunction, record.Scope, record.Name}
		if generics[key] {
			return fmt.Errorf("semanticabi: program generic parameter %d is duplicated", index)
		}
		generics[key] = true
	}
	constraints := make(map[[5]uint32]bool, len(program.Constraints))
	for index, record := range program.Constraints {
		if int(record.OwnerFunction) >= len(program.Functions) ||
			int(record.Scope) >= len(program.Sources) ||
			int(record.GenericParameter) >= len(program.GenericParameters) ||
			int(record.SubjectType) >= len(program.Types) ||
			int(record.InterfacePackage) >= len(program.Strings) ||
			int(record.InterfaceType) >= len(program.Types) ||
			int(record.Source) >= len(program.Sources) ||
			record.Flags&^ProgramConstraintKnownFlags != 0 {
			return fmt.Errorf("semanticabi: program constraint %d is invalid", index)
		}
		generic := program.GenericParameters[record.GenericParameter]
		if generic.OwnerFunction != record.OwnerFunction || generic.Scope != record.Scope {
			return fmt.Errorf("semanticabi: program constraint %d has a foreign generic parameter", index)
		}
		resolved := record.Flags&ProgramConstraintResolved != 0
		if resolved != (record.InterfaceDefinition != NoIndex) {
			return fmt.Errorf("semanticabi: program constraint %d has inconsistent resolution", index)
		}
		if resolved {
			if int(record.InterfaceDefinition) >= len(program.Definitions) {
				return fmt.Errorf("semanticabi: program constraint %d interface is out of range", index)
			}
			definition := program.Definitions[record.InterfaceDefinition]
			if definition.Kind != ProgramDefinitionInterface ||
				definition.Package != record.InterfacePackage ||
				programBaseConstraintTypeName(program.Strings[definition.Name]) !=
					programBaseConstraintTypeName(program.Strings[program.Types[record.InterfaceType].Name]) {
				return fmt.Errorf("semanticabi: program constraint %d interface resolution is invalid", index)
			}
		}
		key := [5]uint32{
			record.OwnerFunction,
			record.Scope,
			record.GenericParameter,
			record.SubjectType,
			record.InterfaceType,
		}
		if constraints[key] {
			return fmt.Errorf("semanticabi: program constraint %d is duplicated", index)
		}
		constraints[key] = true
	}
	return nil
}

func programBaseConstraintTypeName(name string) string {
	if index := strings.IndexByte(name, '<'); index >= 0 {
		name = name[:index]
	}
	if index := strings.LastIndexByte(name, '.'); index >= 0 {
		name = name[index+1:]
	}
	return strings.TrimSpace(name)
}
