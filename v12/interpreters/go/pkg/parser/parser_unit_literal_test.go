package parser

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestUnitLiteralUsesCanonicalUnitNodes(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte("fn main(){value:=void;value match {case void=>true,case _=>false}}"))
	if err != nil {
		t.Fatal(err)
	}
	body := module.Body[0].(*ast.FunctionDefinition).Body.Body
	decl := body[0].(*ast.AssignmentExpression)
	unit, ok := decl.Right.(*ast.BlockExpression)
	if !ok || len(unit.Body) != 0 {
		t.Fatalf("unit AST is %#v", decl.Right)
	}
	if unit.Span().Start.Line != 1 {
		t.Fatal("unit source span was lost")
	}
	match := body[1].(*ast.MatchExpression)
	pattern, ok := match.Clauses[0].Pattern.(*ast.TypedPattern)
	if !ok {
		t.Fatalf("unit pattern is %#v", match.Clauses[0].Pattern)
	}
	if _, ok := pattern.Pattern.(*ast.WildcardPattern); !ok {
		t.Fatalf("unit pattern binds a name: %#v", pattern)
	}
	annotation, ok := pattern.TypeAnnotation.(*ast.SimpleTypeExpression)
	if !ok || annotation.Name.Name != "void" {
		t.Fatalf("unit pattern annotation is %#v", pattern.TypeAnnotation)
	}
}
