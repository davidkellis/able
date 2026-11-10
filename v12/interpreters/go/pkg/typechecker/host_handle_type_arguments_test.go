package typechecker

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestExplicitGenericArgumentsKeepOpaquePrimitiveIdentity(t *testing.T) {
	for _, kind := range []PrimitiveKind{PrimitiveIoHandle, PrimitiveProcHandle} {
		t.Run(string(kind), func(t *testing.T) {
			checker := New()
			call := ast.Call("identity", ast.ID("handle"))
			call.TypeArguments = []ast.TypeExpression{ast.Ty(string(kind))}
			probe := ast.Fn("probe", []*ast.FunctionParameter{ast.Param("handle", ast.Ty(string(kind)))}, []ast.Statement{call}, ast.Ty(string(kind)), nil, nil, false, false)
			module := ast.NewModule([]ast.Statement{genericIdentityDefinition(), probe}, nil, nil)
			diagnostics, err := checker.CheckModule(module)
			if err != nil || len(diagnostics) != 0 {
				t.Fatalf("opaque type argument: %v, %v", err, diagnostics)
			}
			actual, ok := checker.infer[call].(PrimitiveType)
			if !ok || actual.Kind != kind {
				t.Fatalf("opaque primitive became %T (%v)", checker.infer[call], checker.infer[call])
			}
		})
	}
}
