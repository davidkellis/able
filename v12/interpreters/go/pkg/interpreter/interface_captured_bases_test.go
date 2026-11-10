package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func TestCapturedBaseConversionBindsArgumentsWithoutVisibleImplementations(t *testing.T) {
	i := New()
	array := func(element string) ast.TypeExpression {
		return ast.NewGenericTypeExpression(ast.Ty("Array"), []ast.TypeExpression{ast.Ty(element)})
	}
	parent := &runtime.InterfaceDefinitionValue{QualifiedName: "producer.Parent", Node: ast.Iface("Parent", nil, []*ast.GenericParameter{ast.GenericParam("T")}, nil, nil, nil, false)}
	child := &runtime.InterfaceDefinitionValue{QualifiedName: "producer.Child", Node: ast.Iface("Child", nil, []*ast.GenericParameter{ast.GenericParam("U")}, nil, nil, []ast.TypeExpression{ast.NewGenericTypeExpression(ast.Ty("producer.Parent"), []ast.TypeExpression{array("U")})}, false)}
	i.interfaces[parent.QualifiedName] = parent
	i.interfaces[child.QualifiedName] = child
	view := &runtime.InterfaceValue{Interface: child, Underlying: runtime.StringValue{Val: "kept"}, InterfaceArgs: []ast.TypeExpression{ast.Ty("i32")}, Methods: map[string]runtime.Value{"marker": runtime.StringValue{Val: "private"}}}
	for _, test := range []struct {
		name    string
		arg     ast.TypeExpression
		matches bool
	}{
		{"producer.Parent", array("i32"), true},
		{"producer.Parent", array("String"), false},
		{"producer.Parent", ast.Ty("i32"), false},
		{"consumer.Parent", array("i32"), false},
	} {
		if got := i.interfaceMatches(view, test.name, []ast.TypeExpression{test.arg}); got != test.matches {
			t.Fatalf("%s %v: got %v", test.name, test.arg, got)
		}
	}
	converted, err := i.coerceToInterfaceValueForPackage(parent.QualifiedName, view, []ast.TypeExpression{array("i32")}, "consumer")
	if err != nil || converted != view {
		t.Fatalf("captured upcast replaced its dictionary: %v, %v", converted, err)
	}
}
