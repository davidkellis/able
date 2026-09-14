package semanticruntime_test

import (
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestSemanticExecutorGeneralUnionInjectionFixturesPreserveParityAndCleanup(
	t *testing.T,
) {
	tests := []struct {
		name string
		want []string
	}{
		{
			name: "04_06_01_union_payload_patterns",
			want: []string{"sum 7", "neg -5", "some 9", "none 0"},
		},
		{
			name: "04_06_03_union_construction_result_option",
			want: []string{"some 4", "none", "ok 9", "err"},
		},
	}
	for index, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadIndexFixture(t, current.name, uint64(2_311+index))
			assertProgramHasUnionInjection(t, program, ".main")
			for run := 0; run < 3; run++ {
				executeIndexFixture(t, program, current.want)
			}
		})
	}
}

func TestPersistentMapGenericUnionInjectionFunctionIsFlowFrozen(t *testing.T) {
	program := loadIndexFixture(
		t,
		"06_12_12_stdlib_collections_persistent_map_set",
		2_321,
	)
	assertProgramHasUnionInjection(t, program, ".create_branching_node")
}

func assertProgramHasUnionInjection(
	t *testing.T,
	program *semanticabi.ProgramImage,
	qualifiedSuffix string,
) {
	t.Helper()
	for index, function := range program.Functions {
		qualified := program.Strings[function.QualifiedName]
		if qualified != strings.TrimPrefix(qualifiedSuffix, ".") &&
			!strings.HasSuffix(qualified, qualifiedSuffix) {
			continue
		}
		if function.Flags&semanticabi.ProgramFunctionFlowValidated == 0 {
			t.Fatalf("function %d %s is not flow validated", index, qualifiedSuffix)
		}
		image, err := semanticabi.Decode(function.Code)
		if err != nil {
			t.Fatal(err)
		}
		if len(image.UnionTypes) == 0 || len(image.UnionInjections) == 0 {
			t.Fatalf(
				"function %s has union_types=%d injections=%d",
				qualifiedSuffix,
				len(image.UnionTypes),
				len(image.UnionInjections),
			)
		}
		return
	}
	t.Fatalf("flow function with suffix %s not found", qualifiedSuffix)
}
