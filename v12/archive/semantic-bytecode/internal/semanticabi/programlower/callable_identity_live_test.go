package programlower

import (
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

func TestProgramOverloadsLowerToExactNumericFunctionIDs(t *testing.T) {
	topOne := identityTestFunction("choose", "i32", 1)
	topTwo := identityTestFunction("choose", "String", 2)
	methodOne := identityTestFunction("select_value", "i32", 3)
	methodTwo := ast.Fn(
		"select_value",
		[]*ast.FunctionParameter{
			ast.Param("first", ast.Ty("i32")),
			ast.Param("second", ast.Ty("i32")),
		},
		[]ast.Statement{ast.Int(4)}, ast.Ty("i32"), nil, nil, false, false,
	)
	calls := []*ast.FunctionCall{
		ast.Call("choose", ast.Int(7)),
		ast.Call("choose", ast.Str("seven")),
		ast.CallExpr(ast.Member(ast.ID("Selector"), "select_value"), ast.Int(7)),
		ast.CallExpr(ast.Member(ast.ID("Selector"), "select_value"), ast.Int(7), ast.Int(8)),
	}
	main := ast.Fn(
		"main", nil,
		[]ast.Statement{calls[0], calls[1], calls[2], calls[3]},
		ast.Ty("i32"), nil, nil, false, false,
	)
	module := ast.NewModule([]ast.Statement{
		topOne,
		topTwo,
		ast.StructDef("Selector", nil, ast.StructKindNamed, nil, nil, false),
		ast.Methods(ast.Ty("Selector"), []*ast.FunctionDefinition{methodOne, methodTwo}, nil, nil),
		main,
	}, nil, ast.Pkg([]interface{}{"callable_identity_live"}, false))
	loadedModule := &driver.Module{Package: "callable_identity_live", AST: module}
	loaded := &driver.Program{Entry: loadedModule, Modules: []*driver.Module{loadedModule}}
	checked, err := CheckProgram(loaded)
	if err != nil {
		t.Fatal(err)
	}
	if diagnostics := checked.Result().Diagnostics; len(diagnostics) != 0 {
		t.Fatalf("typecheck diagnostics = %+v", diagnostics)
	}
	wantDefinitions := []*ast.FunctionDefinition{topOne, topTwo, methodOne, methodTwo}
	for index, call := range calls {
		if got := checked.Result().Calls[loadedModule.Package][call]; got != wantDefinitions[index] {
			t.Fatalf("call %d selected %p, want %p", index, got, wantDefinitions[index])
		}
	}
	program, coverage, err := checked.Lower(".", 9_301, Options{})
	if err != nil {
		t.Fatalf("lower overload program: %v; coverage=%+v", err, coverage)
	}
	if !coverage.Complete() || len(program.Functions) != 5 {
		t.Fatalf("coverage=%+v functions=%d", coverage, len(program.Functions))
	}
	mainID := uint32(4)
	gotTargets := make([]uint32, 0, len(calls))
	gotKinds := make([]semanticabi.CallTargetKind, 0, len(calls))
	for _, call := range program.Calls {
		if call.Caller == mainID && call.TargetFunction != semanticabi.NoIndex {
			gotTargets = append(gotTargets, call.TargetFunction)
			gotKinds = append(gotKinds, call.Kind)
		}
	}
	wantTargets := []uint32{0, 1, 2, 3}
	if len(gotTargets) != len(wantTargets) {
		t.Fatalf("main numeric targets = %v, want %v", gotTargets, wantTargets)
	}
	for index := range wantTargets {
		if gotTargets[index] != wantTargets[index] {
			t.Fatalf("main numeric targets = %v, want %v", gotTargets, wantTargets)
		}
	}
	if gotKinds[0] != semanticabi.CallTargetLocal ||
		gotKinds[1] != semanticabi.CallTargetLocal ||
		gotKinds[2] != semanticabi.CallTargetMember ||
		gotKinds[3] != semanticabi.CallTargetMember {
		t.Fatalf("main call kinds = %v", gotKinds)
	}
	closure, err := AuditProgramClosure(loaded, program)
	if err != nil || !closure.Complete() || closure.ExpectedFunctions != 5 {
		t.Fatalf("closure=%+v err=%v", closure, err)
	}
	assertProgramRoundTrip(t, program)
}

func TestOverloadTargetsFailClosedWhenSelectionIsMissingOrForeign(t *testing.T) {
	number := identityTestFunction("choose", "i32", 1)
	text := identityTestFunction("choose", "String", 2)
	call := ast.Call("choose", ast.Str("selected"))
	module := ast.NewModule([]ast.Statement{
		number,
		text,
		ast.Fn("main", nil, []ast.Statement{call}, ast.Ty("i32"), nil, nil, false, false),
	}, nil, ast.Pkg([]interface{}{"fail_closed_overloads"}, false))
	loadedModule := &driver.Module{Package: "fail_closed_overloads", AST: module}
	loaded := &driver.Program{Entry: loadedModule, Modules: []*driver.Module{loadedModule}}
	checked, err := CheckProgram(loaded)
	if err != nil || len(checked.Result().Diagnostics) != 0 {
		t.Fatalf("check overload program: err=%v diagnostics=%v", err, checked.Result().Diagnostics)
	}
	if target := checked.check.Calls[loadedModule.Package][call]; target != text {
		t.Fatalf("checked target = %p, want %p", target, text)
	}

	delete(checked.check.Calls[loadedModule.Package], call)
	program, _, err := checked.Lower(".", 9_303, Options{})
	if err != nil {
		t.Fatalf("missing selection should freeze a preflight rejection: %v", err)
	}
	if err := semanticabi.PreflightProgram(program, nil); err == nil ||
		!strings.Contains(err.Error(), "unsupported program features") {
		t.Fatalf("missing selection preflight error = %v", err)
	}

	foreign := identityTestFunction("choose", "String", 3)
	checked.check.Calls[loadedModule.Package][call] = foreign
	if _, _, err := checked.Lower(".", 9_304, Options{}); err == nil ||
		!strings.Contains(err.Error(), "call target choose is not catalogued") {
		t.Fatalf("foreign selection error = %v", err)
	}
}

func TestImportedOverloadLowersToExactNumericFunctionID(t *testing.T) {
	number := identityTestFunction("choose", "i32", 1)
	text := identityTestFunction("choose", "String", 2)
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
	loaded := &driver.Program{Entry: application, Modules: []*driver.Module{library, application}}
	checked, err := CheckProgram(loaded)
	if err != nil || len(checked.Result().Diagnostics) != 0 {
		t.Fatalf("check imported overloads: err=%v diagnostics=%v", err, checked.Result().Diagnostics)
	}
	if target := checked.Result().Calls[application.Package][call]; target != text {
		t.Fatalf("imported callable selection = %p, want %p", target, text)
	}
	program, coverage, err := checked.Lower(".", 9_302, Options{})
	if err != nil || !coverage.Complete() {
		t.Fatalf("lower imported overloads: err=%v coverage=%+v", err, coverage)
	}
	mainID := uint32(2)
	found := false
	for _, record := range program.Calls {
		if record.Caller == mainID && record.TargetFunction == 1 {
			if record.Kind != semanticabi.CallTargetImported {
				t.Fatalf("imported overload call kind = %d", record.Kind)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("imported overload call did not target function ID 1")
	}
	assertProgramRoundTrip(t, program)
}

func identityTestFunction(name, parameterType string, result int64) *ast.FunctionDefinition {
	return ast.Fn(
		name,
		[]*ast.FunctionParameter{ast.Param("value", ast.Ty(parameterType))},
		[]ast.Statement{ast.Int(result)}, ast.Ty("i32"), nil, nil, false, false,
	)
}
