package semanticabi

import (
	"strings"
	"testing"
)

func TestProgramConstraintMetadataValidatesExactOwnershipAndResolution(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*ProgramImage)
		want   string
	}{
		{
			name: "unknown generic flags",
			mutate: func(program *ProgramImage) {
				program.GenericParameters[0].Flags = 1 << 20
			},
			want: "generic parameter 0 is invalid",
		},
		{
			name: "inconsistent resolution",
			mutate: func(program *ProgramImage) {
				program.Constraints[0].Flags &^= ProgramConstraintResolved
			},
			want: "inconsistent resolution",
		},
		{
			name: "foreign package",
			mutate: func(program *ProgramImage) {
				program.Constraints[0].InterfacePackage = 2
			},
			want: "interface resolution is invalid",
		},
		{
			name: "duplicate obligation",
			mutate: func(program *ProgramImage) {
				program.Constraints = append(program.Constraints, program.Constraints[0])
			},
			want: "constraint 1 is duplicated",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := testConstraintProgram(t)
			test.mutate(program)
			first := ValidateProgram(program)
			second := ValidateProgram(program)
			if first == nil || second == nil || first.Error() != second.Error() ||
				!strings.Contains(first.Error(), test.want) {
				t.Fatalf("errors = %v and %v, want %q", first, second, test.want)
			}
		})
	}
}

func TestProgramConstraintCallRequiresExactPolymorphicWitness(t *testing.T) {
	program := testConstraintProgram(t)
	program.Calls = []ProgramCall{{
		Caller: 0, CallerInitializer: NoIndex, Source: 0,
		Kind: CallTargetMember, PackageName: NoIndex, OwnerType: NoIndex,
		Name: 6, Arity: 1, TargetFunction: NoIndex, Capability: NoIndex,
		InterfaceDefinition: 0, InterfaceSourceType: NoIndex,
		InterfaceUpcast: NoIndex, Constraint: 0,
		Flags: ProgramCallInterfaceDispatch | ProgramCallInterfacePolymorphic,
	}}
	if err := ValidateProgram(program); err != nil {
		t.Fatal(err)
	}
	program.Calls[0].Constraint = NoIndex
	if err := ValidateProgram(program); err == nil ||
		!strings.Contains(err.Error(), "lacks a constraint witness") {
		t.Fatalf("missing constraint witness error = %v", err)
	}
	program.Calls[0].Constraint = 0
	program.Calls[0].Flags &^= ProgramCallInterfacePolymorphic
	if err := ValidateProgram(program); err == nil ||
		!strings.Contains(err.Error(), "constraint disposition is invalid") {
		t.Fatalf("nonpolymorphic constraint witness error = %v", err)
	}
}

func testConstraintProgram(t *testing.T) *ProgramImage {
	t.Helper()
	program := testProgramImage(t)
	program.Strings = append(program.Strings, "Show", "T", "show")
	program.Types = append(program.Types, TypeRecord{Name: 4}, TypeRecord{Name: 5})
	program.Definitions = []ProgramDefinition{{
		Kind:    ProgramDefinitionInterface,
		Package: 1, Name: 4, Source: 0, TargetType: NoIndex,
	}}
	program.GenericParameters = []ProgramGenericParameter{{
		OwnerFunction: 0, Scope: 0, Name: 5, Source: 0,
	}}
	program.Constraints = []ProgramConstraint{{
		OwnerFunction: 0, Scope: 0, GenericParameter: 0,
		SubjectType:      2,
		InterfacePackage: 1, InterfaceType: 1,
		InterfaceDefinition: 0, Source: 0,
		Flags: ProgramConstraintResolved,
	}}
	return program
}
