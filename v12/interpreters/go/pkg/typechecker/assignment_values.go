package typechecker

import "able/interpreter-go/pkg/ast"

func simpleAssignmentTarget(target ast.Node) bool {
	switch target := target.(type) {
	case *ast.Identifier:
		return true
	case *ast.TypedPattern:
		return simpleAssignmentTarget(target.Pattern)
	}
	return false
}

// A simple assignment exposes the converted value. Preserve a known union
// alternative, but include its numeric widening or captured interface view.
func assignmentValueType(source, destination Type) Type {
	if destination == nil || isUnknownType(destination) {
		return source
	}
	destination = normalizeSpecialType(destination)
	if alias, ok := destination.(AliasType); ok && alias.Target != nil {
		return assignmentValueType(source, alias.Target)
	}
	var members []Type
	switch target := destination.(type) {
	case UnionType:
		members = target.complete().Variants
	case UnionLiteralType:
		members = target.Members
	case NullableType:
		members = []Type{target.Inner, PrimitiveType{Kind: PrimitiveNil}}
	default:
		return destination
	}
	for _, member := range members {
		if exactTypeEquivalent(source, member) {
			return member
		}
	}
	var selected Type
	for _, member := range members {
		if typeAssignable(source, member) {
			if selected != nil {
				return destination
			}
			selected = member
		}
	}
	if selected != nil {
		return selected
	}
	return destination
}

// A typed assignment can fail if any possible RHS alternative fails its guard.
func (c *Checker) assignmentGuardCanFail(source, guard Type) bool {
	components, known := c.patternCoverageComponents(source)
	if !known {
		return true
	}
	for _, component := range components {
		if !c.typeAssignableInExpectedContext(component, guard) {
			return true
		}
	}
	return false
}
