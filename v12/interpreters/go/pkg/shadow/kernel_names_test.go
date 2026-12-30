package shadow

import (
	"os"
	"path/filepath"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

// kernelDeclarations are the kernel's public types by name.
func kernelDeclarations(t *testing.T) map[string]ast.Statement {
	t.Helper()
	files, err := filepath.Glob("../../../../kernel/src/*.able")
	if err != nil || len(files) == 0 {
		t.Fatalf("kernel sources not found: %v", err)
	}
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	declared := map[string]ast.Statement{}
	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		module, err := p.ParseModule(source)
		if err != nil {
			t.Fatal(err)
		}
		for _, stmt := range module.Body {
			if id := typeDeclaration(stmt); id != nil && !isPrivate(stmt) {
				declared[id.Name] = stmt
			}
		}
	}
	return declared
}

func isPrivate(stmt ast.Statement) bool {
	switch def := stmt.(type) {
	case *ast.StructDefinition:
		return def.IsPrivate
	case *ast.UnionDefinition:
		return def.IsPrivate
	case *ast.InterfaceDefinition:
		return def.IsPrivate
	case *ast.TypeAliasDefinition:
		return def.IsPrivate
	}
	return false
}

func TestKernelTypesMatchTheKernel(t *testing.T) {
	declared := kernelDeclarations(t)
	for name := range declared {
		if !kernelTypes[name] {
			t.Errorf("kernel type %s is missing from kernelTypes", name)
		}
	}
	for name := range kernelTypes {
		if declared[name] == nil {
			t.Errorf("%s is not a kernel type", name)
		}
	}
}

func TestProtocolsMatchTheKernel(t *testing.T) {
	for name, stmt := range kernelDeclarations(t) {
		def, ok := stmt.(*ast.InterfaceDefinition)
		if !ok {
			continue
		}
		if _, known := protocols[name]; !known {
			t.Errorf("kernel interface %s is missing from protocols", name)
			continue
		}
		listed := true
		for _, signature := range def.Signatures {
			if _, ok := protocols[name].methods[signature.Name.Name]; !ok && signature.DefaultImpl == nil {
				listed = false
			}
		}
		if !repeatsProtocol(def) || !listed {
			t.Errorf("protocol %s differs from the kernel's declaration", name)
		}
	}
}
