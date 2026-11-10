package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestResultContextsCheckEveryAlternative(t *testing.T) {
	c := New()
	if _, err := c.CheckModule(ast.NewModule(nil, nil, nil)); err != nil {
		t.Fatal(err)
	}
	integer := IntegerType{Suffix: "i32"}
	text := PrimitiveType{Kind: PrimitiveString}
	errorType := StructType{StructName: "FutureError"}
	named := UnionType{UnionName: "Reply", TypeParams: []GenericParamSpec{{Name: "T"}}, Variants: []Type{TypeParameterType{ParameterName: "T"}, errorType}}
	result := func(success Type) Type {
		return AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{success}}
	}
	for _, test := range []struct {
		name             string
		actual, expected Type
		want             bool
	}{
		{"future value", UnionLiteralType{Members: []Type{integer, errorType}}, result(integer), true},
		{"generic named union", AppliedType{Base: named, Arguments: []Type{integer}}, result(integer), true},
		{"wrong named success", AppliedType{Base: named, Arguments: []Type{text}}, result(integer), false},
		{"named union", UnionType{UnionName: "PlainReply", Variants: []Type{integer, errorType}}, result(integer), true},
		{"concrete error", errorType, result(integer), true},
		{"wrong success", UnionLiteralType{Members: []Type{text, errorType}}, result(integer), false},
		{"all alternatives", UnionLiteralType{Members: []Type{integer, text, errorType}}, result(integer), false},
		{"nullable success", NullableType{Inner: integer}, result(NullableType{Inner: integer}), true},
		{"unhandled nil", NullableType{Inner: integer}, result(integer), false},
		{"result remains fallible", result(integer), integer, false},
		{"array invariance", ArrayType{Element: integer}, ArrayType{Element: result(integer)}, false},
		{"callable invariance", FunctionType{Params: []Type{integer}, Return: integer}, FunctionType{Params: []Type{result(integer)}, Return: integer}, false},
		{"name is not a proof", StructType{StructName: "UnimplementedError"}, result(integer), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := c.typeAssignableInExpectedContext(test.actual, test.expected); got != test.want {
				t.Fatalf("%s to %s: got %v, want %v", typeName(test.actual), typeName(test.expected), got, test.want)
			}
		})
	}
}

func TestFutureValueInResultArgumentAndReturnContexts(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		value := ast.CallExpr(ast.Member(ast.Spawn(ast.Int(7)), "value"))
		var returned ast.Statement = value
		if explicit {
			returned = ast.Ret(value)
		}
		_, diagnostics := checkLocalLambdaModule(t,
			ast.Fn("accept", []*ast.FunctionParameter{ast.Param("value", ast.Result(ast.Ty("i32")))}, []ast.Statement{ast.Bool(true)}, ast.Ty("bool"), nil, nil, false, false),
			ast.Call("accept", ast.CallExpr(ast.Member(ast.Spawn(ast.Int(7)), "value"))),
			ast.Fn("relay", nil, []ast.Statement{returned}, ast.Result(ast.Ty("i32")), nil, nil, false, false),
		)
		if len(diagnostics) != 0 {
			t.Fatalf("explicit=%v: %v", explicit, diagnostics)
		}
	}
}

func TestResultArgumentRejectsIncompatibleFutureSuccess(t *testing.T) {
	_, diagnostics := checkLocalLambdaModule(t,
		ast.Fn("accept", []*ast.FunctionParameter{ast.Param("value", ast.Result(ast.Ty("i32")))}, []ast.Statement{ast.Bool(true)}, ast.Ty("bool"), nil, nil, false, false),
		ast.Call("accept", ast.CallExpr(ast.Member(ast.Spawn(ast.Str("wrong")), "value"))),
	)
	for _, diagnostic := range diagnostics {
		if strings.Contains(diagnostic.Message, "argument 1") && strings.Contains(diagnostic.Message, "String") {
			return
		}
	}
	t.Fatalf("missing incompatible success diagnostic: %v", diagnostics)
}

func TestResultReturnRequiresErrorImplementation(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		value := ast.StructLit(nil, false, "UnimplementedError", nil, nil)
		var returned ast.Statement = value
		if explicit {
			returned = ast.Ret(value)
		}
		_, diagnostics := checkLocalLambdaModule(t,
			ast.StructDef("UnimplementedError", nil, ast.StructKindNamed, nil, nil, false),
			ast.Fn("bad", nil, []ast.Statement{returned}, ast.Result(ast.Ty("i32")), nil, nil, false, false),
		)
		found := false
		for _, diagnostic := range diagnostics {
			found = found || strings.Contains(diagnostic.Message, "UnimplementedError")
		}
		if !found {
			t.Fatalf("explicit=%v: missing invalid Result return diagnostic: %v", explicit, diagnostics)
		}
	}
}
