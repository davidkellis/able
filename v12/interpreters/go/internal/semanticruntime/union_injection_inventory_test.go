package semanticruntime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type unionInjectionCorpusRecord struct {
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

type unionInjectionWitness struct {
	program    string
	family     string
	function   string
	source     string
	detail     string
	tokens     []string
	direct     int
	generic    int
	interface_ int
}

func TestUnionInjectionInventoryMatchesQualifiedReachableCorpus(t *testing.T) {
	root := iteratorLiteralProjectRoot(t)
	data, err := os.ReadFile(filepath.Join(root,
		"v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-corpus.json"))
	if err != nil {
		t.Fatal(err)
	}
	var report unionInjectionCorpusRecord
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	witnesses := []unionInjectionWitness{
		{
			"04_06_01_union_payload_patterns", "04_06", "main",
			"v12/fixtures/exec/04_06_01_union_payload_patterns/main.able",
			"semanticabi: function 0 instruction 3 moves incompatible register types Op <- Add",
			[]string{"union Op = Add | Neg", "first: Op = Add", "second: Op = Neg", "present: Maybe i32 = Some", "missing: Maybe i32 = None"},
			2, 2, 0,
		},
		{
			"04_06_03_union_construction_result_option", "04_06", "main",
			"v12/fixtures/exec/04_06_03_union_construction_result_option/main.able",
			"semanticabi: function 0 instruction 1 moves incompatible register types Option<i32> <- i32",
			[]string{"union Option T = nil | T", "union Result T = Error | T", "some: Option i32 = 4", "none: Option i32 = nil", "ok: Result i32 = 9", "bad: Result i32 = DivisionByZeroError"},
			1, 2, 1,
		},
		{
			"05_02_identifier_wildcard_typed_patterns", "05_02", "main",
			"v12/fixtures/exec/05_02_identifier_wildcard_typed_patterns/main.able",
			"semanticabi: function 0 instruction 1 moves incompatible register types Val <- String",
			[]string{"union Val = i32 | String", "value: Val := \"hi\"", "other: Val := 9"},
			2, 0, 0,
		},
		{
			"06_12_12_stdlib_collections_persistent_map_set", "06_12", "create_branching_node",
			"../able-stdlib/src/collections/persistent_map.able",
			"semanticabi: function 0 instruction 19 moves incompatible register types HamtSlot<K,V> <- HamtLeaf<K,V>",
			[]string{"union HamtSlot K V = HamtSlotEmpty | HamtLeaf<K, V> | HamtSlotNode<K, V> | HamtSlotCollision<K, V>", "fn create_branching_node<K, V>", "leaf_slot: HamtSlot K V := leaf", "other_slot: HamtSlot K V := other", "HamtSlotNode { node }"},
			0, 4, 0,
		},
	}
	const owner = "union-injection-assignability"
	wantPrograms := make([]string, 0, len(witnesses))
	wantRows := make(map[string]unionInjectionWitness, len(witnesses))
	totalDirect, totalGeneric, totalInterface := 0, 0, 0
	for _, witness := range witnesses {
		wantPrograms = append(wantPrograms, witness.program)
		wantRows[witness.program] = witness
		totalDirect += witness.direct
		totalGeneric += witness.generic
		totalInterface += witness.interface_
	}
	gotPrograms := append([]string(nil), report.QualifiedCandidate.Programs...)
	sort.Strings(wantPrograms)
	sort.Strings(gotPrograms)
	if report.Corpus.InventoriedFixtures != 284 || report.Corpus.FlowFunctions != 29174 ||
		report.Corpus.PreflightFunctions != 83 || report.Corpus.ReachableRejections != 56 ||
		report.Corpus.UnreachableRejections != 27 || report.Corpus.RequiredUnresolvedCallFeatures != 88 ||
		report.QualifiedCandidate.Owner != owner || !report.QualifiedCandidate.Qualified ||
		report.QualifiedCandidate.ReachableOccurrences != 4 || len(report.QualifiedCandidate.Families) != 3 ||
		strings.Join(gotPrograms, "\n") != strings.Join(wantPrograms, "\n") {
		t.Fatalf("retained union frontier differs: corpus=%+v candidate=%+v", report.Corpus, report.QualifiedCandidate)
	}
	found := make(map[string]bool, len(witnesses))
	for _, row := range report.FunctionRejections {
		if !row.Reachable || row.GeneralOwner != owner {
			continue
		}
		witness, ok := wantRows[row.Program]
		if !ok || found[row.Program] || row.Family != witness.family || row.Function != witness.function ||
			row.SourcePath != witness.source || row.Category != "incompatible-register-move" || row.Detail != witness.detail {
			t.Fatalf("unexpected reachable union injection row: %+v", row)
		}
		found[row.Program] = true
	}
	if len(found) != len(witnesses) {
		t.Fatalf("reachable union injection witnesses = %v", found)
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
	if totalDirect != 5 || totalGeneric != 8 || totalInterface != 1 || totalDirect+totalGeneric+totalInterface != 14 {
		t.Fatalf("union injection source inventory = direct:%d generic:%d interface:%d", totalDirect, totalGeneric, totalInterface)
	}
}
