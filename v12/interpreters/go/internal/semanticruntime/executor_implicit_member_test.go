package semanticruntime_test

import (
	"bytes"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestSemanticExecutorGeneralImplicitMemberFixturesPreserveParityAndCleanup(
	t *testing.T,
) {
	tests := []struct {
		name string
		want []string
	}{
		{"06_01_compiler_method_call", []string{"inc 3"}},
		{"06_01_compiler_pipe", []string{"call 8", "lambda 6", "method 5", "low 5"}},
		{"07_04_trailing_lambda_method_syntax", []string{"map 10 10 10", "combine 12 12 12"}},
		{"07_05_partial_application", []string{"add 15", "square 36", "mixed 879", "method 7", "first", "second", "order 123"}},
		{"07_06_shorthand_member_placeholder_lambdas", []string{"value 3", "bump 4", "scale 8", "swap 907", "adder 12", "double 8"}},
		{"07_07_bytecode_implicit_iterator", []string{"sum 7", "iter 7"}},
	}
	for index, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadIndexFixture(t, current.name, uint64(1_801+index))
			assertFrozenImplicitMemberFunctions(t, program)
			for run := 0; run < 3; run++ {
				executeIndexFixture(t, program, current.want)
			}
		})
	}
}

func TestImplicitMemberProgramIsDeterministicAndRejectsMissingReceiver(
	t *testing.T,
) {
	program := loadIndexFixture(
		t,
		"07_06_shorthand_member_placeholder_lambdas",
		1_821,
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
		t.Fatal("implicit-member program encoding is not deterministic")
	}

	missing := loadIndexFixture(t, "06_01_compiler_pipe", 1_822)
	for _, function := range missing.Functions {
		if symbolAt(missing.Strings, function.QualifiedName) != "main" {
			continue
		}
		image, decodeErr := semanticabi.Decode(function.Code)
		if decodeErr != nil {
			t.Fatal(decodeErr)
		}
		for instructionIndex := range image.Instructions {
			instruction := &image.Instructions[instructionIndex]
			if instruction.Opcode != semanticabi.OpInvoke ||
				len(instruction.Operands) < 2 {
				continue
			}
			target := image.CallTargets[instruction.Operands[1]]
			if target.Kind != semanticabi.CallTargetMember ||
				image.Strings[target.Name] != "inc" {
				continue
			}
			instruction.Operands = instruction.Operands[:3]
			validationErr := semanticabi.Validate(image)
			if validationErr == nil || !strings.Contains(
				validationErr.Error(),
				"arity",
			) {
				t.Fatalf("missing receiver validation error = %v", validationErr)
			}
			return
		}
	}
	t.Fatal("fixture has no frozen implicit pipe method")
}

func assertFrozenImplicitMemberFunctions(
	t *testing.T,
	program *semanticabi.ProgramImage,
) {
	t.Helper()
	found := 0
	for _, function := range program.Functions {
		if function.Flags&semanticabi.ProgramFunctionReachable == 0 {
			continue
		}
		image, err := semanticabi.Decode(function.Code)
		if err != nil {
			t.Fatal(err)
		}
		for _, instruction := range image.Instructions {
			if instruction.Opcode == semanticabi.OpGetMemberValue ||
				implicitMemberInstruction(image, instruction) {
				found++
				if function.Flags&semanticabi.ProgramFunctionPreflightOnly != 0 {
					t.Fatalf("implicit-member function remains preflight-only: %+v", function)
				}
			}
		}
	}
	if found == 0 {
		t.Fatal("program freezes no reachable implicit-member operation")
	}
}

func implicitMemberInstruction(
	image *semanticabi.Image,
	instruction semanticabi.Instruction,
) bool {
	if instruction.Opcode != semanticabi.OpInvoke || len(instruction.Operands) < 2 {
		return false
	}
	target := image.CallTargets[instruction.Operands[1]]
	return target.Kind == semanticabi.CallTargetMember ||
		target.Kind == semanticabi.CallTargetBuiltin &&
			strings.HasPrefix(image.Strings[target.Name], "set_member|")
}

func symbolAt(symbols []string, index uint32) string {
	if int(index) >= len(symbols) {
		return ""
	}
	return symbols[index]
}
