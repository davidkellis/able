package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func contextualChoice(parameter string, generic bool, result ast.TypeExpression, body ast.Expression) *ast.FunctionDefinition {
	var params []*ast.GenericParameter
	if generic {
		params = []*ast.GenericParameter{ast.GenericParam(parameter)}
	}
	return ast.Fn("choose", []*ast.FunctionParameter{ast.Param("value", ast.Ty(parameter))},
		[]ast.Statement{body}, result, params, nil, false, false)
}

func TestContextualOverloadValuesInReturnAndBinding(t *testing.T) {
	for _, explicitReturn := range []bool{false, true} {
		t.Run(map[bool]string{false: "implicit", true: "explicit"}[explicitReturn], func(t *testing.T) {
			number := contextualChoice("i32", false, ast.Ty("String"), ast.Str("number"))
			text := contextualChoice("String", false, ast.Ty("String"), ast.Str("text"))
			value := ast.ID("choose")
			var body ast.Statement = value
			if explicitReturn {
				body = ast.Ret(value)
			}
			signature := ast.FnType([]ast.TypeExpression{ast.Ty("i32")}, ast.Ty("String"))
			check := New()
			diags, err := check.CheckModule(ast.Mod([]ast.Statement{
				number, text,
				ast.Fn("provide", nil, []ast.Statement{body}, signature, nil, nil, false, false),
				ast.Assign(ast.TypedP(ast.ID("callback"), signature), ast.ID("choose")),
			}, nil, nil))
			if err != nil || len(diags) != 0 {
				t.Fatalf("contextual function value: err=%v diagnostics=%v", err, diags)
			}
			inferred, ok := check.infer.get(value)
			fn, callable := inferred.(FunctionType)
			if !ok || !callable || fn.Definition != number {
				t.Fatalf("selected function = %#v, want number declaration", inferred)
			}
		})
	}
}

func TestContextualOverloadValueDoesNotSelectByReturn(t *testing.T) {
	number := contextualChoice("i32", false, ast.Ty("String"), ast.Str("number"))
	fallback := contextualChoice("T", true, ast.Ty("i32"), ast.Int(2))
	provider := ast.Fn("provide", nil, []ast.Statement{ast.ID("choose")},
		ast.FnType([]ast.TypeExpression{ast.Ty("i32")}, ast.Ty("i32")), nil, nil, false, false)
	diags, err := New().CheckModule(ast.Mod([]ast.Statement{number, fallback, provider}, nil, nil))
	if err != nil || len(diags) == 0 {
		t.Fatalf("expected selected concrete function return mismatch: err=%v diagnostics=%v", err, diags)
	}
	if !strings.Contains(diags[0].Message, "expected fn(i32) -> i32") {
		t.Fatalf("unexpected mismatch: %v", diags)
	}
}

func TestContextualOverloadValuePreservesParameterInvariance(t *testing.T) {
	diags, err := New().CheckModule(ast.Mod([]ast.Statement{
		contextualChoice("i32", false, ast.Ty("String"), ast.Str("number")),
		contextualChoice("String", false, ast.Ty("String"), ast.Str("text")),
		ast.Fn("provide", nil, []ast.Statement{ast.ID("choose")},
			ast.FnType([]ast.TypeExpression{ast.Ty("i64")}, ast.Ty("String")), nil, nil, false, false),
	}, nil, nil))
	if err != nil || len(diags) == 0 {
		t.Fatalf("expected invariant callable parameter mismatch: err=%v diagnostics=%v", err, diags)
	}
}

func TestContextualGenericFunctionValue(t *testing.T) {
	identity := contextualChoice("T", true, ast.Ty("T"), ast.ID("value"))
	value := ast.ID("choose")
	checker := New()
	diags, err := checker.CheckModule(ast.Mod([]ast.Statement{
		identity,
		ast.Assign(ast.TypedP(ast.ID("callback"), ast.FnType([]ast.TypeExpression{ast.Ty("i32")}, ast.Ty("i32"))), value),
		ast.Call("callback", ast.Int(7)),
	}, nil, nil))
	if err != nil || len(diags) != 0 {
		t.Fatalf("generic function value: err=%v diagnostics=%v", err, diags)
	}
	selected, _ := checker.infer.get(value)
	if fn, ok := selected.(FunctionType); !ok || fn.Definition != identity || len(fn.TypeParams) != 0 {
		t.Fatalf("generic function was not instantiated: %#v", selected)
	}
}

func TestContextualFunctionValueBindingRejectsReturnMismatch(t *testing.T) {
	diags, err := New().CheckModule(ast.Mod([]ast.Statement{
		contextualChoice("i32", false, ast.Ty("String"), ast.Str("number")),
		ast.Assign(ast.TypedP(ast.ID("callback"), ast.FnType([]ast.TypeExpression{ast.Ty("i32")}, ast.Ty("bool"))), ast.ID("choose")),
	}, nil, nil))
	if err != nil || len(diags) != 1 || diags[0].Code != DiagnosticCodeCallableSignatureMismatch {
		t.Fatalf("expected callable result mismatch: err=%v diagnostics=%v", err, diags)
	}
}

func TestContextualOverloadValueRetainsAmbiguity(t *testing.T) {
	left := ast.Fn("choose", []*ast.FunctionParameter{ast.Param("a", ast.Ty("T")), ast.Param("b", ast.Ty("i32"))},
		[]ast.Statement{ast.Str("left")}, ast.Ty("String"), []*ast.GenericParameter{ast.GenericParam("T")}, nil, false, false)
	right := ast.Fn("choose", []*ast.FunctionParameter{ast.Param("a", ast.Ty("i32")), ast.Param("b", ast.Ty("U"))},
		[]ast.Statement{ast.Str("right")}, ast.Ty("String"), []*ast.GenericParameter{ast.GenericParam("U")}, nil, false, false)
	signature := ast.FnType([]ast.TypeExpression{ast.Ty("i32"), ast.Ty("i32")}, ast.Ty("String"))
	diags, err := New().CheckModule(ast.Mod([]ast.Statement{left, right,
		ast.Assign(ast.TypedP(ast.ID("callback"), signature), ast.ID("choose")),
	}, nil, nil))
	if err != nil || len(diags) != 1 || !strings.Contains(diags[0].Message, "ambiguous overload") {
		t.Fatalf("expected ambiguity: err=%v diagnostics=%v", err, diags)
	}
}

func TestContextualGenericFunctionValueChecksConstraints(t *testing.T) {
	allowed := ast.Iface("Allowed", []*ast.FunctionSignature{
		ast.FnSig("allowed", []*ast.FunctionParameter{ast.Param("self", ast.Ty("Self"))}, ast.Ty("String"), nil, nil, nil),
	}, nil, nil, nil, nil, false)
	identity := contextualChoice("T", true, ast.Ty("T"), ast.ID("value"))
	identity.GenericParams = []*ast.GenericParameter{ast.GenericParam("T", ast.InterfaceConstr(ast.Ty("Allowed")))}
	signature := ast.FnType([]ast.TypeExpression{ast.Ty("i32")}, ast.Ty("i32"))
	diags, err := New().CheckModule(ast.Mod([]ast.Statement{allowed, identity,
		ast.Assign(ast.TypedP(ast.ID("callback"), signature), ast.ID("choose")),
	}, nil, nil))
	if err != nil || len(diags) != 1 || !strings.Contains(diags[0].Message, "no overloads match callable context") {
		t.Fatalf("expected unsatisfied constraint: err=%v diagnostics=%v", err, diags)
	}
}
