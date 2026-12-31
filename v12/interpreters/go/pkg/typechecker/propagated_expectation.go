package typechecker

import (
	"maps"

	"able/interpreter-go/pkg/ast"
)

// The expected type of `call()!`, `call()!!` and `call() or {..}` is that of
// the call's success value (spec 7.1.4). The call's own failure members are
// known only with its signature, so the expectation travels as this type.
type successExpectation struct{ success Type }

func (successExpectation) Name() string { return "Success" }

// checkOutcomeOperand checks the operand of `!`, `!!` or `or`, whose success
// value has the expected type.
func (c *Checker) checkOutcomeOperand(env *Environment, operand ast.Expression, expected Type) ([]Diagnostic, Type) {
	call, ok := operand.(*ast.FunctionCall)
	if index, read := operand.(*ast.IndexExpression); read && expected != nil && !isUnknownType(expected) {
		if success := stripOptionOrResultType(c, expected); success != nil && !isUnknownType(success) && !isVoidType(success) {
			c.narrowLocalFromIndexRead(env, index, successExpectation{success: success})
		}
	}
	if !ok || expected == nil || isUnknownType(expected) || isVoidType(expected) {
		return c.checkExpression(env, operand)
	}
	if _, lambda := c.placeholderLambdaPlan(env, call); lambda {
		return c.checkExpression(env, operand)
	}
	// A success value is never itself an outcome.
	success := stripOptionOrResultType(c, expected)
	if success == nil || isUnknownType(success) || isVoidType(success) {
		return c.checkExpression(env, operand)
	}
	return c.checkFunctionCallExpressionWithExpectedReturn(env, call, successExpectation{success: success})
}

// outcomeExpectation is the expected type of a call of fn: for a success
// expectation, fn's result with its success part taken from the context.
func (c *Checker) outcomeExpectation(expected Type, fn FunctionType) Type {
	outcome, ok := expected.(successExpectation)
	if !ok {
		return expected
	}
	part := c.successPart(fn.Return)
	if part == nil {
		return UnknownType{}
	}
	bound := map[string]Type{}
	if !c.inferThroughExpectedInterface(part, outcome.success, bound) {
		if diags := c.inferTypeArguments(part, outcome.success, bound, nil, -1); len(diags) != 0 {
			return UnknownType{}
		}
	}
	if len(bound) == 0 {
		return UnknownType{}
	}
	for _, param := range fn.TypeParams {
		if _, ok := bound[param.Name]; !ok {
			bound[param.Name] = UnknownType{}
		}
	}
	return substituteType(fn.Return, bound)
}

// successPart is the one member of an outcome type that is not a failure, or
// nil when there is none or several, or nothing can fail.
func (c *Checker) successPart(typ Type) Type {
	switch typ := normalizeSpecialType(expandAliasForUnion(typ)).(type) {
	case NullableType:
		if inner := c.successPart(typ.Inner); inner != nil {
			return inner
		}
		return typ.Inner
	case FutureType:
		return c.successPart(typ.Result)
	case UnionLiteralType:
		return c.soleSuccessMember(typ.Members)
	case UnionType:
		return c.soleSuccessMember(typ.Variants)
	case AppliedType:
		if name, ok := structName(typ.Base); ok && name == "Result" && len(typ.Arguments) == 1 {
			return typ.Arguments[0]
		}
		if union, ok := typ.Base.(UnionType); ok {
			return c.soleSuccessMember(instantiateUnionTypeArgs(union, typ.Arguments).Variants)
		}
	}
	return nil
}

func (c *Checker) soleSuccessMember(members []Type) Type {
	var success Type
	for _, member := range members {
		if isFailureType(c, member) {
			continue
		}
		if success != nil {
			return nil
		}
		success = member
	}
	if len(members) < 2 {
		return nil
	}
	return success
}

// checkOutcomeWithExpectedType checks `!`, `!!` or `or` where the context
// fixes the type; the result converts like any other expression's.
func (c *Checker) checkOutcomeWithExpectedType(env *Environment, expr ast.Expression, expected Type) ([]Diagnostic, Type) {
	var diags []Diagnostic
	var actual Type
	switch e := expr.(type) {
	case *ast.PropagationExpression:
		diags, actual = c.checkPropagationExpression(env, e, expected)
	case *ast.UnwrapExpression:
		diags, actual = c.checkUnwrapExpression(env, e, expected)
	case *ast.OrElseExpression:
		diags, actual = c.checkOrElseExpression(env, e, expected)
	}
	if callable, ok := c.overloadContext(actual, expected); ok && completeMonomorphicFunctionType(callable) {
		contextDiags, resolved := c.contextualFunctionValue(expr, actual, callable)
		diags = append(diags, contextDiags...)
		actual = resolved
		c.infer.set(expr, actual)
	}
	if adopted, ok := c.adoptNumericLiteralContext(expr, actual, expected); ok {
		return diags, adopted
	}
	return append(diags, c.unboundedLiteralDiagnostics(expr, expected)...), actual
}

// liftedExpectation is the expected type as a call returning its own bare type
// parameter C sees it. An outcome that does not meet C's bounds is reached
// by lifting its success value: `items.collect()` as
// a `!HashSet i64` collects a HashSet (spec 6.12, 7.1.4).
func (c *Checker) liftedExpectation(fn FunctionType, expected Type, subst map[string]Type) Type {
	param, ok := fn.Return.(TypeParameterType)
	if !ok || !functionTypeParameterNames(fn)[param.ParameterName] {
		return expected
	}
	success := stripOptionOrResultType(c, expected)
	if success == nil || sameType(success, expected) {
		return expected
	}
	using := c.callUsing
	c.callUsing = nil
	defer func() { c.callUsing = using }()
	meets := func(typ Type) bool {
		trial := maps.Clone(subst)
		trial[param.ParameterName] = typ
		for _, obligation := range substituteObligations(fn.Obligations, trial) {
			if obligation.TypeParam == param.ParameterName && len(c.evaluateObligation(obligation)) != 0 {
				return false
			}
		}
		return true
	}
	if !meets(expected) {
		return success
	}
	return expected
}
