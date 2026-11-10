package typechecker

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestExplicitMapComponentTypesAndRejections(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value ast.Expression
		args  []ast.TypeExpression
		valid bool
	}{
		{"narrow literal", ast.Int(255), []ast.TypeExpression{ast.Ty("String"), ast.Ty("u8")}, true},
		{"out of range", ast.Int(256), []ast.TypeExpression{ast.Ty("String"), ast.Ty("u8")}, false},
		{"wrong payload", ast.Str("bad"), []ast.TypeExpression{ast.Ty("String"), ast.Ty("u8")}, false},
		{"wrong arity", ast.Int(1), []ast.TypeExpression{ast.Ty("String")}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lit := ast.MapLit([]ast.MapLiteralElement{ast.MapEntry(ast.Str("key"), tc.value)}, tc.args...)
			checker := New()
			diags, err := checker.CheckModule(ast.Mod([]ast.Statement{lit}, nil, nil))
			if err != nil || (len(diags) == 0) != tc.valid {
				t.Fatalf("explicit map validation: %v, %v", diags, err)
			}
			if tc.valid {
				inferred, _ := checker.infer.get(lit)
				typ := inferred.(StructInstanceType)
				if typ.TypeArgs[1].(IntegerType).Suffix != "u8" {
					t.Fatalf("lost explicit map type: %#v", typ)
				}
			}
		})
	}
}

func TestEmptyExplicitMapRequiresHashAndEq(t *testing.T) {
	checker := New()
	literal := ast.MapLit(nil, ast.Ty("f64"), ast.Ty("i64"))
	diags, err := checker.CheckModule(ast.Mod([]ast.Statement{literal}, nil, nil))
	if err != nil || len(diags) != 2 {
		t.Fatalf("empty map key capabilities: %v, %v", diags, err)
	}
}
