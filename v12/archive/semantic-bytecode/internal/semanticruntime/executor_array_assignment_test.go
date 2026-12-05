package semanticruntime_test

import (
	"bytes"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestSemanticExecutorArrayPatternAssignmentsStayCompiledAndCrossingFree(
	t *testing.T,
) {
	tests := []struct {
		name  string
		want  []string
		sites int
	}{
		{
			name: "05_02_array_nested_patterns",
			want: []string{
				"first 10", "second 20", "tail 30:40",
				"p1 1,2", "p2 3,4", "rest 5,6",
			},
			sites: 2,
		},
		{
			name: "05_03_assignment_evaluation_order",
			want: []string{
				"counter 1", "pair 1+11", "counter2 2",
				"pair2 2+12", "assign_value 7", "a 7",
			},
			sites: 2,
		},
		{
			name: "06_01_compiler_assignment_pattern_errors",
			want: []string{"error"}, sites: 1,
		},
		{
			name: "06_01_compiler_assignment_pattern_rest_mismatch",
			want: []string{"error"}, sites: 1,
		},
	}
	for index, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadIndexFixture(t, current.name, uint64(2_201+index))
			assertArrayAssignmentProgramImage(t, program, current.sites)
			first, err := semanticabi.EncodeProgram(program)
			if err != nil {
				t.Fatal(err)
			}
			second, err := semanticabi.EncodeProgram(program)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(first, second) {
				t.Fatal("array assignment program encoding is not deterministic")
			}
			for run := 0; run < 3; run++ {
				executeIndexFixture(t, program, current.want)
			}
		})
	}
}

func TestSemanticExecutorArrayAssignmentWildcardTargetStaysCompiled(
	t *testing.T,
) {
	program := loadRangeSource(t, `package assignment_wildcard

fn main() -> void {
  [_, middle, _] := [1, 2, 3]
  print(middle)
}
`)
	assertArrayAssignmentProgramImage(t, program, 1)
	for run := 0; run < 3; run++ {
		executeIndexFixture(t, program, []string{"2"})
	}
}

func TestSemanticExecutorArrayAssignmentFailureCommitsNoExistingBinding(
	t *testing.T,
) {
	program := loadRangeSource(t, `package assignment_transaction

fn main() -> void {
  first := 9
  second := 8
  failed := ([first, second, third] = [1, 2])
  print(first)
  print(second)
  if failed { print("ok") } else { print("error") }
}
`)
	assertArrayAssignmentProgramImage(t, program, 1)
	for run := 0; run < 3; run++ {
		executeIndexFixture(t, program, []string{"9", "8", "error"})
	}
}

func TestArrayAssignmentImageRejectsMalformedTargetOwnership(t *testing.T) {
	program := loadRangeSource(t, `package assignment_validation

fn main() -> void {
  [first, second] := [1, 2]
  print(first + second)
}
`)
	base := reachableArrayAssignmentImage(t, program)
	tests := []struct {
		name   string
		mutate func(*semanticabi.Image)
		want   string
	}{
		{
			name: "unknown-site-flag",
			mutate: func(image *semanticabi.Image) {
				image.MatchSites[0].Flags |= 1 << 31
			},
			want: "unknown flags",
		},
		{
			name: "ordinary-site-owns-targets",
			mutate: func(image *semanticabi.Image) {
				image.MatchSites[0].Flags = 0
			},
			want: "pattern-mismatch site is not an assignment",
		},
		{
			name: "missing-target",
			mutate: func(image *semanticabi.Image) {
				image.MatchSites[0].AssignmentTargetCount--
			},
			want: "target count differs from bindings",
		},
		{
			name: "foreign-register",
			mutate: func(image *semanticabi.Image) {
				image.PatternAssignmentTargets[0].Register =
					image.Functions[0].RegisterCount
			},
			want: "invalid binding, register, or type",
		},
		{
			name: "new-captured-conflict",
			mutate: func(image *semanticabi.Image) {
				image.PatternAssignmentTargets[0].Flags |=
					semanticabi.PatternAssignmentTargetCaptured
			},
			want: "invalid flags",
		},
	}
	for _, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			encoded, err := semanticabi.Encode(base)
			if err != nil {
				t.Fatal(err)
			}
			image, err := semanticabi.Decode(encoded)
			if err != nil {
				t.Fatal(err)
			}
			current.mutate(image)
			first := semanticabi.Validate(image)
			second := semanticabi.Validate(image)
			if first == nil || second == nil || first.Error() != second.Error() ||
				!strings.Contains(first.Error(), current.want) {
				t.Fatalf("validation errors = %v and %v, want %q", first, second, current.want)
			}
		})
	}
}

func reachableArrayAssignmentImage(
	t *testing.T,
	program *semanticabi.ProgramImage,
) *semanticabi.Image {
	t.Helper()
	for _, function := range program.Functions {
		if function.Flags&semanticabi.ProgramFunctionReachable == 0 ||
			len(function.Code) == 0 {
			continue
		}
		image, err := semanticabi.Decode(function.Code)
		if err != nil {
			t.Fatal(err)
		}
		for _, site := range image.MatchSites {
			if site.Flags&semanticabi.MatchSiteFlagAssignment != 0 {
				return image
			}
		}
	}
	t.Fatal("program has no reachable array assignment image")
	return nil
}

func assertArrayAssignmentProgramImage(
	t *testing.T,
	program *semanticabi.ProgramImage,
	wantSites int,
) {
	t.Helper()
	sites, mismatchOps := 0, 0
	for _, function := range program.Functions {
		if function.Flags&semanticabi.ProgramFunctionReachable == 0 ||
			len(function.Code) == 0 {
			continue
		}
		image, err := semanticabi.Decode(function.Code)
		if err != nil {
			t.Fatal(err)
		}
		for _, site := range image.MatchSites {
			if site.Flags&semanticabi.MatchSiteFlagAssignment != 0 {
				sites++
			}
		}
		for _, instruction := range image.Instructions {
			if instruction.Opcode == semanticabi.OpPatternMismatch {
				mismatchOps++
			}
		}
	}
	if sites != wantSites || mismatchOps != wantSites {
		t.Fatalf(
			"array assignment image sites=%d mismatch-ops=%d, want %d",
			sites,
			mismatchOps,
			wantSites,
		)
	}
}
