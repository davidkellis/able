package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestNestedNullableMatchNarrowsOnlyAfterUnguardedCoverage(t *testing.T) {
	for _, guarded := range []bool{false, true} {
		t.Run(map[bool]string{false: "unguarded", true: "guarded"}[guarded], func(t *testing.T) {
			nilClause := ast.Mc(ast.LitP(ast.Nil()), ast.Int(0))
			if guarded {
				nilClause.Guard = ast.Bool(false)
			}
			match := ast.Match(ast.ID("subject"), nilClause,
				ast.Mc(ast.ID("number"), ast.Bin("+", ast.ID("number"), ast.Int(1))))
			fn := ast.Fn("increment", []*ast.FunctionParameter{
				ast.Param("subject", ast.Nullable(ast.Nullable(ast.Ty("i32")))),
			}, []ast.Statement{ast.Ret(match)}, ast.Ty("i32"), nil, nil, false, false)
			checker := New()
			diags, err := checker.CheckModule(ast.NewModule([]ast.Statement{fn}, nil, nil))
			if err != nil {
				t.Fatal(err)
			}
			if !guarded && len(diags) != 0 {
				t.Fatalf("covered nil remained in binding: %v", diags)
			}
			if guarded {
				found := false
				for _, diagnostic := range diags {
					found = found || strings.Contains(diagnostic.Message, "requires a non-nullable operand")
				}
				if !found {
					t.Fatalf("guarded nil was incorrectly excluded: %v", diags)
				}
			}
		})
	}
}
