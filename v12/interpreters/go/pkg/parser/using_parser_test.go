package parser

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestParseImplementationSelection(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte(`using geo.ByX
fn report(items: Array Point) {
  sort(items) using geo.ByY, ByHash
  using LocalEq
  items.map { item => item.x } using ByX
  (parse(items) using Strict)!
}
`))
	if err != nil {
		t.Fatal(err)
	}
	fileUsing, ok := module.Body[0].(*ast.UsingDeclaration)
	if !ok || len(fileUsing.Implementations) != 1 || fileUsing.Implementations[0].Name != "geo.ByX" {
		t.Fatalf("unexpected file declaration %#v", module.Body[0])
	}
	statements := module.Body[1].(*ast.FunctionDefinition).Body.Body
	ordinary := statements[0].(*ast.FunctionCall)
	if len(ordinary.Using) != 2 || ordinary.Using[0].Name != "geo.ByY" || ordinary.Using[1].Name != "ByHash" {
		t.Fatalf("unexpected references in call %#v", ordinary.Using)
	}
	blockUsing := statements[1].(*ast.UsingDeclaration)
	if blockUsing.Implementations[0].Name != "LocalEq" {
		t.Fatalf("unexpected block declaration %#v", blockUsing)
	}
	trailing := statements[2].(*ast.FunctionCall)
	if !trailing.IsTrailingLambda || len(trailing.Using) != 1 || trailing.Using[0].Name != "ByX" {
		t.Fatalf("unexpected trailing lambda call %#v", trailing)
	}
	if _, err := p.ParseModule([]byte("items using ByX")); err == nil || !strings.Contains(err.Error(), "a using clause must follow a call") {
		t.Fatalf("expected a using clause on a non-call to fail, got %v", err)
	}
}
