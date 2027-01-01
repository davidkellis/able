package typechecker

import "able/interpreter-go/pkg/ast"

// unionInferenceMembers returns the members of a union-shaped parameter type:
// a written union, a named union, or `!T`.
func unionInferenceMembers(t Type) ([]Type, bool) {
	switch v := normalizeSpecialType(t).(type) {
	case UnionLiteralType:
		return v.Members, true
	case UnionType:
		return v.complete().Variants, true
	case AppliedType:
		if applied, ok := resultAppliedType(v); ok {
			return []Type{InterfaceType{InterfaceName: "Error"}, applied.Arguments[0]}, true
		}
	}
	return nil, false
}

// inferUnionArguments binds the type parameters of a union-shaped parameter
// from a value of one or more of its members. A value member that fits a
// member without type parameters says nothing about them; one with the shape
// of a parameterised member binds through it; the others together are the
// union's single bare parameter (`T` in `T | String`).
func (c *Checker) inferUnionArguments(expected []Type, actual Type, subst map[string]Type, node ast.Node, index int) []Diagnostic {
	var closed, shaped, bare []Type
	for _, member := range expected {
		switch {
		case !typeHasTypeParameter(member):
			closed = append(closed, member)
		case isTypeParameter(member):
			bare = append(bare, member)
		default:
			shaped = append(shaped, member)
		}
	}
	if len(shaped)+len(bare) == 0 {
		return nil
	}
	actualMembers, ok := unionInferenceMembers(actual)
	if !ok {
		actualMembers = unionVariantsFromType(actual)
	}
	var diags []Diagnostic
	var rest []Type
	for _, value := range actualMembers {
		if value == nil || isUnknownType(value) || c.fitsAnyMember(value, closed) {
			continue
		}
		matched := false
		for _, member := range shaped {
			if name := nominalBaseName(member); name != "" && name == nominalBaseName(value) {
				diags = append(diags, c.inferTypeArguments(member, value, subst, node, index)...)
				matched = true
				break
			}
		}
		if !matched {
			rest = append(rest, value)
		}
	}
	if len(bare) == 1 && len(rest) != 0 {
		value := rest[0]
		if len(rest) > 1 {
			value = normalizeUnionTypes(rest)
		}
		diags = append(diags, c.inferTypeArguments(bare[0], value, subst, node, index)...)
	}
	return diags
}

func (c *Checker) fitsAnyMember(value Type, members []Type) bool {
	if isTypeParameter(value) {
		return false
	}
	for _, member := range members {
		if typeFits(value, member) || c.typeAssignableToExpectedInterfaceMember(value, member) {
			return true
		}
	}
	return false
}

// inferenceSuccess is what a value says about T where `!T` is expected: a
// union's members that are not Errors, or Unknown when there are none.
func (c *Checker) inferenceSuccess(actual Type) Type {
	expanded := normalizeSpecialType(expandAliasForUnion(actual))
	var members []Type
	switch union := expanded.(type) {
	case UnionLiteralType:
		members = union.Members
	case UnionType:
		members = union.Variants
	default:
		if isErrorLikeType(c, actual) { // nil is a value of T, as in `() -> !nil`
			return UnknownType{}
		}
		return actual
	}
	successes, failures := make([]Type, 0, len(members)), false
	for _, member := range members {
		if isErrorLikeType(c, member) {
			failures = true
		} else {
			successes = append(successes, member)
		}
	}
	if !failures {
		return actual
	}
	return buildUnionType(successes...)
}
