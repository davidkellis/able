package typechecker

import (
	"able/interpreter-go/pkg/ast"
	"testing"
)

func TestQualifiedInterfacePackageNamespaceKinds(t *testing.T) {
	self := TypeParameterType{ParameterName: "Self"}
	count := IntegerType{Suffix: "i64"}
	iface := InterfaceType{InterfaceName: "Feed", Methods: map[string]FunctionType{"feed": {Params: []Type{self, count}, Return: count}}}
	checker := New()
	env := checker.global.Extend()
	env.Define("pkg", PackageType{Package: "values", TypeNamespaces: map[string]bool{"Feed": true}, Symbols: map[string]Type{"Feed": iface, "view": iface}})
	for _, tc := range []struct {
		name  string
		arity int
	}{{"Feed", 2}, {"view", 1}} {
		access := ast.Member(ast.Member(ast.ID("pkg"), tc.name), "feed")
		diags, typ := checker.checkMemberAccess(env, access)
		if len(diags) != 0 {
			t.Fatal(diags)
		}
		fn, ok := typ.(FunctionType)
		if !ok || len(fn.Params) != tc.arity {
			t.Fatalf("%s inferred as %v, expected arity %d", tc.name, typ, tc.arity)
		}
	}
}
