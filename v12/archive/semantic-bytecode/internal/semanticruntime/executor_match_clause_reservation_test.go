package semanticruntime_test

import (
	"bytes"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestSemanticExecutorReservedMatchClauseProgramsStayCrossingFree(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name: "nested-first-clause",
			source: `package nested_first_clause

fn main() -> void {
  result := 0 match {
    case 0 => 1 match { case 1 => "nested-first", case _ => "bad-inner" },
    case _ => "bad-outer"
  }
  print(result)
}
`,
			want: []string{"nested-first"},
		},
		{
			name: "nested-guard-and-later-clause",
			source: `package nested_guard_clause

fn main() -> void {
  value := 1
  result := value match {
    case current if true match { case true => true, case _ => false } =>
      true match { case true => "guarded", case _ => "bad-inner" },
    case _ => "fallback"
  }
  print(result)
}
`,
			want: []string{"guarded"},
		},
		{
			name: "terminating-nested-clause",
			source: `package terminating_nested_clause

fn choose(value: i64) -> String {
  value match {
    case 0 => {
      value match { case 0 => "inner", case _ => "bad-inner" }
      return "terminated"
    },
    case _ => "later"
  }
}

fn main() -> void {
  print(choose(0))
  print(choose(2))
}
`,
			want: []string{"terminated", "later"},
		},
		{
			name: "outer-binding-survives-nested-match",
			source: `package nested_binding_lifetime

fn choose(value: i64) -> i64 {
  value match {
    case current: i64 => {
      true match { case true => 1, case _ => 0 }
      current
    }
  }
}

fn main() -> void {
  print(choose(37))
}
`,
			want: []string{"37"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := loadRangeSource(t, test.source)
			assertProgramHasReservedReachableMatch(t, program)
			first, err := semanticabi.EncodeProgram(program)
			if err != nil {
				t.Fatal(err)
			}
			for run := 0; run < 3; run++ {
				again, err := semanticabi.EncodeProgram(program)
				if err != nil || !bytes.Equal(first, again) {
					t.Fatalf("run %d deterministic program encoding: %v", run+1, err)
				}
				executeIndexFixture(t, program, test.want)
			}
		})
	}
}

func assertProgramHasReservedReachableMatch(
	t *testing.T,
	program *semanticabi.ProgramImage,
) {
	t.Helper()
	foundNested := false
	for index, function := range program.Functions {
		if function.Flags&semanticabi.ProgramFunctionReachable == 0 {
			continue
		}
		if function.Flags&semanticabi.ProgramFunctionFlowValidated == 0 ||
			function.Flags&semanticabi.ProgramFunctionPreflightOnly != 0 {
			t.Fatalf("reachable function %d is not validated flow: flags=%d", index, function.Flags)
		}
		image, err := semanticabi.Decode(function.Code)
		if err != nil {
			t.Fatal(err)
		}
		if len(image.MatchSites) >= 2 {
			foundNested = true
		}
		for siteID, site := range image.MatchSites {
			if int(site.ClauseStart+site.ClauseCount) > len(image.MatchClauses) {
				t.Fatalf("function %d site %d has invalid clause range %+v", index, siteID, site)
			}
		}
		for instructionID, instruction := range image.Instructions {
			if instruction.Opcode != semanticabi.OpPatternTest {
				continue
			}
			siteID, clauseOffset := instruction.Operands[2], instruction.Operands[3]
			site := image.MatchSites[siteID]
			clause := image.MatchClauses[site.ClauseStart+clauseOffset]
			if clause.Function != site.Function || clause.TestBlock != instruction.Block {
				t.Fatalf("function %d instruction %d resolves clause %+v", index, instructionID, clause)
			}
		}
	}
	if !foundNested {
		t.Fatal("program has no reachable function with nested match sites")
	}
}
