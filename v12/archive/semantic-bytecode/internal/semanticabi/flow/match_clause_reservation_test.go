package flow

import (
	"bytes"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/parser"
)

func TestMatchClauseReservationKeepsNestedAndFlatSitesValidated(t *testing.T) {
	moduleParser, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer moduleParser.Close()
	module, err := moduleParser.ParseModule([]byte(`package match_clause_reservation

fn nested_first(value: i64) -> dynamic {
  value match {
    case 0 => value match { case 0 => "first", case _ => "other" },
    case _ => "later"
  }
}

fn nested_later(value: i64) -> dynamic {
  value match {
    case 0 => "zero",
    case 1 => value match { case 1 => "one", case _ => "inner" },
    case _ => "outer"
  }
}

fn guarded(value: i64) -> dynamic {
  value match {
    case current if current match { case 1 => true, case _ => false } => "guard",
    case _ => "fallback"
  }
}

fn terminating(value: i64) -> dynamic {
  value match {
    case 0 => { value match { case 0 => "inner", case _ => "other" }; return value },
    case _ => value
  }
}

fn separate_callable(value: i64) -> dynamic {
  value match {
    case 0 => { => value match { case 0 => "lambda", case _ => "other" } },
    case _ => "later"
  }
}

fn flat(value: i64) -> dynamic {
  value match { case 0 => "zero", case _ => "other" }
}

fn assignment(value: i64) -> dynamic {
  [first, second] := [value, value]
  first
}
`))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name               string
		minimumSites       int
		wantAssignmentSite bool
	}{
		{name: "nested_first", minimumSites: 2},
		{name: "nested_later", minimumSites: 2},
		{name: "guarded", minimumSites: 2},
		{name: "terminating", minimumSites: 2},
		{name: "separate_callable", minimumSites: 1},
		{name: "flat", minimumSites: 1},
		{name: "assignment", minimumSites: 1, wantAssignmentSite: true},
	}
	for index, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			image, coverage, err := LowerFunctionWithOptions(
				module, test.name, "match_clause_reservation.able",
				uint64(10_500+index), Options{},
			)
			if err != nil || !coverage.Complete() {
				t.Fatalf("lower: %v; coverage=%+v", err, coverage)
			}
			if len(image.MatchSites) < test.minimumSites {
				t.Fatalf("match sites=%d, want at least %d", len(image.MatchSites), test.minimumSites)
			}
			assertReservedMatchClauseTopology(t, image)
			assignmentSites := 0
			for _, site := range image.MatchSites {
				if site.Flags&semanticabi.MatchSiteFlagAssignment != 0 {
					assignmentSites++
				}
			}
			if test.wantAssignmentSite && assignmentSites != 1 {
				t.Fatalf("assignment sites=%d, want 1", assignmentSites)
			}
			encoded, err := semanticabi.Encode(image)
			if err != nil {
				t.Fatal(err)
			}
			for run := 0; run < 3; run++ {
				again, _, err := LowerFunctionWithOptions(
					module, test.name, "match_clause_reservation.able",
					uint64(10_500+index), Options{},
				)
				againBytes, encodeErr := semanticabi.Encode(again)
				if err != nil || encodeErr != nil || !bytes.Equal(encoded, againBytes) {
					t.Fatalf("run %d deterministic image: lower=%v encode=%v", run+1, err, encodeErr)
				}
			}
		})
	}
}

func assertReservedMatchClauseTopology(t *testing.T, image *semanticabi.Image) {
	t.Helper()
	for siteID, site := range image.MatchSites {
		if int(site.ClauseStart+site.ClauseCount) > len(image.MatchClauses) {
			t.Fatalf("site %d clause range is out of bounds: %+v", siteID, site)
		}
	}
	for index, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpPatternTest {
			continue
		}
		if len(instruction.Operands) != 4 {
			t.Fatalf("instruction %d pattern-test operands=%v", index, instruction.Operands)
		}
		siteID, clauseOffset := instruction.Operands[2], instruction.Operands[3]
		if int(siteID) >= len(image.MatchSites) {
			t.Fatalf("instruction %d site=%d", index, siteID)
		}
		site := image.MatchSites[siteID]
		if clauseOffset >= site.ClauseCount {
			t.Fatalf("instruction %d clause offset=%d, site=%+v", index, clauseOffset, site)
		}
		clause := image.MatchClauses[site.ClauseStart+clauseOffset]
		if clause.Function != site.Function || clause.TestBlock != instruction.Block {
			t.Fatalf("instruction %d resolves clause %+v", index, clause)
		}
	}
}
