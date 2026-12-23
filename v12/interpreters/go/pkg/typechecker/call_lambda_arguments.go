package typechecker

import "able/interpreter-go/pkg/ast"

// checkCallableArguments checks the lambda (and local lambda) arguments of a
// call against the instantiated parameter types, updating argTypes. It
// reports whether any argument was retyped. With open set, a lambda whose
// expected result still mentions one of those type parameters infers its
// result from its body instead, so the caller can infer the parameter from
// it.
func (c *Checker) checkCallableArguments(env *Environment, args []ast.Expression, argTypes []Type, params []Type, open map[string]bool) ([]Diagnostic, bool) {
	var diags []Diagnostic
	retyped := false
	for i, argument := range args {
		if i >= len(params) || i >= len(argTypes) {
			break
		}
		expectedCallable, ok := callableContext(params[i])
		if !ok {
			continue
		}
		if lambda, ok := argument.(*ast.LambdaExpression); ok && lambda != nil {
			if len(open) > 0 && lambda.ReturnType == nil && typeMentionsParameters(expectedCallable.Return, open) {
				expectedCallable.Return = UnknownType{}
			}
			lambdaDiags, lambdaType := c.checkLambdaExpressionWithExpectedType(env, lambda, &expectedCallable)
			diags = append(diags, lambdaDiags...)
			argTypes[i] = lambdaType
			retyped = true
			continue
		}
		if ident, ok := argument.(*ast.Identifier); ok && ident != nil {
			constraintDiags, constrained, matched := c.constrainLocalLambdaArgument(env, ident, expectedCallable)
			diags = append(diags, constraintDiags...)
			if matched {
				argTypes[i] = constrained
				c.infer.set(argument, constrained)
				retyped = true
			}
		}
	}
	return diags, retyped
}

func functionTypeParameterNames(fn FunctionType) map[string]bool {
	names := make(map[string]bool, len(fn.TypeParams))
	for _, param := range fn.TypeParams {
		if param.Name != "" {
			names[param.Name] = true
		}
	}
	return names
}

// functionMentionsParameters reports whether an instantiation still
// mentions one of the named type parameters.
func functionMentionsParameters(inst FunctionType, names map[string]bool) bool {
	if len(names) == 0 {
		return false
	}
	if typeMentionsParameters(inst.Return, names) {
		return true
	}
	for _, param := range inst.Params {
		if typeMentionsParameters(param, names) {
			return true
		}
	}
	return false
}

// callableContext is the function type an expected type gives a lambda. An
// `Apply Args Result` value is callable as `Args -> Result` (spec 7.4.4).
func callableContext(expected Type) (FunctionType, bool) {
	switch t := expected.(type) {
	case FunctionType:
		return t, true
	case AppliedType:
		if iface, ok := t.Base.(InterfaceType); ok && iface.InterfaceName == "Apply" && len(t.Arguments) == 2 {
			return FunctionType{Params: []Type{t.Arguments[0]}, Return: t.Arguments[1]}, true
		}
	}
	return FunctionType{}, false
}
