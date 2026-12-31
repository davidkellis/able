package typechecker

import "able/interpreter-go/pkg/ast"

// hasLiteralValue reports a type that a literal gave, also through a variable
// or a lambda parameter: `y := 1` is an i32 where a call must choose.
func hasLiteralValue(typ Type) bool {
	switch t := normalizeSpecialType(typ).(type) {
	case IntegerType:
		return t.Literal != nil
	case ArrayType:
		return hasLiteralValue(t.Element)
	}
	return false
}

// defaultLiteralCandidates keeps the candidates that accept every unsuffixed
// literal argument at its default type, if there are any: a literal adopts a
// parameter's type only where all candidates agree on it (spec 7.7), so
// `f(3)` never selects `f(u8)` over `f(i32)` or `f(i64)`.
func defaultLiteralCandidates(candidates []overloadCandidate, args []ast.Expression, argTypes []Type) []overloadCandidate {
	if len(candidates) < 2 {
		return candidates
	}
	var kept []overloadCandidate
	for _, candidate := range candidates {
		fits := true
		for i, arg := range args {
			if i < len(argTypes) && i < len(candidate.params) && (LiteralArgument(arg) || hasLiteralValue(argTypes[i])) {
				fits = fits && typeAssignable(literalDefaultType(argTypes[i]), candidate.params[i])
			}
		}
		if fits {
			kept = append(kept, candidate)
		}
	}
	if len(kept) == 0 {
		return candidates
	}
	return kept
}

// LiteralArgument reports a literal-only numeric argument, or an array of them.
func LiteralArgument(expr ast.Expression) bool {
	array, ok := expr.(*ast.ArrayLiteral)
	if !ok {
		return untypedNumericExpression(expr)
	}
	for _, element := range array.Elements {
		if !LiteralArgument(element) {
			return false
		}
	}
	return len(array.Elements) != 0
}

// literalDefaultType is a literal's type without the literal value that lets
// it adopt another.
func literalDefaultType(typ Type) Type {
	switch t := normalizeSpecialType(typ).(type) {
	case IntegerType:
		return IntegerType{Suffix: t.Suffix}
	case ArrayType:
		return ArrayType{Element: literalDefaultType(t.Element)}
	}
	return typ
}
