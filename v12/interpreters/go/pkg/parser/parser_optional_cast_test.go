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
