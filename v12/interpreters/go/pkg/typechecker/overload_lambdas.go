package typechecker

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Overload selection for calls with lambda arguments (spec 7.7). A lambda has
// no type of its own until a candidate's parameter gives it one, so each
// candidate is asked whether the lambda fits it as it would fit the parameter
// of a function without overloads.

// How well a lambda's result fits the one a candidate asks for.
const (
	lambdaDiscards = iota // to void
	lambdaConverts        // into a union member or an interface
	lambdaExact
)

// overloadForLambdas selects the overload of a call with lambda arguments. It
// reports false where the ordinary selection has to decide or to complain.
func (c *Checker) overloadForLambdas(env *Environment, call *ast.FunctionCall, overloads []FunctionType, args []ast.Expression, argTypes []Type, expectedReturn Type) (FunctionType, bool) {
	if !slices.ContainsFunc(args, isLambda) {
		return FunctionType{}, false
	}
	settled, open := slices.Clone(argTypes), false
	for i, arg := range args {
		if isLambda(arg) {
			settled[i] = UnknownType{}
		} else if containsUnknownType(settled[i]) {
			open = true
		}
	}
	var candidates []overloadCandidate
	for _, fn := range overloads {
		if len(call.TypeArguments) > 0 && len(sourceCallTypeParameters(fn)) != len(call.TypeArguments) {
			continue
		}
		inst, _, _ := c.instantiateOverloadCandidate(fn, call, settled, expectedReturn)
		optionalLast := hasOptionalLastParam(inst.Params)
		if !arityMatches(inst.Params, len(args), optionalLast) {
			continue
		}
		params := dropOptionalParam(inst.Params, len(args), optionalLast)
		score := c.scoreCompatibility(params, settled, false)
		if score < 0 || !c.lambdasTakeParameters(args, argTypes, params, fn) {
			continue
		}
		candidate := overloadCandidate{fn: fn, inst: inst, params: params, optionalLast: optionalLast, score: score, isGeneric: len(fn.TypeParams) > 0}
		if candidate.isGeneric {
			candidate.specificity = genericSpecificity(fn, len(args), optionalLast)
		}
		candidates = append(candidates, candidate)
	}
	if len(candidates) > 1 {
		candidates = c.lambdaBodyCandidates(env, args, settled, candidates)
	}
	if len(candidates) == 0 || open && len(candidates) > 1 {
		return FunctionType{}, false // an argument of an open type may decide
	}
	best, ambiguous := c.selectBestOverload(defaultLiteralCandidates(candidates, args, argTypes))
	return best.fn, !ambiguous
}

// lambdasTakeParameters reports that every lambda has as many parameters as
// the candidate passes it, of the types it writes.
func (c *Checker) lambdasTakeParameters(args []ast.Expression, argTypes, params []Type, fn FunctionType) bool {
	open := functionTypeParameterNames(fn)
	for i, arg := range args {
		lambda, ok := arg.(*ast.LambdaExpression)
		if !ok {
			continue
		}
		callable, ok := callableContext(params[i])
		if !ok {
			// A union or a type parameter may hold it; anything else cannot.
			if _, parameter := params[i].(TypeParameterType); !parameter && expectedMembers(params[i]) == nil && !typeAssignable(argTypes[i], params[i]) {
				return false
			}
			continue
		}
		if len(callable.Params) != len(lambda.Params) {
			return false
		}
		written, _ := argTypes[i].(FunctionType)
		for j, param := range lambda.Params {
			if param != nil && param.ParamType != nil && j < len(written.Params) && !typeMentionsParameters(callable.Params[j], open) &&
				!sameType(written.Params[j], callable.Params[j]) {
				return false
			}
		}
	}
	return true
}

// lambdaBodyCandidates keeps the candidates whose parameters the bodies of the
// lambdas fit, and notes how closely.
func (c *Checker) lambdaBodyCandidates(env *Environment, args []ast.Expression, settled []Type, candidates []overloadCandidate) []overloadCandidate {
	var kept []overloadCandidate
	for _, candidate := range candidates {
		open := functionTypeParameterNames(candidate.fn)
		candidate.lambdaFits = functionFits(settled, candidate.params)
		fits := true
		for i, arg := range args {
			lambda, ok := arg.(*ast.LambdaExpression)
			if !ok || !fits {
				continue
			}
			if callable, ok := callableContext(candidate.params[i]); ok {
				candidate.lambdaFits[i], fits = c.lambdaFit(env, lambda, callable, open)
			}
		}
		if fits {
			kept = append(kept, candidate)
		}
	}
	return kept
}

func (c *Checker) lambdaFit(env *Environment, lambda *ast.LambdaExpression, want FunctionType, open map[string]bool) (int, bool) {
	for _, param := range want.Params {
		if typeMentionsParameters(param, open) || containsUnknownType(param) {
			return lambdaConverts, true // known only once the call is inferred
		}
	}
	saved := saveCallAnnotations(lambda)
	defer saved.restore()
	check := func(result Type) (Type, bool) {
		spec := c.speculativeChecker()
		expected := want
		expected.Return = result
		pending := len(spec.pendingDiagnostics)
		diags, typ := spec.checkLambdaExpressionWithExpectedType(env, lambda, &expected)
		saved.restore()
		for _, diag := range append(diags, spec.pendingDiagnostics[pending:]...) {
			if diag.Severity != SeverityWarning {
				return nil, false
			}
		}
		fn, _ := typ.(FunctionType)
		return fn.Return, true
	}
	if typeMentionsParameters(want.Return, open) || containsUnknownType(want.Return) {
		_, ok := check(UnknownType{})
		return lambdaConverts, ok
	}
	if _, ok := check(want.Return); !ok {
		return lambdaDiscards, false
	}
	own, ok := check(UnknownType{})
	switch {
	case ok && own != nil && sameType(literalDefaultType(own), want.Return):
		return lambdaExact, true
	case isVoidType(want.Return):
		return lambdaDiscards, true
	}
	return lambdaConverts, true
}
