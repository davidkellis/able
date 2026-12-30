package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

// A bare `return` where void is one of the possible results names the form to
// write; where it is not, the message has no such advice.
func TestBareReturnHint(t *testing.T) {
	for _, test := range []struct {
		result ast.TypeExpression
		hint   bool
	}{{ast.Result(ast.Ty("void")), true}, {ast.Ty("i64"), false}} {
		module := ast.NewModule([]ast.Statement{
			ast.Fn("run", nil, []ast.Statement{ast.Ret(nil)}, test.result, nil, nil, false, false),
		}, nil, nil)
		diags, err := New().CheckModule(module)
		if err != nil {
			t.Fatal(err)
		}
		if len(diags) != 1 || strings.HasSuffix(diags[0].Message, "write `return void`") != test.hint {
			t.Errorf("result %T: %v", test.result, diags)
		}
	}
}
