package parser

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

// Spec 6.3.5.1: `as?` is an optional cast; `as ?T` is a cast to a nullable type.
func TestParseOptionalCast(t *testing.T) {
	source := `fn casty() {
  text := v as? String
  maybe := v as ?String
  chained := v as? i32 as i64
}
`
	p, err := NewModuleParser()
	if err != nil {
		t.Fatalf("NewModuleParser error: %v", err)
	}
	defer p.Close()
	mod, err := p.ParseModule([]byte(source))
	if err != nil {
		t.Fatalf("ParseModule error: %v", err)
	}
	body := ast.Block(
		ast.Assign(ast.ID("text"), ast.NewOptionalTypeCastExpression(ast.ID("v"), ast.Ty("String"))),
		ast.Assign(ast.ID("maybe"), ast.NewTypeCastExpression(ast.ID("v"), ast.Nullable(ast.Ty("String")))),
		ast.Assign(ast.ID("chained"), ast.NewTypeCastExpression(ast.NewOptionalTypeCastExpression(ast.ID("v"), ast.Ty("i32")), ast.Ty("i64"))),
	)
	expected := ast.NewModule([]ast.Statement{
		ast.NewFunctionDefinition(ast.ID("casty"), nil, body, nil, nil, nil, false, false),
	}, nil, nil)
	expected.Imports = []*ast.ImportStatement{}
	assertModulesEqual(t, expected, mod)
}

// Spec 8.1.2 and 5.4: `match?` sets Optional; a declaration `else` desugars
// to an assignment whose right side checks the pattern first.
func TestParseOptionalMatchAndDeclarationElse(t *testing.T) {
	source := `fn f(p: Array i32) {
  w := p match? { case [] => 0 }
  [a, b] := p else { return }
}
`
	parser, err := NewModuleParser()
	if err != nil {
		t.Fatalf("NewModuleParser error: %v", err)
	}
	defer parser.Close()
	mod, err := parser.ParseModule([]byte(source))
	if err != nil {
		t.Fatalf("ParseModule error: %v", err)
	}
	body := mod.Body[0].(*ast.FunctionDefinition).Body.Body
	match, ok := body[0].(*ast.AssignmentExpression).Right.(*ast.MatchExpression)
	if !ok || !match.Optional {
		t.Fatalf("want an optional match, got %#v", body[0])
	}
	decl := body[1].(*ast.AssignmentExpression)
	checked, ok := decl.Right.(*ast.BlockExpression)
	if !decl.PatternChecked || !ok || len(checked.Body) != 3 {
		t.Fatalf("want a checked declaration, got %#v", decl)
	}
	check, ok := checked.Body[1].(*ast.MatchExpression)
	if !ok || !check.DeclarationElse || len(check.Clauses) != 2 || ast.Node(check.Clauses[0].Pattern) == ast.Node(decl.Left) {
		t.Fatalf("want a declaration-else match with its own pattern copy, got %#v", checked.Body[1])
	}
}
