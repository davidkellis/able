package semanticruntime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

type iteratorLiteralCorpusRecord struct {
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
		Package      string `json:"package"`
		Function     string `json:"function"`
		SourcePath   string `json:"source_path"`
		Category     string `json:"category"`
		Detail       string `json:"detail"`
		GeneralOwner string `json:"general_owner"`
		Reachable    bool   `json:"reachable"`
	} `json:"function_rejections"`
}

type iteratorLiteralWitness struct {
	program     string
	family      string
	packageName string
	function    string
	source      string
	tokens      []string
}

func TestIteratorLiteralWitnessesMatchQualifiedReachableCorpus(t *testing.T) {
	projectRoot := iteratorLiteralProjectRoot(t)
	reportPath := filepath.Join(
		projectRoot,
		"v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5ui-live-general-interface-upcast-retained-corpus.json",
	)
	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	var report iteratorLiteralCorpusRecord
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	witnesses := []iteratorLiteralWitness{
		{"06_01_compiler_iterator_literal", "06_01", "exec_06_01_compiler_iterator_literal.exec_06_01_compiler_iterator_literal", "main", "v12/fixtures/exec/06_01_compiler_iterator_literal/main.able", []string{"Iterator i32 { gen =>", "gen.yield(1)", "gen.stop()"}},
		{"06_07_generator_yield_iterator_end", "06_07", "exec_06_07_generator_yield_iterator_end.exec_06_07_generator_yield_iterator_end", "main", "v12/fixtures/exec/06_07_generator_yield_iterator_end/main.able", []string{"Iterator i32 { gen =>", "gen-after-yield", "gen.stop()"}},
		{"06_07_iterator_pipeline", "06_07", "exec_06_07_iterator_pipeline.exec_06_07_iterator_pipeline", "main", "v12/fixtures/exec/06_07_iterator_pipeline/main.able", []string{"iter := Iterator {", "while count <= 4", "gen.yield(count)", "IteratorEnd"}},
		{"06_12_18_stdlib_collections_array_range", "06_12", "able.core.iteration", "impl:Iterable:KernelRange.iterator", "../able-stdlib/src/core/iteration.able", []string{"impl Iterable i32 for KernelRange", "Iterator i32 { gen =>", "loop {", "gen.stop()", "gen.yield(current)"}},
		{"07_07_bytecode_implicit_iterator", "07_07", "exec_07_07_bytecode_implicit_iterator.exec_07_07_bytecode_implicit_iterator", "main", "v12/fixtures/exec/07_07_bytecode_implicit_iterator/main.able", []string{"Iterator i32 { gen =>", "gen.yield(3)", "iter.next()"}},
		{"07_09_bytecode_iterator_yield", "07_09", "exec_07_09_bytecode_iterator_yield.exec_07_09_bytecode_iterator_yield", "main", "v12/fixtures/exec/07_09_bytecode_iterator_yield/main.able", []string{"Iterator i32 { gen =>", "continue", "break", "gen.yield(9)"}},
		{"07_10_iterator_reentrancy", "07_10", "exec_07_10_iterator_reentrancy.exec_07_10_iterator_reentrancy", "main", "v12/fixtures/exec/07_10_iterator_reentrancy/main.able", []string{"Holder { iter:", "Iterator i32 { gen =>", "it.next()", "holder.iter = iter"}},
	}
	wantPrograms := make([]string, 0, len(witnesses))
	wantFamilies := make(map[string]bool)
	wantRows := make(map[string]iteratorLiteralWitness, len(witnesses))
	for _, witness := range witnesses {
		wantPrograms = append(wantPrograms, witness.program)
		wantFamilies[witness.family] = true
		wantRows[witness.program] = witness
	}
	sort.Strings(wantPrograms)
	gotPrograms := append([]string(nil), report.QualifiedCandidate.Programs...)
	sort.Strings(gotPrograms)
	if report.QualifiedCandidate.Owner != "ast-node-iteratorliteral" ||
		!report.QualifiedCandidate.Qualified ||
		report.QualifiedCandidate.ReachableOccurrences != len(witnesses) ||
		strings.Join(gotPrograms, "\n") != strings.Join(wantPrograms, "\n") ||
		len(report.QualifiedCandidate.Families) != len(wantFamilies) {
		t.Fatalf("qualified iterator owner differs: %+v", report.QualifiedCandidate)
	}
	found := make(map[string]bool, len(witnesses))
	for _, row := range report.FunctionRejections {
		if !row.Reachable || row.GeneralOwner != "ast-node-iteratorliteral" {
			continue
		}
		witness, ok := wantRows[row.Program]
		if !ok || found[row.Program] || row.Family != witness.family ||
			row.Package != witness.packageName || row.Function != witness.function ||
			row.SourcePath != witness.source || row.Category != "unsupported-ast-node" ||
			row.Detail != "unsupported AST node IteratorLiteral" {
			t.Fatalf("unexpected reachable iterator row: %+v", row)
		}
		found[row.Program] = true
	}
	if len(found) != len(witnesses) {
		t.Fatalf("reachable iterator witnesses = %v, want %v", found, wantPrograms)
	}
	for _, witness := range witnesses {
		path := filepath.Clean(filepath.Join(projectRoot, witness.source))
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v", witness.program, err)
		}
		for _, token := range witness.tokens {
			if !bytesContainString(source, token) {
				t.Fatalf("%s no longer covers %q", witness.program, token)
			}
		}
	}
}

func iteratorLiteralProjectRoot(t *testing.T) string {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate iterator inventory test")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(source), "..", "..", "..", "..", ".."))
}

func bytesContainString(data []byte, value string) bool {
	return strings.Contains(string(data), value)
}
