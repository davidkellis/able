package typechecker

import (
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// buildPipeCall is the call `subject |> right` stands for: right(subject) when
// the whole right side is the callable, else the subject goes before the
// arguments right gives.
func buildPipeCall(expr *ast.BinaryExpression, whole bool) *ast.FunctionCall {
	if expr == nil {
		return nil
	}
	if call, ok := expr.Right.(*ast.FunctionCall); ok && call != nil && !whole {
		args := append([]ast.Expression{expr.Left}, call.Arguments...)
		typeArgs := call.TypeArguments
		if len(typeArgs) > 0 {
			copied := make([]ast.TypeExpression, len(typeArgs))
			copy(copied, typeArgs)
			typeArgs = copied
		}
		resolved := ast.NewFunctionCall(call.Callee, args, typeArgs, call.IsTrailingLambda)
		resolved.Using = call.Using
		ast.SetSpan(resolved, expr.Span())
		return resolved
	}
	resolved := ast.NewFunctionCall(expr.Right, []ast.Expression{expr.Left}, nil, false)
	ast.SetSpan(resolved, expr.Span())
	return resolved
}

// completeCallOfCallable reports a call that gets all its arguments and yields
// a callable (`adder(3)`). As the right side of a pipe its result is called
// with the subject (spec 6.3.2); a call short of arguments is a partial
// application, which the subject completes.
func (c *Checker) completeCallOfCallable(env *Environment, call *ast.FunctionCall) bool {
	var callee Type
	switch call.Callee.(type) {
	case *ast.Identifier, *ast.MemberAccessExpression:
		callee = c.placeholderCalleeType(env, call)
	default:
		_, callee = c.checkExpression(env, call.Callee)
	}
	complete := false
	switch fn := callee.(type) {
	case FunctionType:
		complete = overloadArityAccepts(fn, len(call.Arguments))
	case FunctionOverloadType:
		complete = slices.ContainsFunc(fn.Overloads, func(overload FunctionType) bool {
			return overloadArityAccepts(overload, len(call.Arguments))
		})
	}
	if !complete {
		return false
	}
	_, result := c.checkExpression(env, call)
	if _, callable := callableContext(result); callable {
		return true
	}
	if _, overloaded := result.(FunctionOverloadType); overloaded {
		return true
	}
	return !isUnknownType(result) && len(c.protocolCandidates(result, "Apply", "apply")) != 0
}

func untypedLambdaParameters(lambda *ast.LambdaExpression, args int) bool {
	return lambda != nil && args == len(lambda.Params) && slices.ContainsFunc(lambda.Params, func(param *ast.FunctionParameter) bool {
		if param == nil || param.ParamType != nil {
			return false
		}
		_, typed := param.Name.(*ast.TypedPattern)
		return !typed
	})
}

// checkLambdaCall checks a lambda literal that is called where it stands
// (`{ x => x + 1 }(5)`, `5 |> { x => x + 1 }`): the arguments give its
// unannotated parameters their types.
func (c *Checker) checkLambdaCall(env *Environment, call *ast.FunctionCall, lambda *ast.LambdaExpression, expectedReturn Type) ([]Diagnostic, Type) {
	var diags []Diagnostic
	args := make([]Type, len(call.Arguments))
	for i, arg := range call.Arguments {
		var expected Type
		if param := lambda.Params[i]; param != nil && param.ParamType != nil {
			expected = c.resolveTypeReference(param.ParamType)
		}
		argDiags, argType := c.checkExpressionWithExpectedType(env, arg, expected)
		diags = append(diags, argDiags...)
		if args[i] = argType; expected != nil {
			args[i] = expected
			if !isUnknownType(expected) && !isUnknownType(argType) && !c.typeAssignableInExpectedContext(argType, expected) {
				diags = append(diags, c.argumentMismatch(i, arg, argType, expected))
			}
		}
	}
	lambdaDiags, typ := c.checkLambdaExpressionWithExpectedType(env, lambda, &FunctionType{Params: args, Return: expectedReturn})
	diags = append(diags, lambdaDiags...)
	fn, ok := typ.(FunctionType)
	if !ok {
		return diags, UnknownType{}
	}
	return diags, fn.Return
}

func valueCount(n int) string {
	if n == 1 {
		return "1 value"
	}
	return fmt.Sprintf("%d values", n)
}

func (c *Checker) argumentMismatch(index int, arg ast.Expression, actual, expected Type) Diagnostic {
	if msg, ok := literalMismatchMessage(actual, expected); ok {
		return Diagnostic{Message: "typechecker: " + msg, Node: arg}
	}
	if given, ok := actual.(FunctionType); ok {
		if wanted, ok := expected.(FunctionType); ok && len(given.Params) > len(wanted.Params) && !slices.ContainsFunc(given.Params, func(param Type) bool { return !isUnknownType(param) }) {
			return Diagnostic{
				Code:    DiagnosticCodeCallableSignatureMismatch,
				Message: fmt.Sprintf("typechecker: the function in argument %d takes %s, and it is called with %s", index+1, valueCount(len(given.Params)), valueCount(len(wanted.Params))),
				Node:    arg,
			}
		}
	}
	return assignabilityDiagnostic(fmt.Sprintf("typechecker: argument %d has type %s, expected %s%s", index+1, typeName(actual), typeName(expected), c.ambiguityNote(actual, expected)), arg, actual, expected)
}
