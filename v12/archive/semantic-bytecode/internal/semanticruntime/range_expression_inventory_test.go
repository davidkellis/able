package semanticruntime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type rangeCorpusRecord struct {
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

type rangeWitness struct {
	program   string
	family    string
	source    string
	tokens    []string
	inclusive int
	exclusive int
	value     int
	descend   int
}

func TestRangeWitnessesMatchQualifiedReachableCorpus(t *testing.T) {
	root := iteratorLiteralProjectRoot(t)
	reportPath := filepath.Join(root, "v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ci-live-general-implicit-member-expression-retained-corpus.json")
	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	var report rangeCorpusRecord
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	witnesses := []rangeWitness{
		{"06_01_compiler_for_loop", "06_01", "v12/fixtures/exec/06_01_compiler_for_loop/main.able", []string{"for n in 1..3"}, 1, 0, 0, 0},
		{"06_02_bytecode_unary_range_cast", "06_02", "v12/fixtures/exec/06_02_bytecode_unary_range_cast/main.able", []string{"values := 1..4"}, 1, 0, 1, 0},
		{"08_01_control_flow_fizzbuzz", "08_01", "v12/fixtures/exec/08_01_control_flow_fizzbuzz/main.able", []string{"for n in 1..15"}, 1, 0, 0, 0},
		{"08_02_numeric_sum_loop", "08_02", "v12/fixtures/exec/08_02_numeric_sum_loop/main.able", []string{"for value in 1..5"}, 1, 0, 0, 0},
		{"08_02_range_inclusive_exclusive", "08_02", "v12/fixtures/exec/08_02_range_inclusive_exclusive/main.able", []string{"for v in 1..3", "for v in 1...3", "for v in 3..1", "for v in 3...1", "for v in -2..1"}, 3, 2, 0, 2},
		{"11_00_errors_match_loop_combo", "11_00", "v12/fixtures/exec/11_00_errors_match_loop_combo/main.able", []string{"for step in 1..3"}, 1, 0, 0, 0},
	}
	wantPrograms := make([]string, 0, len(witnesses))
	wantFamilies := make(map[string]bool)
	wantRows := make(map[string]rangeWitness)
	totalSites, inclusive, exclusive, values, descending := 0, 0, 0, 0, 0
	for _, witness := range witnesses {
		wantPrograms = append(wantPrograms, witness.program)
		wantFamilies[witness.family] = true
		wantRows[witness.program] = witness
		totalSites += len(witness.tokens)
		inclusive += witness.inclusive
		exclusive += witness.exclusive
		values += witness.value
		descending += witness.descend
	}
	gotPrograms := append([]string(nil), report.QualifiedCandidate.Programs...)
	sort.Strings(gotPrograms)
	sort.Strings(wantPrograms)
	if report.QualifiedCandidate.Owner != "ast-node-rangeexpression" ||
		!report.QualifiedCandidate.Qualified || report.QualifiedCandidate.ReachableOccurrences != 6 ||
		len(report.QualifiedCandidate.Families) != len(wantFamilies) ||
		strings.Join(gotPrograms, "\n") != strings.Join(wantPrograms, "\n") {
		t.Fatalf("qualified range owner differs: %+v", report.QualifiedCandidate)
	}
	found := make(map[string]bool)
	for _, row := range report.FunctionRejections {
		if !row.Reachable || row.GeneralOwner != "ast-node-rangeexpression" {
			continue
		}
		witness, ok := wantRows[row.Program]
		if !ok || found[row.Program] || row.Family != witness.family || row.Function != "main" ||
			row.SourcePath != witness.source || row.Category != "unsupported-ast-node" ||
			row.Detail != "unsupported AST node RangeExpression" {
			t.Fatalf("unexpected reachable range row: %+v", row)
		}
		found[row.Program] = true
	}
	if len(found) != len(witnesses) {
		t.Fatalf("reachable range witnesses = %v", found)
	}
	for _, witness := range witnesses {
		source, err := os.ReadFile(filepath.Join(root, witness.source))
		if err != nil {
			t.Fatal(err)
		}
		for _, token := range witness.tokens {
			if !strings.Contains(string(source), token) {
				t.Fatalf("%s no longer covers %q", witness.program, token)
			}
		}
	}
	if totalSites != 10 || inclusive != 8 || exclusive != 2 || values != 1 || descending != 2 {
		t.Fatalf("range syntax inventory = sites:%d inclusive:%d exclusive:%d values:%d descending:%d",
			totalSites, inclusive, exclusive, values, descending)
	}
}
