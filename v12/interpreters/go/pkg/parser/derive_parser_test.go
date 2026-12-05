package parser

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestParseDerivedImplementations(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	module, err := p.ParseModule([]byte("derive Eq, Hash for Box T where T: Eq + Hash\nCopy = private derive Clone for Box T"))
	if err != nil {
		t.Fatal(err)
	}
	if len(module.Body) != 3 {
		t.Fatalf("expected three implementations, got %d", len(module.Body))
	}
	for index, name := range []string{"Eq", "Hash", "Clone"} {
		declaration, ok := module.Body[index].(*ast.ImplementationDefinition)
		if !ok || !declaration.Derived || declaration.InterfaceName.Name != name || len(declaration.Definitions) != 0 {
			t.Fatalf("unexpected derive declaration %#v", module.Body[index])
		}
		if index < 2 && (declaration.ImplName != nil || len(declaration.WhereClause) != 1) {
			t.Fatalf("unexpected unnamed derive header %#v", declaration)
		}
		if index == 2 && (declaration.ImplName == nil || declaration.ImplName.Name != "Copy" || !declaration.IsPrivate) {
			t.Fatalf("unexpected named derive header %#v", declaration)
		}
	}
	if _, err := p.ParseModule([]byte("Bad = derive Eq, Hash for Box")); err == nil || !strings.Contains(err.Error(), "a named derive must list exactly one interface") {
		t.Fatalf("expected named multi-interface derive error, got %v", err)
	}
}
