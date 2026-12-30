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
		if untyped, ok := argTypes[i].(FunctionType); ok && c.isPlaceholderLambda(env, argument) {
			if len(untyped.Params) != len(expectedCallable.Params) {
				continue
			}
			for _, param := range expectedCallable.Params {
				ok = ok && !typeMentionsParameters(param, open)
			}
			if ok {
				if typeMentionsParameters(expectedCallable.Return, open) {
					expectedCallable.Return = UnknownType{}
				}
				bodyDiags, typed := c.checkPlaceholderBody(env, argument, expectedCallable)
				diags = append(diags, bodyDiags...)
				argTypes[i] = typed
				c.infer.set(argument, typed)
				retyped = true
			}
			continue
		}
		if overloads, ok := argTypes[i].(FunctionOverloadType); ok {
			if selected, valueDiags, ok := c.overloadedArgument(argument, overloads, expectedCallable, open); ok {
				diags = append(diags, valueDiags...)
				argTypes[i] = selected
				c.infer.set(argument, selected)
				retyped = true
				continue
			}
		}
		if genericFunctionType(argTypes[i]) {
			// `apply(identity, 10)`: the other arguments fix the parameter
			// types that instantiate a generic function value.
			if instantiated, valueDiags, ok := c.instantiateFunctionArgument(argument, argTypes[i].(FunctionType), expectedCallable, open); ok {
				diags = append(diags, valueDiags...)
				argTypes[i] = instantiated
				c.infer.set(argument, instantiated)
				retyped = true
				continue
			}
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

// instantiateFunctionArgument gives a generic function value the signature its
// parameter asks for. A parameter result that is still open is taken from the
// instantiated value.
func (c *Checker) instantiateFunctionArgument(argument ast.Expression, value, expected FunctionType, open map[string]bool) (Type, []Diagnostic, bool) {
	if len(value.Params) != len(expected.Params) || len(expected.TypeParams) > 0 {
		return nil, nil, false
	}
	for _, param := range expected.Params {
		if typeMentionsParameters(param, open) || containsUnknownType(param) {
			return nil, nil, false
		}
	}
	if !typeMentionsParameters(expected.Return, open) && !containsUnknownType(expected.Return) {
		diags, typ := c.contextualFunctionValue(argument, value, expected)
		return typ, diags, true
	}
	inst, _, diags := c.instantiateOverloadCandidate(value, &ast.FunctionCall{Callee: argument}, expected.Params, nil)
	if len(diags) > 0 || len(inst.TypeParams) > 0 {
		return nil, nil, false
	}
	diags = c.evaluateObligations(inst.Obligations)
	inst.Where, inst.Obligations = nil, nil // discharged for this value
	return inst, diags, true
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

// mentionedParameterCount counts the named type parameters an instantiation
// still mentions.
func mentionedParameterCount(inst FunctionType, names map[string]bool) int {
	count := 0
	for name := range names {
		if functionMentionsParameters(inst, map[string]bool{name: true}) {
			count++
		}
	}
	return count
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

// openLambdaResults forgets the partly known result a lambda argument got before
// its parameter types were known (`{ n => { x: i32 => x + n } }`), so that it
// does not fix the callee's result parameter.
func openLambdaResults(args []ast.Expression, argTypes []Type) {
	for i, arg := range args {
		if !isLambda(arg) || i >= len(argTypes) {
			continue
		}
		if fn, ok := argTypes[i].(FunctionType); ok && containsUnknownType(fn.Return) {
			fn.Return = UnknownType{}
			argTypes[i] = fn
		}
	}
}
