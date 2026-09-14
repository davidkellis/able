package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

func TestCallableSelectionsPreserveTopLevelOverloadDeclarations(t *testing.T) {
	number := ast.Fn(
		"choose",
		[]*ast.FunctionParameter{ast.Param("value", ast.Ty("i32"))},
		[]ast.Statement{ast.Int(1)}, ast.Ty("i32"), nil, nil, false, false,
	)
	text := ast.Fn(
		"choose",
		[]*ast.FunctionParameter{ast.Param("value", ast.Ty("String"))},
		[]ast.Statement{ast.Int(2)}, ast.Ty("i32"), nil, nil, false, false,
	)
	numberCall := ast.Call("choose", ast.Int(7))
	textCall := ast.Call("choose", ast.Str("seven"))
	checker := New()
	diagnostics, err := checker.CheckModule(ast.NewModule(
		[]ast.Statement{number, text, numberCall, textCall}, nil, nil,
	))
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("check overloads: err=%v diagnostics=%v", err, diagnostics)
	}
	selections := checker.CallableSelections()
	if selections[numberCall] != number || selections[textCall] != text {
		t.Fatalf("callable selections = number:%p text:%p, want %p and %p",
			selections[numberCall], selections[textCall], number, text)
	}
}

func TestProgramCallableSelectionsCrossImportedOverloadBoundary(t *testing.T) {
	number := ast.Fn(
		"choose",
		[]*ast.FunctionParameter{ast.Param("value", ast.Ty("i32"))},
		[]ast.Statement{ast.Int(1)}, ast.Ty("i32"), nil, nil, false, false,
	)
	text := ast.Fn(
		"choose",
		[]*ast.FunctionParameter{ast.Param("value", ast.Ty("String"))},
		[]ast.Statement{ast.Int(2)}, ast.Ty("i32"), nil, nil, false, false,
	)
	libraryAST := ast.NewModule(
		[]ast.Statement{number, text}, nil, ast.Pkg([]interface{}{"choice_library"}, false),
	)
	call := ast.Call("choose", ast.Str("imported"))
	applicationAST := ast.NewModule(
		[]ast.Statement{ast.Fn(
			"main", nil, []ast.Statement{call}, ast.Ty("i32"), nil, nil, false, false,
		)},
		[]*ast.ImportStatement{ast.Imp([]interface{}{"choice_library"}, true, nil, nil)},
		ast.Pkg([]interface{}{"choice_application"}, false),
	)
	library := &driver.Module{Package: "choice_library", AST: libraryAST}
	application := &driver.Module{Package: "choice_application", AST: applicationAST}
	result, err := NewProgramChecker().Check(&driver.Program{
		Entry: application, Modules: []*driver.Module{library, application},
	})
	if err != nil || len(result.Diagnostics) != 0 {
		t.Fatalf("check imported overloads: err=%v diagnostics=%v", err, result.Diagnostics)
	}
	if target := result.Calls[application.Package][call]; target != text {
		t.Fatalf("imported callable selection = %p, want %p", target, text)
	}
}

func TestCallableSelectionsPreserveInherentOverloadDeclarations(t *testing.T) {
	one := ast.Fn(
		"select_value",
		[]*ast.FunctionParameter{ast.Param("value", ast.Ty("i32"))},
		[]ast.Statement{ast.Int(1)}, ast.Ty("i32"), nil, nil, false, false,
	)
	two := ast.Fn(
		"select_value",
		[]*ast.FunctionParameter{
			ast.Param("first", ast.Ty("i32")),
			ast.Param("second", ast.Ty("i32")),
		},
		[]ast.Statement{ast.Int(2)}, ast.Ty("i32"), nil, nil, false, false,
	)
	oneCall := ast.CallExpr(ast.Member(ast.ID("Selector"), "select_value"), ast.Int(7))
	twoCall := ast.CallExpr(
		ast.Member(ast.ID("Selector"), "select_value"), ast.Int(7), ast.Int(8),
	)
	module := ast.NewModule([]ast.Statement{
		ast.StructDef("Selector", nil, ast.StructKindNamed, nil, nil, false),
		ast.Methods(ast.Ty("Selector"), []*ast.FunctionDefinition{one, two}, nil, nil),
		oneCall,
		twoCall,
	}, nil, nil)
	checker := New()
	diagnostics, err := checker.CheckModule(module)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("check inherent overloads: err=%v diagnostics=%v", err, diagnostics)
	}
	selections := checker.CallableSelections()
	if selections[oneCall] != one || selections[twoCall] != two {
		t.Fatalf("callable selections = one:%p two:%p, want %p and %p",
			selections[oneCall], selections[twoCall], one, two)
	}
	for _, call := range []*ast.FunctionCall{oneCall, twoCall} {
		member := call.Callee.(*ast.MemberAccessExpression)
		selection := checker.MethodSelections()[member]
		if len(selection.Overloads) != 2 {
			t.Fatalf("member overload census = %d, want 2", len(selection.Overloads))
		}
	}
}

func TestAmbiguousOverloadDoesNotFreezeCallableSelection(t *testing.T) {
	left := ast.Fn(
		"collide",
		[]*ast.FunctionParameter{ast.Param("value", ast.UnionT(ast.Ty("String"), ast.Ty("i32")))},
		[]ast.Statement{ast.Int(1)}, ast.Ty("i32"), nil, nil, false, false,
	)
	right := ast.Fn(
		"collide",
		[]*ast.FunctionParameter{ast.Param("value", ast.UnionT(ast.Ty("String"), ast.Ty("bool")))},
		[]ast.Statement{ast.Int(2)}, ast.Ty("i32"), nil, nil, false, false,
	)
	call := ast.Call("collide", ast.Str("ambiguous"))
	checker := New()
	diagnostics, err := checker.CheckModule(ast.NewModule(
		[]ast.Statement{left, right, call}, nil, nil,
	))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, diagnostic := range diagnostics {
		found = found || strings.Contains(diagnostic.Message, "ambiguous overload")
	}
	if !found {
		t.Fatalf("diagnostics = %v, want ambiguous overload", diagnostics)
	}
	if target := checker.CallableSelections()[call]; target != nil {
		t.Fatalf("ambiguous call froze target %p", target)
	}
}
