package semanticruntime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type implicitMemberCorpusRecord struct {
	QualifiedCandidate struct {
		Owner                string   `json:"owner"`
		Programs             []string `json:"programs"`
		Families             []string `json:"families"`
		ReachableOccurrences int      `json:"reachable_occurrences"`
		Qualified            bool     `json:"qualified"`
	} `json:"qualified_candidate"`
	FunctionRejections []struct {
		Program      string `json:"program"`
		Family       string `json:"family"`
		Function     string `json:"function"`
		SourcePath   string `json:"source_path"`
		Category     string `json:"category"`
		Detail       string `json:"detail"`
		GeneralOwner string `json:"general_owner"`
		Reachable    bool   `json:"reachable"`
	} `json:"function_rejections"`
}

type implicitMemberWitness struct {
	program  string
	family   string
	function string
	source   string
	tokens   []string
}

func TestImplicitMemberWitnessesMatchQualifiedReachableCorpus(t *testing.T) {
	root := iteratorLiteralProjectRoot(t)
	reportPath := filepath.Join(root, "v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pi-live-general-placeholder-expression-retained-corpus.json")
	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	var report implicitMemberCorpusRecord
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	witnesses := []implicitMemberWitness{
		{"06_01_compiler_method_call", "06_01", "Counter.inc", "v12/fixtures/exec/06_01_compiler_method_call/main.able", []string{"fn #inc() -> i32 { #value + 1 }"}},
		{"06_01_compiler_pipe", "06_01", "main", "v12/fixtures/exec/06_01_compiler_pipe/main.able", []string{"box |> #inc"}},
		{"07_04_trailing_lambda_method_syntax", "07_04", "Box.combine", "v12/fixtures/exec/07_04_trailing_lambda_method_syntax/main.able", []string{"f(#value, seed)"}},
		{"07_04_trailing_lambda_method_syntax", "07_04", "Box.map_value", "v12/fixtures/exec/07_04_trailing_lambda_method_syntax/main.able", []string{"f(#value)"}},
		{"07_05_partial_application", "07_05", "Box.add", "v12/fixtures/exec/07_05_partial_application/main.able", []string{"#value + delta"}},
		{"07_06_shorthand_member_placeholder_lambdas", "07_06", "Box.bump", "v12/fixtures/exec/07_06_shorthand_member_placeholder_lambdas/main.able", []string{"#value = #value + 1", "#value\n  }"}},
		{"07_06_shorthand_member_placeholder_lambdas", "07_06", "Box.scale", "v12/fixtures/exec/07_06_shorthand_member_placeholder_lambdas/main.able", []string{"#value * factor"}},
		{"07_06_shorthand_member_placeholder_lambdas", "07_06", "describe", "v12/fixtures/exec/07_06_shorthand_member_placeholder_lambdas/main.able", []string{"fn describe(box: Box) -> String { `value ${#value}` }"}},
		{"07_07_bytecode_implicit_iterator", "07_07", "Pair.sum", "v12/fixtures/exec/07_07_bytecode_implicit_iterator/main.able", []string{"#a + #b", "Iterator i32"}},
	}
	wantPrograms := make(map[string]bool)
	wantFamilies := make(map[string]bool)
	wantRows := make(map[string]implicitMemberWitness)
	for _, witness := range witnesses {
		wantPrograms[witness.program] = true
		wantFamilies[witness.family] = true
		wantRows[witness.program+"\x00"+witness.function] = witness
	}
	gotPrograms := append([]string(nil), report.QualifiedCandidate.Programs...)
	wantProgramList := make([]string, 0, len(wantPrograms))
	for program := range wantPrograms {
		wantProgramList = append(wantProgramList, program)
	}
	sort.Strings(gotPrograms)
	sort.Strings(wantProgramList)
	if report.QualifiedCandidate.Owner != "ast-node-implicitmemberexpression" ||
		!report.QualifiedCandidate.Qualified || report.QualifiedCandidate.ReachableOccurrences != 9 ||
		len(report.QualifiedCandidate.Families) != len(wantFamilies) ||
		strings.Join(gotPrograms, "\n") != strings.Join(wantProgramList, "\n") {
		t.Fatalf("qualified implicit-member owner differs: %+v", report.QualifiedCandidate)
	}
	found := make(map[string]bool)
	for _, row := range report.FunctionRejections {
		if !row.Reachable || row.GeneralOwner != "ast-node-implicitmemberexpression" {
			continue
		}
		key := row.Program + "\x00" + row.Function
		witness, ok := wantRows[key]
		if !ok || found[key] || row.Family != witness.family || row.SourcePath != witness.source ||
			row.Category != "unsupported-ast-node" || row.Detail != "unsupported AST node ImplicitMemberExpression" {
			t.Fatalf("unexpected reachable implicit-member row: %+v", row)
		}
		found[key] = true
	}
	if len(found) != len(witnesses) {
		t.Fatalf("reachable implicit-member witnesses = %v", found)
	}
	for _, witness := range witnesses {
		source, err := os.ReadFile(filepath.Join(root, witness.source))
		if err != nil {
			t.Fatal(err)
		}
		for _, token := range witness.tokens {
			if !strings.Contains(string(source), token) {
				t.Fatalf("%s/%s no longer covers %q", witness.program, witness.function, token)
			}
		}
	}
}
