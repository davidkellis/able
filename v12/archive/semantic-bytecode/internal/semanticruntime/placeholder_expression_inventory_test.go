package semanticruntime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type placeholderCorpusRecord struct {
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
		SourcePath   string `json:"source_path"`
		Category     string `json:"category"`
		Detail       string `json:"detail"`
		GeneralOwner string `json:"general_owner"`
		Reachable    bool   `json:"reachable"`
	} `json:"function_rejections"`
}

type placeholderWitness struct {
	program string
	family  string
	source  string
	tokens  []string
}

func TestPlaceholderExpressionWitnessesMatchQualifiedReachableCorpus(t *testing.T) {
	root := iteratorLiteralProjectRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "v12/docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5ii-live-general-iterator-literal-retained-corpus.json"))
	if err != nil {
		t.Fatal(err)
	}
	var report placeholderCorpusRecord
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	witnesses := []placeholderWitness{
		{"02_lexical_comments_identifiers", "02", "v12/fixtures/exec/02_lexical_comments_identifiers/main.able", []string{"|> (@ + camelCase2)"}},
		{"06_01_compiler_pipe", "06_01", "v12/fixtures/exec/06_01_compiler_pipe/main.able", []string{"5 |> (@ + 1)"}},
		{"06_01_compiler_placeholder_lambda", "06_01", "v12/fixtures/exec/06_01_compiler_placeholder_lambda/main.able", []string{"add(@, 10)", "@ * @", "combine(@2, @, @3)"}},
		{"07_05_partial_application", "07_05", "v12/fixtures/exec/07_05_partial_application/main.able", []string{"box.add(@)", "mark(\"first\", @1)", "mark(\"second\", @2)"}},
		{"07_06_shorthand_member_placeholder_lambdas", "07_06", "v12/fixtures/exec/07_06_shorthand_member_placeholder_lambdas/main.able", []string{"@2 * 100 + @1", "{ offset => (@ + offset) }", "{ => (@ * 2) }"}},
		{"07_08_bytecode_placeholder_lambda", "07_08", "v12/fixtures/exec/07_08_bytecode_placeholder_lambda/main.able", []string{"@2 * 100 + @1", "{ offset => (@ + offset) }"}},
	}
	wantPrograms := make([]string, 0, len(witnesses))
	wantFamilies := make(map[string]bool)
	wantRows := make(map[string]placeholderWitness)
	for _, witness := range witnesses {
		wantPrograms = append(wantPrograms, witness.program)
		wantFamilies[witness.family] = true
		wantRows[witness.program] = witness
	}
	sort.Strings(wantPrograms)
	gotPrograms := append([]string(nil), report.QualifiedCandidate.Programs...)
	sort.Strings(gotPrograms)
	if report.QualifiedCandidate.Owner != "ast-node-placeholderexpression" || !report.QualifiedCandidate.Qualified ||
		report.QualifiedCandidate.ReachableOccurrences != 6 || len(report.QualifiedCandidate.Families) != len(wantFamilies) ||
		strings.Join(gotPrograms, "\n") != strings.Join(wantPrograms, "\n") {
		t.Fatalf("qualified placeholder owner differs: %+v", report.QualifiedCandidate)
	}
	found := make(map[string]bool)
	for _, row := range report.FunctionRejections {
		if !row.Reachable || row.GeneralOwner != "ast-node-placeholderexpression" {
			continue
		}
		witness, ok := wantRows[row.Program]
		if !ok || found[row.Program] || row.Family != witness.family || row.SourcePath != witness.source ||
			row.Category != "unsupported-ast-node" || row.Detail != "unsupported AST node PlaceholderExpression" {
			t.Fatalf("unexpected reachable placeholder row: %+v", row)
		}
		found[row.Program] = true
	}
	if len(found) != len(witnesses) {
		t.Fatalf("reachable placeholder witnesses = %v", found)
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
}
