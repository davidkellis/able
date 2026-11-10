package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestImplicitMemberRequiresItsOwnFunctionParameter(t *testing.T) {
	for _, nested := range []bool{false, true} {
		member := ast.ImplicitMember("value")
		body := []ast.Statement{ast.Bin("|>", ast.Int(1), member)}
		inner := ast.Fn("inner", nil, body, ast.Ty("void"), nil, nil, false, false)
		var stmt ast.Statement = inner
		if nested {
			stmt = ast.Fn("outer", []*ast.FunctionParameter{ast.Param("first", ast.Ty("i32"))}, []ast.Statement{inner}, ast.Ty("void"), nil, nil, false, false)
		}
		_, diags := checkLocalLambdaModule(t, stmt)
		found := false
		for _, diag := range diags {
			found = found || diag.Node == member && strings.Contains(diag.Message, "first parameter")
		}
		if !found {
			t.Fatalf("nested=%v: missing lexical implicit-member diagnostic: %v", nested, diags)
		}
	}
}
