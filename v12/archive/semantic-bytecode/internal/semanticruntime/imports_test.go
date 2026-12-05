package semanticruntime

import (
	goast "go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"
)

func TestInstanceHasOnlyPreflightedExportedConstructor(t *testing.T) {
	_, sourceFile, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate semanticruntime package")
	}
	path := filepath.Join(filepath.Dir(sourceFile), "instance.go")
	parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	constructors := make([]string, 0)
	for _, declaration := range parsed.Decls {
		function, ok := declaration.(*goast.FuncDecl)
		if !ok || function.Recv != nil || !strings.HasPrefix(function.Name.Name, "NewInstance") {
			continue
		}
		constructors = append(constructors, function.Name.Name)
	}
	if len(constructors) != 1 || constructors[0] != "NewInstanceForProgram" {
		t.Fatalf("exported instance constructors = %v", constructors)
	}
}

func TestProductionDependenciesExcludeLegacyOwners(t *testing.T) {
	_, sourceFile, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate semanticruntime package")
	}
	command := exec.Command("go", "list", "-deps", "./...")
	command.Dir = filepath.Dir(sourceFile)
	output, err := command.Output()
	if err != nil {
		t.Fatalf("go list semanticruntime dependencies: %v", err)
	}

	dependencies := make(map[string]struct{})
	for _, dependency := range strings.Fields(string(output)) {
		dependencies[dependency] = struct{}{}
	}
	required := "able/interpreter-go/internal/semanticabi"
	if _, ok := dependencies[required]; !ok {
		t.Fatalf("semanticruntime dependency graph omits %s", required)
	}
	for _, forbidden := range []string{
		"able/interpreter-go/pkg/ast",
		"able/interpreter-go/pkg/runtime",
		"able/interpreter-go/pkg/interpreter",
		"able/interpreter-go/pkg/compiler",
		"able/interpreter-go/pkg/compiler/bridge",
		"able/interpreter-go/internal/semanticabi/gobinding",
	} {
		if _, exists := dependencies[forbidden]; exists {
			t.Fatalf("semanticruntime production dependency graph contains forbidden package %s", forbidden)
		}
	}
}

func TestOnlyApprovedPackagesImportSemanticruntime(t *testing.T) {
	_, sourceFile, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate semanticruntime package")
	}
	moduleRoot := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	command := exec.Command(
		"go",
		"list",
		"-f",
		`{{.ImportPath}}{{"\t"}}{{join .Imports ","}}`,
		"./...",
	)
	command.Dir = moduleRoot
	output, err := command.Output()
	if err != nil {
		t.Fatalf("go list module imports: %v", err)
	}

	const semanticruntimeImport = "able/interpreter-go/internal/semanticruntime"
	allowed := map[string]bool{
		"able/interpreter-go/internal/semanticabi/cmd/benchmarkadmission": true,
		"able/interpreter-go/internal/semanticabi/cmd/heapreport":         true,
		"able/interpreter-go/internal/semanticabi/cmd/imageprepreport":    true,
		"able/interpreter-go/internal/semanticabi/cmd/semanticrun":        true,
		"able/interpreter-go/internal/semanticabi/gobinding":              true,
		"able/interpreter-go/cmd/able":                                    true,
	}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		fields := strings.SplitN(line, "\t", 2)
		if len(fields) != 2 || strings.HasPrefix(fields[0], semanticruntimeImport) {
			continue
		}
		for _, imported := range strings.Split(fields[1], ",") {
			if imported == semanticruntimeImport && !allowed[fields[0]] {
				t.Fatalf("M1 package is imported by unapproved package %s", fields[0])
			}
		}
	}
}
