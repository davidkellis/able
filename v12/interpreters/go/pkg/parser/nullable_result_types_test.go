package parser

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

// `?(!T)` and `!(?T)` are one type (spec 11.2.1), however it is written.
func TestNullableResultTypesHaveOneForm(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte("fn f(a: ?!T, b: !?T, c: ?(!T), d: !(?T), e: ?(!(?T))) -> void {}"))
	if err != nil {
		t.Fatal(err)
	}
	for _, param := range module.Body[0].(*ast.FunctionDefinition).Params {
		result, ok := param.ParamType.(*ast.ResultTypeExpression)
		if !ok {
			t.Errorf("%v: got %T, want a result", param.Name, param.ParamType)
			continue
		}
		optional, ok := result.InnerType.(*ast.NullableTypeExpression)
		if !ok {
			t.Errorf("%v: got a result of %T, want a nullable", param.Name, result.InnerType)
			continue
		}
		if _, ok := optional.InnerType.(*ast.SimpleTypeExpression); !ok {
			t.Errorf("%v: got a nullable of %T, want T", param.Name, optional.InnerType)
		}
	}
}
