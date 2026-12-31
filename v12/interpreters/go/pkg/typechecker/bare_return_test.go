package typechecker

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

// A bare `return` returns void, where void is one of the possible results.
func TestBareReturn(t *testing.T) {
	for _, test := range []struct {
		result ast.TypeExpression
		wrong  int
	}{{ast.Ty("void"), 0}, {ast.Result(ast.Ty("void")), 0}, {ast.Nullable(ast.Ty("void")), 0}, {ast.Ty("i64"), 1}, {ast.Result(ast.Ty("i64")), 1}, {ast.Nullable(ast.Ty("i64")), 1}} {
		module := ast.NewModule([]ast.Statement{
			ast.Fn("run", nil, []ast.Statement{ast.Ret(nil)}, test.result, nil, nil, false, false),
		}, nil, nil)
		diags, err := New().CheckModule(module)
		if err != nil {
			t.Fatal(err)
		}
		if len(diags) != test.wrong {
			t.Errorf("result %T: %v", test.result, diags)
		}
	}
}
