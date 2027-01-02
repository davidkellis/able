package main

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

// exampleProgramTrees hold the programs that no other test compiles. A change
// of the language or the library must keep them up to date.
var exampleProgramTrees = []string{"fixtures/bench", "examples", "benchmarks"}

// exampleProgramsWithErrors show a diagnostic on purpose.
var exampleProgramsWithErrors = map[string]string{
	"examples/greet_typecheck_fail.able": "argument 1 has type i32, expected String",
}

// exampleBatch holds programs whose source roots do not overlap: they load as
// packages of one program, so the library is loaded and checked once.
type exampleBatch struct {
	entry    string
	roots    []driver.SearchPath
	packages []string
}

func (b *exampleBatch) overlaps(root string) bool {
	return slices.ContainsFunc(b.roots, func(other driver.SearchPath) bool {
		return withinDirectory(root, other.Path) || withinDirectory(other.Path, root)
	})
}

func TestExampleProgramsTypecheck(t *testing.T) {
	useJVMTestHome(t)
	root, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	var batches []*exampleBatch
	trees := make([]string, len(exampleProgramTrees))
	for i, tree := range exampleProgramTrees {
		trees[i] = filepath.Join(root, tree)
	}
	for i := 0; i < len(trees); i++ {
		tree := trees[i]
		groups, projects, err := directoryPackages(tree, false)
		if err != nil {
			t.Fatal(err)
		}
		trees = append(trees, projects...)
		if len(groups) == 0 {
			t.Fatalf("no programs in %s", tree)
		}
		for _, group := range groups {
			source, err := driver.SourceRoot(group.entry)
			if err != nil {
				t.Fatal(err)
			}
			at := slices.IndexFunc(batches, func(batch *exampleBatch) bool { return !batch.overlaps(source) })
			if at < 0 {
				at, batches = len(batches), append(batches, &exampleBatch{entry: group.entry})
			}
			batches[at].roots = append(batches[at].roots, driver.SearchPath{Path: source})
			batches[at].packages = append(batches[at].packages, group.packages...)
		}
	}
	reports := map[string][]string{}
	for _, batch := range batches {
		for _, diagnostic := range checkExampleBatch(t, batch) {
			if diagnostic.Diagnostic.Severity != typechecker.SeverityWarning {
				name, _ := filepath.Rel(root, diagnostic.Source.Path)
				name = filepath.ToSlash(name)
				reports[name] = append(reports[name], typechecker.DescribeModuleDiagnostic(diagnostic))
			}
		}
	}
	for name, expected := range exampleProgramsWithErrors {
		if !strings.Contains(strings.Join(reports[name], "\n"), expected) {
			t.Errorf("%s: got diagnostics %q, want %q", name, reports[name], expected)
		}
		delete(reports, name)
	}
	for _, name := range slices.Sorted(maps.Keys(reports)) {
		t.Error(strings.Join(reports[name], "\n"))
	}
}

func checkExampleBatch(t *testing.T, batch *exampleBatch) []typechecker.ModuleDiagnostic {
	t.Helper()
	paths, err := moduleenv.EntrySearchPaths(batch.entry)
	if err != nil {
		t.Fatal(err)
	}
	loader, err := driver.NewLoader(append(paths, batch.roots...))
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	program, err := loader.LoadWithOptions(batch.entry, driver.LoadOptions{IncludePackages: batch.packages})
	if err != nil {
		t.Fatal(err)
	}
	checker := typechecker.NewProgramChecker()
	checker.HostTarget = ast.HostTargetJava
	checker.LibraryEntry = true
	result, err := checker.Check(program)
	if err != nil {
		t.Fatal(err)
	}
	return result.Diagnostics
}
