package typechecker

import "able/interpreter-go/pkg/ast"

// jointCoverage tracks unguarded clauses that cover a component together
// (spec 8.1.2): `true` and `false` cover `bool`, also as a member of a union
// such as `?bool`, and array patterns of every length cover an `Array T`.
type jointCoverage struct {
	seenTrue, seenFalse bool
	arrays              []arrayLengthCoverage
}

// arrayLengthCoverage has the lengths whose arrays all match: those in exact,
// and with a rest pattern every length from atLeast on (-1: none).
type arrayLengthCoverage struct {
	component Type
	exact     map[int]bool
	atLeast   int
}

// clauseCovers notes an unguarded clause pattern for a component that is not
// covered yet, and reports whether the clauses so far cover it.
func (c *Checker) clauseCovers(env *Environment, joint *jointCoverage, pattern ast.Pattern, component Type) bool {
	if c.patternIrrefutableForType(env, pattern, component) {
		return true
	}
	switch pat := pattern.(type) {
	case *ast.LiteralPattern:
		return pat != nil && joint.coversBool(pat, component)
	case *ast.ArrayPattern:
		return pat != nil && c.coversLengths(env, joint, pat, component)
	}
	return false
}

func (j *jointCoverage) coversBool(pattern *ast.LiteralPattern, component Type) bool {
	value, ok := pattern.Literal.(*ast.BooleanLiteral)
	if !ok || value == nil {
		return false
	}
	j.seenTrue = j.seenTrue || value.Value
	j.seenFalse = j.seenFalse || !value.Value
	primitive, ok := normalizeSpecialType(unwrapPatternCoverageAlias(component)).(PrimitiveType)
	return ok && primitive.Kind == PrimitiveBool && j.seenTrue && j.seenFalse
}

func (c *Checker) coversLengths(env *Environment, joint *jointCoverage, pattern *ast.ArrayPattern, component Type) bool {
	element, ok := arrayElementType(normalizeSpecialType(unwrapPatternCoverageAlias(component)))
	if !ok {
		return false
	}
	for _, nested := range pattern.Elements {
		if !c.patternIrrefutable(env, nested, element, nil) {
			return false
		}
	}
	var seen *arrayLengthCoverage
	for i := range joint.arrays {
		if sameType(joint.arrays[i].component, component) {
			seen = &joint.arrays[i]
		}
	}
	if seen == nil {
		joint.arrays = append(joint.arrays, arrayLengthCoverage{component: component, exact: map[int]bool{}, atLeast: -1})
		seen = &joint.arrays[len(joint.arrays)-1]
	}
	length := len(pattern.Elements)
	if pattern.RestPattern == nil {
		seen.exact[length] = true
	} else if seen.atLeast < 0 || length < seen.atLeast {
		seen.atLeast = length
	}
	for shorter := 0; shorter < seen.atLeast; shorter++ {
		if !seen.exact[shorter] {
			return false
		}
	}
	return seen.atLeast >= 0
}
