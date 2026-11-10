package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

func TestProgramCheckerExportsTypedAndDestructuredModuleBindings(t *testing.T) {
	signature := ast.FnType([]ast.TypeExpression{ast.Ty("i32")}, ast.Ty("String"))
	dep := ast.Mod([]ast.Statement{
		contextualChoice("i32", false, ast.Ty("String"), ast.Str("number")),
		contextualChoice("String", false, ast.Ty("String"), ast.Str("text")),
		ast.Assign(ast.TypedP(ast.ID("callback"), signature), ast.ID("choose")),
		ast.Assign(ast.ArrP([]ast.Pattern{ast.ID("first"), ast.ID("second")}, nil), ast.Arr(ast.Int(1), ast.Int(2))),
		ast.Fn("local", nil, []ast.Statement{ast.Assign(ast.ID("hidden_local"), ast.Int(3))}, ast.Ty("void"), nil, nil, false, false),
	}, nil, ast.Pkg([]interface{}{"dep"}, false))
	app := ast.Mod([]ast.Statement{
		ast.Fn("provide", nil, []ast.Statement{ast.Member(ast.ID("lib"), ast.ID("choose"))}, signature, nil, nil, false, false),
		ast.CallExpr(ast.Member(ast.ID("lib"), ast.ID("callback")), ast.Int(1)),
		ast.Member(ast.ID("lib"), ast.ID("first")), ast.ID("second"),
	}, []*ast.ImportStatement{ast.Imp([]interface{}{"dep"}, false, nil, "lib"),
		ast.Imp([]interface{}{"dep"}, false, []*ast.ImportSelector{ast.ImpSel("second", nil)}, nil)}, ast.Pkg([]interface{}{"app"}, false))
	library := annotatedModule("dep", dep, "dep.able", nil)
	application := annotatedModule("app", app, "app.able", []string{"dep"})
	result, err := NewProgramChecker().Check(&driver.Program{Modules: []*driver.Module{library, application}, Entry: application})
	if err != nil || len(result.Diagnostics) != 0 {
		t.Fatalf("check module values: err=%v diagnostics=%v", err, result.Diagnostics)
	}
	summary := result.Packages["dep"]
	for _, name := range []string{"callback", "first", "second"} {
		if _, ok := summary.Symbols[name]; !ok {
			t.Errorf("missing public module binding %q", name)
		}
	}
	if _, ok := summary.Symbols["hidden_local"]; ok {
		t.Fatal("function-local binding leaked into package exports")
	}
}

func TestProgramCheckerMixedOverloadVisibility(t *testing.T) {
	for _, privateFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "public_first", true: "private_first"}[privateFirst], func(t *testing.T) {
			public := contextualChoice("i32", false, ast.Ty("String"), ast.Str("public"))
			private := contextualChoice("bool", false, ast.Ty("String"), ast.Str("private"))
			private.IsPrivate = true
			definitions := []ast.Statement{public, private}
			if privateFirst {
				definitions = []ast.Statement{private, public}
			}
			library := annotatedModule("dep", ast.Mod(definitions, nil, ast.Pkg([]interface{}{"dep"}, false)), "dep.able", nil)
			app := ast.Mod([]ast.Statement{
				ast.CallExpr(ast.Member(ast.ID("lib"), ast.ID("choose")), ast.Int(1)),
				ast.CallExpr(ast.Member(ast.ID("lib"), ast.ID("choose")), ast.Bool(true)),
			}, []*ast.ImportStatement{ast.Imp([]interface{}{"dep"}, false, nil, "lib")}, ast.Pkg([]interface{}{"app"}, false))
			application := annotatedModule("app", app, "app.able", []string{"dep"})
			result, err := NewProgramChecker().Check(&driver.Program{Modules: []*driver.Module{library, application}, Entry: application})
			if err != nil || len(result.Diagnostics) != 1 {
				t.Fatalf("want only private overload rejection: err=%v diagnostics=%v", err, result.Diagnostics)
			}
			if !strings.Contains(result.Diagnostics[0].Diagnostic.Message, "argument 1") {
				t.Fatalf("unexpected diagnostic: %v", result.Diagnostics)
			}
		})
	}
}
