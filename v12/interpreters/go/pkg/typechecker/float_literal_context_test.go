package typechecker

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestFloatContextAdoptsLiteralBeforeNegationThroughOutcomes(t *testing.T) {
	for name, annotation := range map[string]ast.TypeExpression{
		"direct":        ast.Ty("f32"),
		"optional":      ast.Nullable(ast.Ty("f32")),
		"nested_result": ast.Result(ast.Nullable(ast.Ty("f32"))),
	} {
		t.Run(name, func(t *testing.T) {
			literal := ast.Int(0)
			negative := ast.Un("-", literal)
			fn := ast.Fn("negative_zero", nil, []ast.Statement{ast.Ret(negative)}, annotation, nil, nil, false, false)
			checker := New()
			diags, err := checker.CheckModule(ast.NewModule([]ast.Statement{ast.Iface("Error", nil, nil, nil, nil, nil, false), fn}, nil, nil))
			if err != nil || len(diags) != 0 {
				t.Fatalf("context rejected: %v, %v", err, diags)
			}
			for _, node := range []ast.Node{literal, negative} {
				typ, ok := checker.infer[node].(FloatType)
				if !ok || typ.Suffix != "f32" {
					t.Fatalf("%T did not adopt f32: %v", node, checker.infer[node])
				}
			}
		})
	}
}

func TestExpectedGenericFloatReturnKeepsLiteralCarrier(t *testing.T) {
	literal := ast.Int(16777217)
	call := ast.Call("identity", literal)
	assignment := ast.Assign(ast.TypedP(ast.ID("value"), ast.Ty("f32")), call)
	checker := New()
	diags, err := checker.CheckModule(ast.NewModule([]ast.Statement{genericIdentityDefinition(), assignment}, nil, nil))
	if err != nil || len(diags) != 0 {
		t.Fatalf("generic float context rejected: %v, %v", err, diags)
	}
	for _, node := range []ast.Node{literal, call} {
		typ, ok := checker.infer[node].(FloatType)
		if !ok || typ.Suffix != "f32" {
			t.Fatalf("%T lost f32 context: %v", node, checker.infer[node])
		}
	}
}
