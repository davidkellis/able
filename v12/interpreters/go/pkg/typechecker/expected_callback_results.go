package typechecker

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// callbacksForExpectedReturn repeats the inference of a call whose result does
// not fit the expected type, with the results of its lambdas left to that type
// (§7.1.4): a lambda converts its own result (§7.2.4), so
// `digit.then { d => number(d) }` is a `Parser Json` where one is expected.
// explicit are the type arguments the source writes.
func (c *Checker) callbacksForExpectedReturn(env *Environment, fn FunctionType, call *ast.FunctionCall, explicit []ast.TypeExpression, inst FunctionType, argTypes []Type, expected Type) (FunctionType, []Diagnostic, bool) {
	if expected == nil || isVoidType(expected) || typeMentionsUnknown(expected) || len(fn.TypeParams) == 0 ||
		typeMentionsUnknown(inst.Return) || c.convertsInExpectedContext(inst.Return, expected) {
		return inst, nil, false
	}
	open := slices.Clone(argTypes)
	lambdas := false
	for i, arg := range call.Arguments {
		lambda, ok := arg.(*ast.LambdaExpression)
		typ, isFunction := argTypes[i].(FunctionType)
		if ok && isFunction && lambda.ReturnType == nil {
			typ.Return = UnknownType{}
			open[i], lambdas = typ, true
		}
	}
	if !lambdas {
		return inst, nil, false
	}
	inferred := call.TypeArguments
	call.TypeArguments = explicit
	again, diags := c.instantiateFunctionCall(fn, call, open, expected)
	if len(diags) == 0 && !functionMentionsParameters(again, functionTypeParameterNames(fn)) && c.convertsInExpectedContext(again.Return, expected) {
		diags, _ = c.checkCallableArguments(env, call.Arguments, open, c.callbackParameters(again), nil)
		if !hasErrors(diags) {
			copy(argTypes, open)
			return again, diags, true
		}
		// The bodies are checked against their first types again.
		c.checkCallableArguments(env, call.Arguments, slices.Clone(argTypes), c.callbackParameters(inst), nil)
	}
	call.TypeArguments = inferred
	return inst, nil, false
}
