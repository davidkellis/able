package programlower

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/driver"
)

type overloadIdentityReconciliationRecord struct {
	ExternalAdmissionAfter struct {
		RemainingApplications []string `json:"remaining_image_audit_applications"`
		RemainingOwner        string   `json:"remaining_image_audit_owner"`
	} `json:"external_admission_after"`
	CorpusAfter struct {
		AdmissionFailureRanking []struct {
			Owner    string `json:"owner"`
			Programs int    `json:"programs"`
			Families int    `json:"families"`
		} `json:"admission_failure_ranking"`
	} `json:"corpus_after"`
	RequiredNextLane string `json:"required_next_lane"`
}

func TestOverloadIdentityInventoryAdmitsAllSixBlockedApplicationCatalogues(t *testing.T) {
	root := overloadIdentityProjectRoot(t)
	applications := []string{
		"config_validation_extraction",
		"log_routing_redaction",
		"policy_record_dispatch",
		"regex_set_audit",
		"regex_stream_audit",
		"regex_suffix_audit",
	}
	for _, application := range applications {
		t.Run(application, func(t *testing.T) {
			loaded := loadOverloadIdentityApplication(t, root, application)
			checked, err := CheckProgram(loaded)
			if err != nil {
				t.Fatal(err)
			}
			if diagnostics := checked.Result().Diagnostics; len(diagnostics) != 0 {
				t.Fatalf("typecheck diagnostics = %+v", diagnostics)
			}
			image, coverage, err := checked.Lower(root, 9_100, Options{HostFunctions: map[string]string{"able.math.hypot": "f64"}})
			if err != nil {
				t.Fatalf("live overload lowering: %v; coverage=%+v", err, coverage)
			}
			if !coverage.Complete() {
				t.Fatalf("live overload coverage is incomplete: %+v", coverage)
			}
			seqTargets := overloadProgramTargets(image, "able.text.automata_dsl", "AutomataDSL.seq")
			unionTargets := overloadProgramTargets(image, "able.text.automata_dsl", "AutomataDSL.union")
			if len(seqTargets) != 2 || len(unionTargets) != 2 {
				t.Fatalf("live overload catalogue: seq=%v union=%v", seqTargets, unionTargets)
			}
			assertProgramRoundTrip(t, image)

			builder, err := buildOverloadIdentityModel(loaded)
			if err != nil {
				t.Fatal(err)
			}
			seq := overloadIdentityGroup(builder.model, "able.text.automata_dsl", "AutomataDSL", "seq")
			union := overloadIdentityGroup(builder.model, "able.text.automata_dsl", "AutomataDSL", "union")
			if got := overloadIdentityParameterShapes(builder.model, seq); strings.Join(got, ";") != "Array<AutomataExpr>;AutomataExpr,AutomataExpr" {
				t.Fatalf("AutomataDSL.seq shapes = %v", got)
			}
			if got := overloadIdentityParameterShapes(builder.model, union); strings.Join(got, ";") != "Array<AutomataExpr>;AutomataExpr,AutomataExpr" {
				t.Fatalf("AutomataDSL.union shapes = %v", got)
			}
			var first []byte
			for run := 0; run < 3; run++ {
				current, err := buildOverloadIdentityModel(loaded)
				if err != nil {
					t.Fatal(err)
				}
				encoded, err := encodeOverloadIdentityModel(current.model)
				if err != nil {
					t.Fatal(err)
				}
				if run == 0 {
					first = encoded
				} else if !bytes.Equal(first, encoded) {
					t.Fatalf("model encoding changed on run %d", run+1)
				}
			}
			t.Logf("callables=%d parameters=%d generics=%d constraints=%d encoded_bytes=%d",
				len(builder.model.Callables), len(builder.model.Parameters), len(builder.model.Generics),
				len(builder.model.Constraints), len(first))
		})
	}
}

