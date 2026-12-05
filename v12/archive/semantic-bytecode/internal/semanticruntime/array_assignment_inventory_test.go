package semanticruntime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type arrayAssignmentCorpusRecord struct {
	Corpus struct {
		InventoriedFixtures            int `json:"inventoried_fixtures"`
		FlowFunctions                  int `json:"flow_functions"`
		PreflightFunctions             int `json:"preflight_functions"`
		ReachableRejections            int `json:"reachable_rejections"`
		UnreachableRejections          int `json:"unreachable_rejections"`
		RequiredUnresolvedCallFeatures int `json:"required_unresolved_call_features"`
	} `json:"corpus"`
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

func TestArrayAssignmentOwnerIsAbsentFromRetainedCorpus(t *testing.T) {
	root := iteratorLiteralProjectRoot(t)
	data, err := os.ReadFile(filepath.Join(
		root,
		"v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-corpus.json",
	))
	if err != nil {
		t.Fatal(err)
	}
	var report arrayAssignmentCorpusRecord
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	const closedOwner = "unsupported-assignment-target-unsupported-assignment-target-ast-arraypattern"
	for _, row := range report.FunctionRejections {
		if row.GeneralOwner == closedOwner {
			t.Fatalf("array assignment rejection remains: %+v", row)
		}
	}
	wantPrograms := []string{
		"04_06_01_union_payload_patterns",
		"04_06_03_union_construction_result_option",
		"05_02_identifier_wildcard_typed_patterns",
		"06_12_12_stdlib_collections_persistent_map_set",
	}
	gotPrograms := append([]string(nil), report.QualifiedCandidate.Programs...)
	sort.Strings(gotPrograms)
	sort.Strings(wantPrograms)
	if report.Corpus.InventoriedFixtures != 284 ||
		report.Corpus.FlowFunctions != 29174 ||
		report.Corpus.PreflightFunctions != 83 ||
		report.Corpus.ReachableRejections != 56 ||
		report.Corpus.UnreachableRejections != 27 ||
		report.Corpus.RequiredUnresolvedCallFeatures != 88 ||
		report.QualifiedCandidate.Owner != "union-injection-assignability" ||
		report.QualifiedCandidate.ReachableOccurrences != 4 ||
		len(report.QualifiedCandidate.Families) != 3 ||
		strings.Join(gotPrograms, "\n") != strings.Join(wantPrograms, "\n") {
		t.Fatalf("retained corpus frontier differs: corpus=%+v candidate=%+v",
			report.Corpus, report.QualifiedCandidate)
	}
}

type arrayAssignmentWitness struct {
	program      string
	family       string
	source       string
	tokens       []string
	sites        int
	rest         int
	reassign     int
	wildcard     int
	nested       int
	mismatch     int
	typedContext int
}

func TestArrayAssignmentWitnessesMatchQualifiedReachableCorpus(t *testing.T) {
	root := iteratorLiteralProjectRoot(t)
	reportPath := filepath.Join(root, "v12/docs/perf-baselines/2026-08-16-bytecode-semanticruntime-m5wi-live-general-where-clause-constraint-retained-corpus.json")
	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	var report arrayAssignmentCorpusRecord
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	witnesses := []arrayAssignmentWitness{
		{
			"05_02_array_nested_patterns", "05_02",
			"v12/fixtures/exec/05_02_array_nested_patterns/main.able",
			[]string{"[first, second, ...tail] := data", "] := points", "Point { x::x1, y::y1 }", "...rest"},
			2, 2, 0, 0, 1, 0, 0,
		},
		{
			"05_02_identifier_wildcard_typed_patterns", "05_02",
			"v12/fixtures/exec/05_02_identifier_wildcard_typed_patterns/main.able",
			[]string{"[_, middle, _] := [1, 2, 3]", "typed_middle: i32 := middle"},
			1, 0, 0, 1, 0, 0, 1,
		},
		{
			"05_03_assignment_evaluation_order", "05_03",
			"v12/fixtures/exec/05_03_assignment_evaluation_order/main.able",
			[]string{"[a, b] := next_pair(counter)", "[a, b] = next_pair(counter)"},
			2, 0, 1, 0, 0, 0, 0,
		},
		{
			"06_01_compiler_assignment_pattern_errors", "06_01",
			"v12/fixtures/exec/06_01_compiler_assignment_pattern_errors/main.able",
			[]string{"if [first, second, third] := data"},
			1, 0, 0, 0, 0, 1, 0,
		},
		{
			"06_01_compiler_assignment_pattern_rest_mismatch", "06_01",
			"v12/fixtures/exec/06_01_compiler_assignment_pattern_rest_mismatch/main.able",
			[]string{"if [first, second, ...tail] := data"},
			1, 1, 0, 0, 0, 1, 0,
		},
	}
	wantPrograms := make([]string, 0, len(witnesses))
	wantFamilies := make(map[string]bool)
	wantRows := make(map[string]arrayAssignmentWitness)
	totalSites, restSites, reassignSites, wildcardSites := 0, 0, 0, 0
	nestedSites, mismatchSites, typedContexts := 0, 0, 0
	for _, witness := range witnesses {
		wantPrograms = append(wantPrograms, witness.program)
		wantFamilies[witness.family] = true
		wantRows[witness.program] = witness
		totalSites += witness.sites
		restSites += witness.rest
		reassignSites += witness.reassign
		wildcardSites += witness.wildcard
		nestedSites += witness.nested
		mismatchSites += witness.mismatch
		typedContexts += witness.typedContext
	}
	gotPrograms := append([]string(nil), report.QualifiedCandidate.Programs...)
	sort.Strings(gotPrograms)
	sort.Strings(wantPrograms)
	const owner = "unsupported-assignment-target-unsupported-assignment-target-ast-arraypattern"
	if report.QualifiedCandidate.Owner != owner || !report.QualifiedCandidate.Qualified ||
		report.QualifiedCandidate.ReachableOccurrences != 5 ||
		len(report.QualifiedCandidate.Families) != len(wantFamilies) ||
		strings.Join(gotPrograms, "\n") != strings.Join(wantPrograms, "\n") {
		t.Fatalf("qualified array assignment owner differs: %+v", report.QualifiedCandidate)
	}
	found := make(map[string]bool)
	for _, row := range report.FunctionRejections {
		if !row.Reachable || row.GeneralOwner != owner {
			continue
		}
		witness, ok := wantRows[row.Program]
		if !ok || found[row.Program] || row.Family != witness.family || row.Function != "main" ||
			row.SourcePath != witness.source || row.Category != "unsupported-assignment-target" ||
			row.Detail != "unsupported assignment target *ast.ArrayPattern" {
			t.Fatalf("unexpected reachable array assignment row: %+v", row)
		}
		found[row.Program] = true
	}
	if len(found) != len(witnesses) {
		t.Fatalf("reachable array assignment witnesses = %v", found)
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
	if totalSites != 7 || restSites != 3 || reassignSites != 1 || wildcardSites != 1 ||
		nestedSites != 1 || mismatchSites != 2 || typedContexts != 1 {
		t.Fatalf("array assignment inventory = sites:%d rest:%d reassign:%d wildcard:%d nested:%d mismatch:%d typed-context:%d",
			totalSites, restSites, reassignSites, wildcardSites, nestedSites, mismatchSites, typedContexts)
	}
}
