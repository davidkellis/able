package semanticruntime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

type whereClauseCorpusRecord struct {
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

type whereClauseWitness struct {
	program     string
	family      string
	packageName string
	function    string
	source      string
	tokens      []string
	clauses     int
	constraints int
}

func TestWhereClauseWitnessesMatchQualifiedReachableCorpusAndSource(t *testing.T) {
	root := iteratorLiteralProjectRoot(t)
	reportPath := filepath.Join(root,
		"v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained-corpus.json")
	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	var report whereClauseCorpusRecord
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	witnesses := []whereClauseWitness{
		{"04_01_type_inference_constraints", "04_01", "exec_04_01_type_inference_constraints.exec_04_01_type_inference_constraints", "describe_pair", "v12/fixtures/exec/04_01_type_inference_constraints/main.able", []string{"where T: Describable", "pair.left.describe()", "pair.right.describe()"}, 1, 1},
		{"06_12_12_stdlib_collections_persistent_map_set", "06_12", "able.collections.persistent_map", "hash_key", "../able-stdlib/src/collections/persistent_map.able", []string{"fn hash_key<K>", "where K: Hash", "key.hash(hasher)"}, 1, 1},
		{"06_12_12_stdlib_collections_persistent_map_set", "06_12", "able.collections.persistent_map", "eq_key", "../able-stdlib/src/collections/persistent_map.able", []string{"fn eq_key<K>", "where K: Eq", "left == right"}, 1, 1},
		{"06_12_12_stdlib_collections_persistent_map_set", "06_12", "able.collections.persistent_map", "create_collision", "../able-stdlib/src/collections/persistent_map.able", []string{"fn create_collision<K, V>", "where K: Clone, V: Clone"}, 2, 2},
		{"06_12_12_stdlib_collections_persistent_map_set", "06_12", "able.collections.persistent_map", "create_branching_node", "../able-stdlib/src/collections/persistent_map.able", []string{"fn create_branching_node<K, V>", "where K: Clone, V: Clone"}, 2, 2},
		{"06_12_12_stdlib_collections_persistent_map_set", "06_12", "able.collections.persistent_map", "assoc_slot", "../able-stdlib/src/collections/persistent_map.able", []string{"fn assoc_slot<K, V>", "where K: Hash + Eq + Clone, V: Clone"}, 2, 4},
		{"06_12_12_stdlib_collections_persistent_map_set", "06_12", "able.collections.persistent_map", "dissoc_slot", "../able-stdlib/src/collections/persistent_map.able", []string{"fn dissoc_slot<K, V>", "where K: Hash + Eq + Clone, V: Clone"}, 2, 4},
		{"06_12_12_stdlib_collections_persistent_map_set", "06_12", "able.collections.persistent_map", "hamt_get", "../able-stdlib/src/collections/persistent_map.able", []string{"fn hamt_get<K, V>", "where K: Hash + Eq + Clone, V: Clone"}, 2, 4},
		{"06_12_12_stdlib_collections_persistent_map_set", "06_12", "able.collections.persistent_map", "hamt_contains", "../able-stdlib/src/collections/persistent_map.able", []string{"fn hamt_contains<K, V>", "where K: Hash + Eq + Clone, V: Clone"}, 2, 4},
		{"06_12_15_stdlib_collections_hash_map_set", "06_12", "able.collections.hash_set", "visit_keys", "../able-stdlib/src/collections/hash_set.able", []string{"fn visit_keys<T>", "where T: Hash + Eq", "source.for_each"}, 1, 2},
		{"07_02_01_verbose_anonymous_fn", "07_02", "exec_07_02_01_verbose_anonymous_fn.exec_07_02_01_verbose_anonymous_fn", "main", "v12/fixtures/exec/07_02_01_verbose_anonymous_fn/main.able", []string{"stringify := fn<T>", "where T: Display", "value.to_string()"}, 1, 1},
		{"14_02_hash_eq_primitives", "14_02", "exec_14_02_hash_eq_primitives.exec_14_02_hash_eq_primitives", "hash_value", "v12/fixtures/exec/14_02_hash_eq_primitives/main.able", []string{"fn hash_value<T>", "where T: Hash", "value.hash(hasher)"}, 1, 1},
	}
	wantPrograms := make(map[string]bool)
	wantFamilies := make(map[string]bool)
	wantRows := make(map[string]whereClauseWitness, len(witnesses))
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
	if report.QualifiedCandidate.Owner != "ast-node-whereclauseconstraint" ||
		!report.QualifiedCandidate.Qualified || report.QualifiedCandidate.ReachableOccurrences != 12 ||
		len(report.QualifiedCandidate.Families) != len(wantFamilies) ||
		strings.Join(gotPrograms, "\n") != strings.Join(wantProgramList, "\n") {
		t.Fatalf("qualified where-clause owner differs: %+v", report.QualifiedCandidate)
	}
	found := make(map[string]bool)
	for _, row := range report.FunctionRejections {
		if !row.Reachable || row.GeneralOwner != "ast-node-whereclauseconstraint" {
			continue
		}
		key := row.Program + "\x00" + row.Function
		witness, ok := wantRows[key]
		if !ok || found[key] || row.Family != witness.family || row.Package != witness.packageName ||
			row.SourcePath != witness.source || row.Category != "unsupported-ast-node" ||
			row.Detail != "unsupported AST node WhereClauseConstraint" {
			t.Fatalf("unexpected reachable where-clause row: %+v", row)
		}
		found[key] = true
	}
	if len(found) != len(witnesses) {
		t.Fatalf("reachable where-clause witnesses = %v", found)
	}
	parserInstance, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer parserInstance.Close()
	clauseTotal, constraintTotal := 0, 0
	interfaces := make(map[string]bool)
	for _, witness := range witnesses {
		source, err := os.ReadFile(filepath.Clean(filepath.Join(root, witness.source)))
		if err != nil {
			t.Fatal(err)
		}
		for _, token := range witness.tokens {
			if !strings.Contains(string(source), token) {
				t.Fatalf("%s/%s no longer covers %q", witness.program, witness.function, token)
			}
		}
		module, err := parserInstance.ParseModule(source)
		if err != nil {
			t.Fatalf("parse %s: %v", witness.source, err)
		}
		function := findWhereWitnessFunction(module, witness.function)
		if function == nil {
			t.Fatalf("%s has no function %s", witness.source, witness.function)
		}
		clauses, constraints := 0, 0
		ast.Walk(function, func(node ast.Node) bool {
			clause, ok := node.(*ast.WhereClauseConstraint)
			if !ok {
				return true
			}
			clauses++
			for _, constraint := range clause.Constraints {
				if constraint == nil || constraint.InterfaceType == nil {
					continue
				}
				constraints++
				interfaces[whereClauseTypeName(constraint.InterfaceType)] = true
			}
			return true
		})
		if clauses != witness.clauses || constraints != witness.constraints {
			t.Fatalf("%s/%s clauses=%d constraints=%d want=%d/%d",
				witness.program, witness.function, clauses, constraints, witness.clauses, witness.constraints)
		}
		clauseTotal += clauses
		constraintTotal += constraints
	}
	wantInterfaces := []string{"Clone", "Describable", "Display", "Eq", "Hash"}
	gotInterfaces := make([]string, 0, len(interfaces))
	for name := range interfaces {
		gotInterfaces = append(gotInterfaces, name)
	}
	sort.Strings(gotInterfaces)
	if clauseTotal != 18 || constraintTotal != 27 ||
		strings.Join(gotInterfaces, "\n") != strings.Join(wantInterfaces, "\n") {
		t.Fatalf("where source inventory clauses=%d constraints=%d interfaces=%v",
			clauseTotal, constraintTotal, gotInterfaces)
	}
}

func findWhereWitnessFunction(module *ast.Module, name string) *ast.FunctionDefinition {
	var result *ast.FunctionDefinition
	ast.Walk(module, func(node ast.Node) bool {
		function, ok := node.(*ast.FunctionDefinition)
		if ok && function.ID != nil && function.ID.Name == name && result == nil {
			result = function
			return false
		}
		return result == nil
	})
	return result
}

func whereClauseTypeName(expression ast.TypeExpression) string {
	simple, ok := expression.(*ast.SimpleTypeExpression)
	if !ok || simple == nil || simple.Name == nil {
		return ""
	}
	return simple.Name.Name
}
