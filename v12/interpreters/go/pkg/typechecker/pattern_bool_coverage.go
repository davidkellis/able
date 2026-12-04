package typechecker

import "able/interpreter-go/pkg/ast"

// boolLiteralCoverage tracks unguarded `true` and `false` literal clauses.
// Together they cover `bool`, also as a member of a union such as `?bool`
// (spec 8.1.2).
type boolLiteralCoverage struct {
	seenTrue, seenFalse bool
}

// note records an unguarded clause pattern.
func (b *boolLiteralCoverage) note(pattern ast.Pattern) {
	literal, ok := pattern.(*ast.LiteralPattern)
	if !ok || literal == nil {
		return
	}
	value, ok := literal.Literal.(*ast.BooleanLiteral)
	if !ok || value == nil {
		return
	}
	if value.Value {
		b.seenTrue = true
	} else {
		b.seenFalse = true
	}
}

// covers reports a bool component both literals have matched.
func (b *boolLiteralCoverage) covers(component Type) bool {
	if b == nil || !b.seenTrue || !b.seenFalse {
		return false
	}
	primitive, ok := normalizeSpecialType(unwrapPatternCoverageAlias(component)).(PrimitiveType)
	return ok && primitive.Kind == PrimitiveBool
}

// clauseCovers reports whether an unguarded clause, together with the bool
// literals noted before it, covers the component.
func (c *Checker) clauseCovers(env *Environment, bools *boolLiteralCoverage, pattern ast.Pattern, component Type) bool {
	return c.patternIrrefutableForType(env, pattern, component) || bools.covers(component)
}
