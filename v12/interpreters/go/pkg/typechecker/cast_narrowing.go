package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// castNarrows reports a narrowing cast (spec 6.3.5 C1 rule 5): the target is,
// or contains, a member of a union or nullable source, or the source has an
// interface component. Membership is exact: with `v: i32 | String`,
// `v as i64` is rejected rather than converted.
func (c *Checker) castNarrows(source, target Type) bool {
	components, known := c.patternCoverageComponents(source)
	if !known {
		return false
	}
	targets, targetKnown := c.patternCoverageComponents(target)
	if !targetKnown {
		targets = []Type{target}
	}
	for _, component := range components {
		if openPatternComponent(component) {
			return true
		}
		if len(components) < 2 {
			continue // a single concrete type does not narrow
		}
		for _, member := range targets {
			if c.castMemberMatches(member, component) {
				return true
			}
		}
	}
	return false
}

func (c *Checker) castMemberMatches(member, component Type) bool {
	member = normalizeSpecialType(unwrapPatternCoverageAlias(member))
	component = normalizeSpecialType(unwrapPatternCoverageAlias(component))
	if sameType(member, component) {
		return true
	}
	// Applications of one generic type match when their arguments may overlap.
	if left, ok := member.(AppliedType); ok {
		if right, ok := component.(AppliedType); ok && len(left.Arguments) == len(right.Arguments) {
			leftName, leftOK := structName(left.Base)
			rightName, rightOK := structName(right.Base)
			if leftOK && rightOK && leftName == rightName {
				for i := range left.Arguments {
					if !c.typesMayOverlap(left.Arguments[i], right.Arguments[i]) {
						return false
					}
				}
				return true
			}
		}
	}
	return false
}

func (c *Checker) nullableToNonNullable(source, target Type) bool {
	_, nullableSource := normalizeSpecialType(source).(NullableType)
	if !nullableSource {
		return false
	}
	components, known := c.patternCoverageComponents(target)
	if !known {
		return false
	}
	for _, component := range components {
		if isNilType(component) {
			return false
		}
	}
	return true
}

// checkOptionalCast types `v as? T` (spec 6.3.5.1): the rules of `as`, with
// result ?T; T may not contain nil, which would make nil ambiguous.
func (c *Checker) checkOptionalCast(env *Environment, expr *ast.TypeCastExpression) ([]Diagnostic, Type) {
	plain := *expr
	plain.Optional = false
	diags, target := c.checkTypeCastExpression(env, &plain)
	for i := range diags {
		diags[i].thisType = diags[i].thisType || diags[i].Node == &plain // `as?` is nil then
	}
	if components, known := c.patternCoverageComponents(target); known {
		for _, component := range components {
			if isNilType(component) {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: the target of as? cannot contain nil (%s); use as", typeName(target)),
					Node:    expr,
				})
				break
			}
		}
	}
	result := Type(NullableType{Inner: target})
	if isUnknownType(target) {
		result = target
	}
	c.infer.set(expr, result)
	return diags, result
}
