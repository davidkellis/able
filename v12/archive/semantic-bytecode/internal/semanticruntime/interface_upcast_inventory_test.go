package semanticruntime_test

import (
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestInterfaceUpcastWitnessesExposeGeneralFrozenConformanceInputs(
	t *testing.T,
) {
	tests := []struct {
		program       string
		interfaceName string
		sourceType    string
	}{
		{"10_01_interface_defaults_composites", "NamedTagged", "Note"},
		{"10_03_interface_type_dynamic_dispatch", "Speaker", "Robot"},
		{"10_04_interface_dispatch_defaults_generics", "Describer", "Thing"},
		{"10_06_interface_generic_param_dispatch", "Show", "Thing"},
		{"10_07_interface_default_chain", "Chain", "Widget"},
		{"10_08_interface_default_override", "Namer", "Widget"},
		{"10_12_interface_union_target_dispatch", "Tag", "Alpha"},
		{"10_15_interface_default_generic_method", "Tagger", "Labeler"},
		{"10_16_interface_value_storage", "Greeter", "Bot"},
		{"10_18_recursive_self_static_safety", "CloneView", "Box"},
	}
	aggregate := make(map[semanticabi.ProgramDefinitionMemberKind]int)
	for index, current := range tests {
		t.Run(current.program, func(t *testing.T) {
			program := loadIndexFixture(
				t,
				current.program,
				uint64(1_401+index),
			)
			interfaces := interfaceClosureNames(
				t,
				program,
				current.interfaceName,
				nil,
			)
			if len(interfaces) == 0 {
				t.Fatalf(
					"interface %s is absent",
					current.interfaceName,
				)
			}
			for _, name := range interfaces {
				if !hasFrozenImplementation(
					program,
					name,
					current.sourceType,
				) {
					t.Fatalf(
						"no frozen %s implementation accepts %s",
						name,
						current.sourceType,
					)
				}
			}
			for _, member := range program.DefinitionMembers {
				aggregate[member.Kind]++
			}
		})
	}
	for _, kind := range []semanticabi.ProgramDefinitionMemberKind{
		semanticabi.ProgramDefinitionMemberBaseInterface,
		semanticabi.ProgramDefinitionMemberInterfaceSignature,
		semanticabi.ProgramDefinitionMemberMethod,
		semanticabi.ProgramDefinitionMemberGenericParameter,
		semanticabi.ProgramDefinitionMemberImplementationInterface,
	} {
		if aggregate[kind] == 0 {
			t.Fatalf("ten-witness catalogue has no member kind %d", kind)
		}
	}
}

func interfaceClosureNames(
	t *testing.T,
	program *semanticabi.ProgramImage,
	name string,
	path map[string]bool,
) []string {
	t.Helper()
	if path == nil {
		path = make(map[string]bool)
	}
	if path[name] {
		t.Fatalf("cyclic interface catalogue at %s", name)
	}
	definition, ok := namedProgramDefinition(
		program,
		semanticabi.ProgramDefinitionInterface,
		name,
	)
	if !ok {
		t.Fatalf("interface definition %s is missing", name)
	}
	next := make(map[string]bool, len(path)+1)
	for current := range path {
		next[current] = true
	}
	next[name] = true
	var result []string
	hasSignature := false
	for index := definition.MemberStart; index < definition.MemberStart+definition.MemberCount; index++ {
		member := program.DefinitionMembers[index]
		if member.Kind ==
			semanticabi.ProgramDefinitionMemberInterfaceSignature {
			hasSignature = true
		}
		if member.Kind !=
			semanticabi.ProgramDefinitionMemberBaseInterface {
			continue
		}
		base := programTypeName(program, member.Type)
		result = append(
			result,
			interfaceClosureNames(t, program, base, next)...,
		)
	}
	if hasSignature {
		result = append([]string{name}, result...)
	}
	return result
}

func hasFrozenImplementation(
	program *semanticabi.ProgramImage,
	interfaceName string,
	sourceType string,
) bool {
	for _, definition := range program.Definitions {
		if definition.Kind !=
			semanticabi.ProgramDefinitionImplementation {
			continue
		}
		for index := definition.MemberStart; index < definition.MemberStart+definition.MemberCount; index++ {
			member := program.DefinitionMembers[index]
			if member.Kind !=
				semanticabi.ProgramDefinitionMemberImplementationInterface ||
				baseProgramType(program, member.Name) !=
					baseProgramName(interfaceName) {
				continue
			}
			target := programTypeName(program, member.Type)
			for _, memberType := range strings.Split(target, "|") {
				if baseProgramName(memberType) ==
					baseProgramName(sourceType) {
					return true
				}
			}
		}
	}
	return false
}

func namedProgramDefinition(
	program *semanticabi.ProgramImage,
	kind semanticabi.ProgramDefinitionKind,
	name string,
) (semanticabi.ProgramDefinition, bool) {
	for _, definition := range program.Definitions {
		if definition.Kind == kind &&
			baseProgramType(program, definition.Name) ==
				baseProgramName(name) {
			return definition, true
		}
	}
	return semanticabi.ProgramDefinition{}, false
}

func programTypeName(
	program *semanticabi.ProgramImage,
	typeID uint32,
) string {
	if typeID == semanticabi.NoIndex ||
		int(typeID) >= len(program.Types) {
		return ""
	}
	return baseProgramType(program, program.Types[typeID].Name)
}

func baseProgramType(
	program *semanticabi.ProgramImage,
	symbol uint32,
) string {
	if symbol == semanticabi.NoIndex ||
		int(symbol) >= len(program.Strings) {
		return ""
	}
	return baseProgramName(program.Strings[symbol])
}

func baseProgramName(value string) string {
	value = strings.TrimSpace(value)
	if index := strings.LastIndexByte(value, '.'); index >= 0 {
		value = value[index+1:]
	}
	if index := strings.IndexByte(value, '<'); index >= 0 {
		value = value[:index]
	}
	return strings.TrimSpace(value)
}
