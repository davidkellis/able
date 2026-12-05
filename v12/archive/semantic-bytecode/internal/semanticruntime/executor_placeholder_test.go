package semanticruntime_test

import (
	"bytes"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestSemanticExecutorGeneralPlaceholderFixturesPreserveParityAndCleanup(
	t *testing.T,
) {
	tests := []struct {
		name string
		want []string
	}{
		{
			name: "06_01_compiler_placeholder_lambda",
			want: []string{"add 15", "square 36", "mixed 879"},
		},
		{
			name: "07_08_bytecode_placeholder_lambda",
			want: []string{"swap 907", "adder 12"},
		},
	}
	for index, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadIndexFixture(t, current.name, uint64(1_701+index))
			assertFrozenPlaceholderCallables(t, program)
			for run := 0; run < 3; run++ {
				executeIndexFixture(t, program, current.want)
			}
		})
	}
}

func TestSemanticProgramFreezesAllFivePlaceholderPrograms(t *testing.T) {
	tests := []struct {
		name      string
		callables int
	}{
		{"02_lexical_comments_identifiers", 1},
		{"06_01_compiler_placeholder_lambda", 3},
		{"07_05_partial_application", 5},
		{"07_06_shorthand_member_placeholder_lambdas", 3},
		{"07_08_bytecode_placeholder_lambda", 2},
	}
	for index, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadIndexFixture(t, current.name, uint64(1_721+index))
			if got := frozenPlaceholderCallableCount(t, program); got != current.callables {
				t.Fatalf("placeholder callables = %d, want %d", got, current.callables)
			}
		})
	}
}

func TestPlaceholderRecoveryComposesWithImplicitMemberLowering(t *testing.T) {
	program := loadIndexFixture(t, "07_05_partial_application", 1_711)
	err := semanticabi.PreflightProgram(program, indexFeatureSupport())
	if err != nil {
		t.Fatalf("placeholder/implicit-member preflight: %v", err)
	}
	executeIndexFixture(
		t,
		program,
		[]string{"add 15", "square 36", "mixed 879", "method 7", "first", "second", "order 123"},
	)
}

func TestPlaceholderCallableImageIsDeterministicAndRejectsZeroArity(
	t *testing.T,
) {
	program := loadIndexFixture(
		t,
		"06_01_compiler_placeholder_lambda",
		1_712,
	)
	first, err := semanticabi.EncodeProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	second, err := semanticabi.EncodeProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("placeholder program encoding is not deterministic")
	}

	invalid := loadIndexFixture(
		t,
		"07_06_shorthand_member_placeholder_lambdas",
		1_713,
	)
	for functionIndex := range invalid.Functions {
		function := &invalid.Functions[functionIndex]
		image, decodeErr := semanticabi.Decode(function.Code)
		if decodeErr != nil {
			t.Fatal(decodeErr)
		}
		for callableIndex := range image.Callables {
			callable := &image.Callables[callableIndex]
			if callable.Flags != 0 {
				continue
			}
			inner, innerErr := semanticabi.Decode(callable.Code)
			if innerErr != nil {
				t.Fatal(innerErr)
			}
			if inner.Functions[0].ParameterCount != 0 {
				continue
			}
			callable.Flags |= semanticabi.CallableFlagPlaceholder
			if validationErr := semanticabi.Validate(image); validationErr == nil ||
				!strings.Contains(validationErr.Error(), "placeholder callable") {
				t.Fatalf("zero-arity placeholder validation error = %v", validationErr)
			}
			return
		}
	}
	t.Fatal("program contains no placeholder callable to corrupt")
}

func assertFrozenPlaceholderCallables(
	t *testing.T,
	program *semanticabi.ProgramImage,
) {
	t.Helper()
	if found := frozenPlaceholderCallableCount(t, program); found == 0 {
		t.Fatal("program contains no frozen placeholder callable")
	}
}

func frozenPlaceholderCallableCount(
	t *testing.T,
	program *semanticabi.ProgramImage,
) int {
	t.Helper()
	found := 0
	var visit func(*semanticabi.Image)
	visit = func(image *semanticabi.Image) {
		for _, callable := range image.Callables {
			inner, err := semanticabi.Decode(callable.Code)
			if err != nil {
				t.Fatal(err)
			}
			if callable.Flags&semanticabi.CallableFlagPlaceholder != 0 {
				found++
				if len(inner.Functions) != 1 ||
					inner.Functions[0].ParameterCount == 0 {
					t.Fatalf("placeholder callable has no frozen arity: %+v", callable)
				}
			}
			visit(inner)
		}
	}
	for _, function := range program.Functions {
		if len(function.Code) == 0 {
			continue
		}
		image, err := semanticabi.Decode(function.Code)
		if err != nil {
			t.Fatal(err)
		}
		visit(image)
	}
	return found
}