func TestOverloadIdentityInventoryMatchesReconciledBroadOwner(t *testing.T) {
	root := overloadIdentityProjectRoot(t)
	data, err := os.ReadFile(filepath.Join(root,
		"v12/docs/perf-baselines/2026-08-17-bytecode-frontier-architecture-reconciliation-generic-interface-identity-retained.json"))
	if err != nil {
		t.Fatal(err)
	}
	var record overloadIdentityReconciliationRecord
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"config_validation_extraction",
		"log_routing_redaction",
		"policy_record_dispatch",
		"regex_set_audit",
		"regex_stream_audit",
		"regex_suffix_audit",
	}
	got := append([]string(nil), record.ExternalAdmissionAfter.RemainingApplications...)
	sort.Strings(want)
	sort.Strings(got)
	if strings.Join(got, "\n") != strings.Join(want, "\n") ||
		record.ExternalAdmissionAfter.RemainingOwner != "duplicate-function-catalogue-automatadsl-seq" ||
		record.RequiredNextLane != "bytecode-program-image-overload-identity-feasibility" {
		t.Fatalf("reconciliation frontier changed: applications=%v owner=%q next=%q",
			got, record.ExternalAdmissionAfter.RemainingOwner, record.RequiredNextLane)
	}
	found := false
	for _, owner := range record.CorpusAfter.AdmissionFailureRanking {
		if owner.Owner == "duplicate-function-catalogue-automatadsl-seq" {
			if owner.Programs != 24 || owner.Families != 24 {
				t.Fatalf("overload corpus owner = %+v", owner)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("reconciliation record no longer contains overload owner")
	}
	source, err := os.ReadFile(filepath.Join(root, "..", "able-stdlib", "src", "text", "automata_dsl.able"))
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{
		"fn seq(exprs: Array AutomataExpr)",
		"fn seq(first: AutomataExpr, second: AutomataExpr)",
		"fn union(exprs: Array AutomataExpr)",
		"fn union(first: AutomataExpr, second: AutomataExpr)",
	} {
		if !bytes.Contains(source, []byte(token)) {
			t.Fatalf("canonical overload source no longer contains %q", token)
		}
	}
}

func TestOverloadIdentityInventoryCoversAllAffectedCorpusFamilies(t *testing.T) {
	root := overloadIdentityProjectRoot(t)
	fixtures := []string{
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
	for _, fixture := range fixtures {
		t.Run(fixture, func(t *testing.T) {
			loaded := loadOverloadIdentitySource(t, root,
				filepath.Join(root, "v12", "fixtures", "exec", fixture, "main.able"))
			checked, err := CheckProgram(loaded)
			if err != nil {
				t.Fatal(err)
			}
			if diagnostics := checked.Result().Diagnostics; len(diagnostics) != 0 {
				t.Fatalf("typecheck diagnostics = %+v", diagnostics)
			}
			builder, err := buildOverloadIdentityModel(loaded)
			if err != nil {
				t.Fatal(err)
			}
			if len(overloadIdentityGroup(builder.model, "able.text.automata_dsl", "AutomataDSL", "seq")) != 2 ||
				len(overloadIdentityGroup(builder.model, "able.text.automata_dsl", "AutomataDSL", "union")) != 2 {
				t.Fatal("catalogue did not retain both canonical overload pairs")
			}
		})
	}
}

func overloadProgramTargets(image *semanticabi.ProgramImage, pkg, qualified string) []uint32 {
	result := make([]uint32, 0, 2)
	for index, function := range image.Functions {
		if image.Strings[function.Package] == pkg &&
			image.Strings[function.QualifiedName] == qualified {
			result = append(result, uint32(index))
		}
	}
	return result
}

func overloadIdentityGroup(model overloadIdentityModel, packageName, owner, name string) []uint32 {
	result := make([]uint32, 0)
	for _, callable := range model.Callables {
		if modelSymbol(model, callable.Package) == packageName &&
			modelSymbol(model, callable.Owner) == owner &&
			modelSymbol(model, callable.Name) == name {
			result = append(result, callable.ID)
		}
	}
	return result
}

func overloadIdentityParameterShapes(model overloadIdentityModel, callables []uint32) []string {
	result := make([]string, len(callables))
	for index, callable := range callables {
		result[index] = strings.Join(modelCallableParameterTypes(model, callable), ",")
	}
	sort.Strings(result)
	return result
}

func loadOverloadIdentityApplication(t *testing.T, root, application string) *driver.Program {
	t.Helper()
	return loadOverloadIdentitySource(t, root,
		filepath.Join(root, "v12", "examples", "benchmarks", application, application+".able"))
}

func loadOverloadIdentitySource(t *testing.T, root, source string) *driver.Program {
	t.Helper()
	loader, err := driver.NewLoader([]driver.SearchPath{
		{Path: filepath.Join(root, "v12", "kernel", "src"), Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace},
		{Path: filepath.Join(root, "..", "able-stdlib", "src"), Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	loaded, err := loader.Load(source)
	if err != nil {
		t.Fatal(err)
	}
	return loaded
}

func overloadIdentityProjectRoot(t *testing.T) string {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate overload identity inventory")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(source), "..", "..", "..", "..", "..", ".."))
}
