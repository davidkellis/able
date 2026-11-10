package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestFunctionBodyDoesNotBecomePlaceholderLambda(t *testing.T) {
	lambda := localIdentityLambda()
	placeholder := ast.NewBinaryExpression("+", ast.NewPlaceholderExpression(nil), ast.Int(1))
	main := ast.Fn("main", nil, []ast.Statement{
		ast.Assign(ast.ID("increment"), placeholder),
		ast.Assign(ast.ID("callback"), lambda),
		ast.Call("apply_i32", ast.ID("callback")),
	}, ast.Ty("void"), nil, nil, false, false)
	checker, diags := checkLocalLambdaModule(t, callableConsumer("apply_i32", "i32"), main)
	if len(diags) != 0 {
		t.Fatalf("function body diagnostics: %v", diags)
	}
	if got := checker.Inference()[lambda]; !exactTypeEquivalent(got, FunctionType{
		Params: []Type{IntegerType{Suffix: "i32"}}, Return: IntegerType{Suffix: "i32"},
	}) {
		t.Fatalf("placeholder swallowed the enclosing body: %#v", got)
	}
	main.Body.Body = append(main.Body.Body, ast.ID("undefined_after_placeholder"))
	_, diags = checkLocalLambdaModule(t, callableConsumer("apply_i32", "i32"), main)
	found := false
	for _, diag := range diags {
		found = found || strings.Contains(diag.Message, "undefined identifier 'undefined_after_placeholder'")
	}
	if !found {
		t.Fatalf("placeholder hid later diagnostics: %v", diags)
	}
}

func TestLambdaBodyKeepsStatementPlaceholderBoundary(t *testing.T) {
	lambda := ast.NewLambdaExpression(nil, ast.NewBlockExpression([]ast.Statement{
		ast.Assign(ast.ID("increment"), ast.NewBinaryExpression("+", ast.NewPlaceholderExpression(nil), ast.Int(1))),
		ast.Int(2),
	}), ast.Ty("i32"), nil, nil, true)
	checker, diags := checkLocalLambdaModule(t, ast.Assign(ast.ID("make"), lambda))
	if len(diags) != 0 {
		t.Fatalf("lambda body diagnostics: %v", diags)
	}
	if got := checker.Inference()[lambda]; !exactTypeEquivalent(got, FunctionType{Return: IntegerType{Suffix: "i32"}}) {
		t.Fatalf("lambda body became a nested callable: %#v", got)
	}
}

func TestPipePlaceholderDoesNotHideEnclosingCallDiagnostic(t *testing.T) {
	pipe := ast.NewBinaryExpression("|>", ast.Int(2),
		ast.NewBinaryExpression("+", ast.NewPlaceholderExpression(nil), ast.Int(1)))
	_, diags := checkLocalLambdaModule(t, ast.Call("undefined_with_pipe", pipe))
	found := false
	for _, diag := range diags {
		found = found || strings.Contains(diag.Message, "undefined identifier 'undefined_with_pipe'")
	}
	if !found {
		t.Fatalf("pipe swallowed enclosing call diagnostics: %v", diags)
	}
}

func TestImplicitMemberAssignmentIsLocationNotPattern(t *testing.T) {
	checker := New()
	env := NewEnvironment(nil)
	target := ast.NewImplicitMemberExpression(ast.ID("value"))
	assignment := ast.AssignOp(ast.AssignmentAssign, target, ast.Int(2))
	if diags := checker.checkStatement(env, assignment); len(diags) != 0 {
		t.Fatalf("implicit location reached pattern binding: %v", diags)
	}
	assignment.Operator = ast.AssignmentDeclare
	diags := checker.checkStatement(env, assignment)
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "cannot declare new binding on member assignment") {
		t.Fatalf("implicit declaration bypassed member assignment check: %v", diags)
	}
}
