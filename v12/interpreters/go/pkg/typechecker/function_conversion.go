package typechecker

// A function value fits where a lambda that only calls it would (spec 7.2.4):
// `twice: i64 -> i64` is accepted for `i64 -> !i64`, as `{ n => twice(n) }` is.
// Only values convert. Types that hold function types stay invariant, so an
// `Array (i64 -> i64)` is no `Array (i64 -> !i64)`.

// functionConverts reports whether a value of the function type actual
// converts to expected: each parameter the caller passes converts to the one
// the function takes, and the result converts as at a `return`. expected may
// also be `?F` or `!F`; in another union a function has to be a member as it is.
func (c *Checker) functionConverts(actual, expected Type) bool {
	target, ok := callableOutcome(expected)
	if !ok {
		return false
	}
	source, ok := normalizeSpecialType(actual).(FunctionType)
	if !ok {
		source, ok = c.calledAsFunction(actual, target)
	}
	if !ok || len(source.Params) != len(target.Params) || len(source.TypeParams) != 0 {
		return false
	}
	for i, passed := range target.Params {
		if isVoidType(source.Params[i]) != isVoidType(passed) || !c.partConverts(passed, source.Params[i]) {
			return false
		}
	}
	return isVoidType(target.Return) || c.partConverts(source.Return, target.Return)
}

// partConverts compares one parameter or result. While imports are missing, only
// primitive types can be told apart: others may implement an interface that the
// expected type names.
func (c *Checker) partConverts(from, to Type) bool {
	return c.typeAssignableInExpectedContext(from, to) || c.importsMissing && !(isPrimitiveOperand(from) && isPrimitiveOperand(to))
}

// callableOutcome is the function type that expected is, or that `?F` or `!F`
// holds.
func callableOutcome(expected Type) (FunctionType, bool) {
	expected = normalizeSpecialType(expandAliasForUnion(expected))
	if nullable, ok := expected.(NullableType); ok {
		expected = normalizeSpecialType(nullable.Inner)
	} else if success, ok := resultSuccessType(expected); ok {
		expected = normalizeSpecialType(success)
	}
	fn, ok := expected.(FunctionType)
	return fn, ok
}

// functionFits notes how closely each argument that is a function value fits
// its parameter, as lambdaBodyCandidates does for lambdas: overloads that take
// it as it is come before those that convert it, and those that drop its
// result come last (spec 7.7).
func functionFits(args, params []Type) []int {
	fits := make([]int, len(args))
	for i, arg := range args {
		fits[i] = -1
		source, ok := normalizeSpecialType(arg).(FunctionType)
		if !ok || i >= len(params) || containsUnknownType(source) {
			continue
		}
		target, ok := normalizeSpecialType(params[i]).(FunctionType)
		switch {
		case !ok:
		case typeAssignable(source, target):
			fits[i] = lambdaExact
		case isVoidType(target.Return) && !isVoidType(source.Return):
			fits[i] = lambdaDiscards
		default:
			fits[i] = lambdaConverts
		}
	}
	return fits
}
