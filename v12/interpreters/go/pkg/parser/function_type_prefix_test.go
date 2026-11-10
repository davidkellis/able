package parser

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestParseFnKeywordParameterLists(t *testing.T) {
	i64 := ast.Ty("i64")
	callback := ast.NewFunctionTypeExpression([]ast.TypeExpression{i64}, i64)
	for _, tc := range []struct {
		name, annotation string
		params           []ast.TypeExpression
	}{
		{"empty", "fn() -> i64", []ast.TypeExpression{}},
		{"pair", "fn(i64, String) -> i64", []ast.TypeExpression{i64, ast.Ty("String")}},
		{"nested", "fn(i64, fn(i64) -> i64) -> i64", []ast.TypeExpression{i64, callback}},
		{"nullable", "fn(?i64, !(fn(i64) -> i64)) -> i64", []ast.TypeExpression{ast.Nullable(i64), ast.Result(callback)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte("fn register(handler: " + tc.annotation + ") {}"))
			if err != nil {
				t.Fatal(err)
			}
			function := module.Body[0].(*ast.FunctionDefinition)
			expected := ast.NewFunctionTypeExpression(tc.params, i64)
			assertModulesEqual(t, expected, function.Params[0].ParamType)
		})
	}
}
