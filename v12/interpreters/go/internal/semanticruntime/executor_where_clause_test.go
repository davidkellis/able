package semanticruntime_test

import (
	"bytes"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticruntime"
)

func TestSemanticExecutorWhereClauseConstraintsStayFrozenAndCrossingFree(
	t *testing.T,
) {
	tests := []struct {
		name        string
		want        []string
		wantBuiltin bool
	}{
		{
			name: "04_01_type_inference_constraints",
			want: []string{
				"Item:a & Item:b", "Count:3 & Count:4", "id 42",
			},
		},
		{
			name: "07_02_01_verbose_anonymous_fn",
			want: []string{
				"adder 5", "mul 12", "show 12", "where 7",
			},
			wantBuiltin: true,
		},
	}
	for index, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadIndexFixture(t, current.name, uint64(2_101+index))
			assertFrozenWhereConstraints(t, program, current.wantBuiltin)
			first, err := semanticabi.EncodeProgram(program)
			if err != nil {
				t.Fatal(err)
			}
			second, err := semanticabi.EncodeProgram(program)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(first, second) {
				t.Fatal("where-constraint program encoding is not deterministic")
			}
			for run := 0; run < 3; run++ {
				executeIndexFixture(t, program, current.want)
			}
		})
	}
}

func TestAllWhereClauseGoverningProgramsFreezeNumericMetadata(t *testing.T) {
	names := []string{
		"04_01_type_inference_constraints",
		"06_12_12_stdlib_collections_persistent_map_set",
		"06_12_15_stdlib_collections_hash_map_set",
		"07_02_01_verbose_anonymous_fn",
		"14_02_hash_eq_primitives",
	}
	for index, name := range names {
		t.Run(name, func(t *testing.T) {
			program := loadIndexFixture(t, name, uint64(2_111+index))
			if len(program.GenericParameters) == 0 || len(program.Constraints) == 0 {
				t.Fatalf("generic metadata is empty: parameters=%d constraints=%d",
					len(program.GenericParameters), len(program.Constraints))
			}
			for constraintIndex, constraint := range program.Constraints {
				if constraint.Flags&semanticabi.ProgramConstraintResolved == 0 ||
					constraint.InterfaceDefinition == semanticabi.NoIndex {
					t.Fatalf("constraint %d is not frozen: %+v", constraintIndex, constraint)
				}
				definition := program.Definitions[constraint.InterfaceDefinition]
				if definition.Package != constraint.InterfacePackage {
					t.Fatalf("constraint %d retains noncanonical package provenance", constraintIndex)
				}
			}
		})
	}
}

func TestUnresolvedReachableWhereConstraintRejectsBeforeEvaluation(t *testing.T) {
	program := loadRangeSource(t, `package unresolved_constraint

interface Show for T {
  fn show(self: Self) -> String;
}

struct Item {}

impl Show for Item {
  fn show(self: Self) -> String { "item" }
}

fn constrained<T>(value: T) -> void where T: Show {}

fn main() -> void {
  constrained(Item {})
}
`)
	for index := range program.Constraints {
		constraint := &program.Constraints[index]
		if program.Functions[constraint.OwnerFunction].Flags&
			semanticabi.ProgramFunctionReachable == 0 {
			continue
		}
		constraint.InterfaceDefinition = semanticabi.NoIndex
		constraint.Flags &^= semanticabi.ProgramConstraintResolved
		instance, err := semanticruntime.NewInstanceForProgram(
			program,
			indexFeatureSupport(),
		)
		if err == nil || !strings.Contains(err.Error(), "unresolved-constraint:T:Show") {
			t.Fatalf("unresolved constraint preflight error = %v", err)
		}
		if instance != nil {
			t.Fatal("unresolved constraint created an instance")
		}
		return
	}
	t.Fatal("program has no reachable constraint to invalidate")
}

func TestNativeCloneConstraintReturnsTheUnboxedPrimitiveCarrier(t *testing.T) {
	program := loadRangeSource(t, `package native_clone_constraint

import able.core.interfaces.{Clone}

fn copy<T>(value: T) -> T where T: Clone {
  value.clone()
}

fn main() -> void {
  print(copy(7) + 1)
}
`)
	assertFrozenWhereConstraints(t, program, true)
	for run := 0; run < 3; run++ {
		executeIndexFixture(t, program, []string{"8"})
	}
}

func TestProgramInstanceOwnsConstraintAndDictionaryMetadata(t *testing.T) {
	program := loadIndexFixture(t, "04_01_type_inference_constraints", 2_121)
	if len(program.Constraints) == 0 || len(program.Upcasts) == 0 {
		t.Fatal("program has no constraint dictionary metadata")
	}
	wantSubject := program.Constraints[0].SubjectType
	wantUpcast := program.Upcasts[0]
	instance, err := semanticruntime.NewInstanceForProgram(
		program,
		indexFeatureSupport(),
	)
	if err != nil {
		t.Fatal(err)
	}
	program.Constraints[0].SubjectType = semanticabi.NoIndex
	program.Upcasts[0].Flags ^= semanticabi.ProgramUpcastBuiltin
	frozen, err := instance.ProgramImage()
	if err != nil {
		t.Fatal(err)
	}
	if frozen.Constraints[0].SubjectType != wantSubject ||
		frozen.Upcasts[0] != wantUpcast {
		t.Fatal("instance metadata aliases the caller's program image")
	}
	frozen.Constraints[0].SubjectType = semanticabi.NoIndex
	frozen.Upcasts[0].Flags ^= semanticabi.ProgramUpcastBuiltin
	again, err := instance.ProgramImage()
	if err != nil {
		t.Fatal(err)
	}
	if again.Constraints[0].SubjectType != wantSubject ||
		again.Upcasts[0] != wantUpcast {
		t.Fatal("instance metadata aliases a returned program image")
	}
}

func assertFrozenWhereConstraints(
	t *testing.T,
	program *semanticabi.ProgramImage,
	wantBuiltin bool,
) {
	t.Helper()
	constrainedCalls := 0
	builtinDictionaries := 0
	for index, call := range program.Calls {
		if call.Constraint == semanticabi.NoIndex {
			continue
		}
		if call.Caller != semanticabi.NoIndex &&
			program.Functions[call.Caller].Flags&
				semanticabi.ProgramFunctionReachable == 0 {
			continue
		}
		constrainedCalls++
		if call.Flags&(semanticabi.ProgramCallInterfaceDispatch|
			semanticabi.ProgramCallInterfacePolymorphic) !=
			semanticabi.ProgramCallInterfaceDispatch|
				semanticabi.ProgramCallInterfacePolymorphic ||
			call.Flags&semanticabi.ProgramCallDynamic != 0 ||
			call.InterfaceUpcastCount == 0 {
			t.Fatalf("constrained call %d is not frozen: %+v", index, call)
		}
		for upcast := call.InterfaceUpcast; upcast < call.InterfaceUpcast+call.InterfaceUpcastCount; upcast++ {
			if program.Upcasts[upcast].Flags&semanticabi.ProgramUpcastBuiltin != 0 {
				builtinDictionaries++
			}
		}
	}
	if constrainedCalls == 0 {
		t.Fatal("program has no constrained calls")
	}
	if wantBuiltin && builtinDictionaries == 0 {
		t.Fatal("program has no frozen native primitive interface dictionary")
	}
}
