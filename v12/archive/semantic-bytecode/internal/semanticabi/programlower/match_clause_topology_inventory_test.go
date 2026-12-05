package programlower

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

const matchClauseTopologyDetail = "semanticabi: function 0 instruction 33 pattern-test clause topology mismatch"

type matchClauseTopologyInventoryRow struct {
	Program   string `json:"program"`
	Family    string `json:"family"`
	Package   string `json:"package"`
	Function  string `json:"function"`
	Source    string `json:"source"`
	Reachable bool   `json:"reachable"`
}

type matchClauseTopologySourceShape struct {
	Line                    int
	OuterClauses            int
	FirstInterleavingClause int
	NestedSites             int
	NestedClauses           int
}

func TestMatchClauseTopologyLiveReservationClearsInventoryAndPreservesSourceCause(t *testing.T) {
	rows := matchClauseTopologyInventory()
	programs := make(map[string]bool)
	families := make(map[string]bool)
	reachable := 0
	for _, row := range rows {
		programs[row.Program] = true
		families[row.Family] = true
		if row.Reachable {
			reachable++
		}
	}
	if len(rows) != 25 || len(programs) != 24 || len(families) != 24 || reachable != 3 {
		t.Fatalf("rows=%d programs=%d families=%d reachable=%d",
			len(rows), len(programs), len(families), reachable)
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	for run := 0; run < 3; run++ {
		again, err := json.Marshal(matchClauseTopologyInventory())
		if err != nil || !bytes.Equal(encoded, again) {
			t.Fatalf("run %d deterministic inventory encoding: %v", run+1, err)
		}
	}

	root := overloadIdentityProjectRoot(t)
	want := map[string][]matchClauseTopologyInventoryRow{
		"14_02_regex_core_match_streaming": {
			matchClauseTopologyRow("14_02_regex_core_match_streaming", "able.text.regex", "append_regex_replacement_tokens", false),
			matchClauseTopologyRow("14_02_regex_core_match_streaming", "exec_14_02_regex_core_match_streaming.exec_14_02_regex_core_match_streaming", "main", true),
		},
		"14_14_regex_literal_replace": {
			matchClauseTopologyRow("14_14_regex_literal_replace", "able.text.regex", "append_regex_replacement_tokens", true),
		},
		"14_15_regex_function_replace": {
			matchClauseTopologyRow("14_15_regex_function_replace", "able.text.regex", "append_regex_replacement_tokens", true),
		},
	}
	programNames := make([]string, 0, len(want))
	for program := range want {
		programNames = append(programNames, program)
	}
	sort.Strings(programNames)
	checkedShapes := make(map[string]bool)
	for index, program := range programNames {
		loaded := loadOverloadIdentitySource(t, root, filepath.Join(
			root, "v12", "fixtures", "exec", program, "main.able",
		))
		checked, err := CheckProgram(loaded)
		if err != nil {
			t.Fatalf("%s check: %v", program, err)
		}
		if diagnostics := checked.Result().Diagnostics; len(diagnostics) != 0 {
			t.Fatalf("%s diagnostics = %+v", program, diagnostics)
		}
		image, coverage, err := checked.Lower(root, uint64(10_400+index), Options{
			HostFunctions: map[string]string{"able.math.hypot": "f64"},
		})
		if err != nil {
			t.Fatalf("%s lower: %v; coverage=%+v", program, err, coverage)
		}
		for _, expected := range want[program] {
			matches := 0
			for _, rejection := range coverage.FlowRejections {
				if rejection.Package == expected.Package &&
					rejection.Function == expected.Function &&
					rejection.Category == FlowRejectionFlowLowering &&
					rejection.Detail == matchClauseTopologyDetail {
					matches++
				}
			}
			if matches != 0 {
				t.Fatalf("%s %s.%s retained topology rejections=%d; all=%+v",
					program, expected.Package, expected.Function, matches, coverage.FlowRejections)
			}
			function := primitiveMoveProgramFunction(image, expected.Package, expected.Function)
			if function == nil || function.Flags&semanticabi.ProgramFunctionFlowValidated == 0 ||
				function.Flags&semanticabi.ProgramFunctionPreflightOnly != 0 {
				t.Fatalf("%s %s.%s did not move to validated flow",
					program, expected.Package, expected.Function)
			}
			gotReachable := function.Flags&semanticabi.ProgramFunctionReachable != 0
			if gotReachable != expected.Reachable {
				t.Fatalf("%s %s.%s reachable=%t, want %t",
					program, expected.Package, expected.Function, gotReachable, expected.Reachable)
			}
			shapeKey := expected.Package + "\x00" + expected.Function
			if checkedShapes[shapeKey] {
				continue
			}
			definition := loopExitLoadedFunction(loaded, expected.Package, expected.Function)
			shapes := matchClauseTopologySourceShapes(definition)
			if len(shapes) != 1 {
				t.Fatalf("%s.%s interleaving shapes=%+v", expected.Package, expected.Function, shapes)
			}
			shape := shapes[0]
			wantClauses, wantFirst := 4, 2
			if expected.Function == "main" {
				wantClauses, wantFirst = 2, 0
			}
			if shape.OuterClauses != wantClauses ||
				shape.FirstInterleavingClause != wantFirst ||
				shape.NestedSites != 2 || shape.NestedClauses != 4 {
				t.Fatalf("%s.%s shape=%+v, want outer=%d first=%d nested=2/4",
					expected.Package, expected.Function, shape, wantClauses, wantFirst)
			}
			checkedShapes[shapeKey] = true
		}
	}
	if len(checkedShapes) != 2 {
		t.Fatalf("unique source shapes checked=%d, want 2", len(checkedShapes))
	}
	t.Logf("rows=%d reachable=%d programs=%d families=%d functions=%d encoded_bytes=%d",
		len(rows), reachable, len(programs), len(families), len(checkedShapes), len(encoded))
}

func matchClauseTopologyInventory() []matchClauseTopologyInventoryRow {
	helperPrograms := []string{
		"06_12_26_stdlib_test_harness_reporters",
		"14_02_regex_core_match_streaming",
		"14_03_regex_option_rejection",
		"14_04_regex_nfa_unicode_quantifiers",
		"14_05_regex_nfa_wildcards_classes",
		"14_06_regex_nfa_groups_alternation",
		"14_07_regex_nfa_absolute_anchors",
		"14_08_regex_dot_matches_newline",
		"14_09_regex_anchored_option",
		"14_10_regex_multiline_option",
		"14_11_regex_case_insensitive",
		"14_12_regex_capture_groups",
		"14_14_regex_literal_replace",
		"14_15_regex_function_replace",
		"14_16_regex_split",
		"14_17_regex_set",
		"14_18_regex_scanner_incremental",
		"14_19_regex_scanner_boundaries",
		"14_20_regex_scanner_unicode_zero",
		"14_21_regex_scanner_multiline",
		"14_22_regex_set_iter",
		"14_23_regex_set_iter_boundaries",
		"14_24_regex_scanner_compaction",
		"14_25_regex_builder_program",
	}
	rows := make([]matchClauseTopologyInventoryRow, 0, len(helperPrograms)+1)
	for _, program := range helperPrograms {
		rows = append(rows, matchClauseTopologyRow(
			program,
			"able.text.regex",
			"append_regex_replacement_tokens",
			program == "14_14_regex_literal_replace" || program == "14_15_regex_function_replace",
		))
	}
	rows = append(rows, matchClauseTopologyRow(
		"14_02_regex_core_match_streaming",
		"exec_14_02_regex_core_match_streaming.exec_14_02_regex_core_match_streaming",
		"main",
		true,
	))
	sort.Slice(rows, func(i, j int) bool {
		left := rows[i].Program + "\x00" + rows[i].Package + "\x00" + rows[i].Function
		right := rows[j].Program + "\x00" + rows[j].Package + "\x00" + rows[j].Function
		return left < right
	})
	return rows
}

func matchClauseTopologyRow(
	program, packageName, function string,
	reachable bool,
) matchClauseTopologyInventoryRow {
	source := "../able-stdlib/src/text/regex.able"
	if function == "main" {
		source = "v12/fixtures/exec/14_02_regex_core_match_streaming/main.able"
	}
	return matchClauseTopologyInventoryRow{
		Program: program, Family: matchClauseTopologyFamily(program),
		Package: packageName, Function: function, Source: source,
		Reachable: reachable,
	}
}

func matchClauseTopologyFamily(program string) string {
	parts := strings.Split(program, "_")
	if len(parts) < 2 {
		return program
	}
	return parts[0] + "_" + parts[1]
}

func matchClauseTopologySourceShapes(
	function *ast.FunctionDefinition,
) []matchClauseTopologySourceShape {
	if function == nil || function.Body == nil {
		return nil
	}
	result := make([]matchClauseTopologySourceShape, 0)
	ast.Walk(function.Body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression:
			return false
		}
		expression, ok := node.(*ast.MatchExpression)
		if !ok || len(expression.Clauses) < 2 {
			return true
		}
		shape := matchClauseTopologySourceShape{
			Line:                    expression.Span().Start.Line,
			OuterClauses:            len(expression.Clauses),
			FirstInterleavingClause: -1,
		}
		for offset, clause := range expression.Clauses {
			if clause == nil {
				continue
			}
			sites, clauses := matchClauseTopologyNestedMatches(clause.Guard, clause.Body)
			shape.NestedSites += sites
			shape.NestedClauses += clauses
			if sites != 0 && offset+1 < len(expression.Clauses) &&
				shape.FirstInterleavingClause < 0 {
				shape.FirstInterleavingClause = offset
			}
		}
		if shape.FirstInterleavingClause >= 0 {
			result = append(result, shape)
		}
		return true
	})
	sort.Slice(result, func(i, j int) bool { return result[i].Line < result[j].Line })
	return result
}

func matchClauseTopologyNestedMatches(nodes ...ast.Node) (int, int) {
	sites, clauses := 0, 0
	for _, root := range nodes {
		if root == nil {
			continue
		}
		ast.Walk(root, func(node ast.Node) bool {
			switch node.(type) {
			case *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression:
				return false
			}
			if expression, ok := node.(*ast.MatchExpression); ok {
				sites++
				clauses += len(expression.Clauses)
			}
			return true
		})
	}
	return sites, clauses
}
