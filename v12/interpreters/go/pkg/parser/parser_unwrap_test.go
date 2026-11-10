package parser

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

// `x!!` is one postfix unwrap (spec §11.2.3); `(x!)!` stays two propagations.
func TestParseUnwrapSuffix(t *testing.T) {
	source := `fn f(opt: ?i32, res: !Box) -> void {
  a := opt!!
  b := res!!.value
  c := (opt!)!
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
		ast.Assign(ast.ID("a"), ast.Unwrap(ast.ID("opt"))),
		ast.Assign(ast.ID("b"), ast.Member(ast.Unwrap(ast.ID("res")), "value")),
		ast.Assign(ast.ID("c"), ast.Prop(ast.Prop(ast.ID("opt")))),
	)
	fn := ast.NewFunctionDefinition(
		ast.ID("f"),
		[]*ast.FunctionParameter{
			ast.NewFunctionParameter(ast.ID("opt"), ast.Nullable(ast.Ty("i32"))),
			ast.NewFunctionParameter(ast.ID("res"), ast.Result(ast.Ty("Box"))),
		},
		body,
		ast.Ty("void"),
		nil,
		nil,
		false,
		false,
	)
	expected := ast.NewModule([]ast.Statement{fn}, nil, nil)
	expected.Imports = []*ast.ImportStatement{}
	assertModulesEqual(t, expected, mod)
}
