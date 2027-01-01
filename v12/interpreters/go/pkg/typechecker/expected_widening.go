package typechecker

import "able/interpreter-go/pkg/ast"

// Widening to the expected type (§7.1.4). Arguments bind a generic call's type
// parameters first. When the resulting return type does not fit the expected
// type, inference is repeated with the expected type first: explicit type
// arguments and receiver bindings stay fixed, the expected type binds what it
// determines, and the arguments bind only what is left. The repeated bindings
// are used when every argument converts into its substituted parameter type
// and the new result fits; otherwise the original bindings stand.
//
//	xs: Array ?String := wrap("a")   // T = ?String, not String
//	expect(s).to(eq("a"))            // s: ?String; EqMatcher ?String
func (c *Checker) widenToExpectedReturn(fn FunctionType, call *ast.FunctionCall, argTypes []Type, fixed, subst map[string]Type, expected Type) (map[string]Type, bool) {
	if c.expectedWideningSuppressed > 0 || expected == nil || isUnknownType(expected) || typeMentionsUnknown(expected) || len(fn.TypeParams) == 0 {
		return nil, false
	}
	names := make(map[string]bool, len(fn.TypeParams))
	for _, param := range fn.TypeParams {
		if param.Name != "" {
			names[param.Name] = true
		}
	}
	result := substituteType(fn.Return, subst)
	if typeMentionsParameters(result, names) || typeMentionsUnknown(result) || c.convertsInExpectedContext(result, expected) {
		return nil, false
	}
	trial := make(map[string]Type, len(names))
	for name, bound := range fixed {
		trial[name] = bound
	}
	if ifaceName, _, isInterface := interfaceApplication(expected); isInterface && nominalBaseName(fn.Return) != "" && nominalBaseName(fn.Return) != ifaceName {
		// A different nominal result reaches an interface only through the
		// single most-specific implementation; otherwise nothing is bound.
		if !c.inferThroughExpectedInterface(fn.Return, expected, trial) {
			return nil, false
		}
	} else if diags := c.inferTypeArguments(fn.Return, matchingMember(fn.Return, expected), trial, nil, -1); len(diags) > 0 {
		return nil, false
	}
	// Arguments fill only what the expected type left unbound. A conflicting
	// argument keeps the expected binding; the assignability check below
	// decides whether the argument converts into it.
	limit := len(fn.Params)
	if len(argTypes) < limit {
		limit = len(argTypes)
	}
	for i := 0; i < limit; i++ {
		_ = c.inferTypeArguments(fn.Params[i], argTypes[i], trial, nil, i)
	}
	changed := false
	for name := range names {
		bound, ok := trial[name]
		if !ok || bound == nil || isUnknownType(bound) {
			if _, had := subst[name]; had {
				return nil, false
			}
			continue
		}
		if previous, had := subst[name]; !had || !typesEquivalentForSignature(previous, bound) {
			changed = true
		}
	}
	if !changed {
		return nil, false
	}
	widened := substituteType(fn.Return, trial)
	if typeMentionsParameters(widened, names) || !c.convertsInExpectedContext(widened, expected) {
		return nil, false
	}
	for i := 0; i < limit; i++ {
		param := substituteType(fn.Params[i], trial)
		if typeMentionsParameters(param, names) {
			return nil, false
		}
		if !c.argumentConvertsTo(argTypes[i], param) && !(call != nil && i < len(call.Arguments) && c.arrayLiteralAdopts(call.Arguments[i], param)) {
			return nil, false
		}
	}
	return trial, true
}

// arrayLiteralAdopts reports whether expr is an array or range literal that takes
// the type param from its context.
//
//	xs: Array i64 := identity([1, 2])
func (c *Checker) arrayLiteralAdopts(expr ast.Expression, param Type) bool {
	_, ok := expr.(*ast.ArrayLiteral)
	return (ok || literalRange(expr) != nil) && c.literalCanAdopt(expr, param, true)
}

func (c *Checker) argumentConvertsTo(actual, param Type) bool {
	if isPendingIntegerLiteral(actual) {
		if literalAssignableTo(actual, param) {
			return true
		}
		if nullable, ok := param.(NullableType); ok && literalAssignableTo(actual, nullable.Inner) {
			return true
		}
	}
	return c.convertsInExpectedContext(actual, param)
}

// instantiateSelectedOverload repeats instantiation for the candidate that
// overload resolution selected, this time allowing widening to the expected
// type (§7.7 selects without it).
func (c *Checker) instantiateSelectedOverload(best overloadCandidate, call *ast.FunctionCall, argTypes []Type, expectedReturn Type) overloadCandidate {
	if expectedReturn == nil || isUnknownType(expectedReturn) || len(best.fn.TypeParams) == 0 {
		return best
	}
	clone := cloneFunctionCall(call)
	inst, diags := c.instantiateFunctionCall(best.fn, clone, argTypes, expectedReturn)
	best.inst = inst
	best.diags = diags
	if call != nil && len(call.TypeArguments) == 0 && clone != nil && len(clone.TypeArguments) > 0 {
		best.inferredTypeArgs = clone.TypeArguments
	}
	return best
}
