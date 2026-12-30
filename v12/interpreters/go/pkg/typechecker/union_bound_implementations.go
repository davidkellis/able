package typechecker

import "fmt"

// typeProvesBound reports whether a type's own implementation meets a bound or
// a derived field's requirement. A union upcasts to an interface when each
// member does, but as a type argument it needs an implementation for the union,
// which comes from the members for equality (§14.1.5) and for an interface that
// uses Self only as the receiver and the result (§10.2.8).
func (c *Checker) typeProvesBound(subject Type, iface InterfaceType, args []Type) (bool, string) {
	switch normalizeSpecialType(expandAliasForUnion(subject)).(type) {
	case NullableType, UnionLiteralType:
	default:
		if detail := c.onlyWholeUnionImplements(subject, iface, args); detail != "" {
			return false, detail
		}
		ok, detail := c.typeImplementsInterface(subject, iface, args)
		if ok || isAmbiguousImplementationDetail(detail) || c.followedMembers(subject) == nil {
			return ok, detail
		}
		if iface.Composite {
			return c.constituentsProveBound(subject, iface, args)
		}
		if c.unionFollowsMembers(subject, iface, args) {
			return true, ""
		}
		return false, detail
	}
	if c.callUsing != nil {
		if handled, ok, detail := c.selectedCallImplementation(subject, iface, args); handled {
			return ok, detail
		}
	}
	if handled, ok, detail := c.designatedImplementation(subject, iface, args); handled {
		return ok, detail
	}
	if c.unionHasStructuralEquality(subject, iface, args) || c.implementsThroughDerivedInterface(subject, iface, args) {
		return true, ""
	}
	ok, detail := c.implementationProvidesInterface(subject, iface, args)
	if !ok && !isAmbiguousImplementationDetail(detail) && c.unionFollowsMembers(subject, iface, args) {
		return true, ""
	}
	if ok || !iface.Composite || isAmbiguousImplementationDetail(detail) {
		return ok, detail
	}
	return c.constituentsProveBound(subject, iface, args)
}

func (c *Checker) constituentsProveBound(subject Type, iface InterfaceType, args []Type) (bool, string) {
	subst := interfaceBaseSubstitution(iface, args, subject)
	for _, base := range iface.Bases {
		constituent, baseArgs, known := resolveInterfaceDecl(base, nil)
		if !known {
			return false, ""
		}
		if ok, detail := c.typeProvesBound(subject, constituent, substituteTypes(baseArgs, subst)); !ok {
			return false, detail
		}
	}
	return len(iface.Bases) != 0, ""
}

// onlyWholeUnionImplements explains why an implementation for a union with
// subject as a member does not meet a bound: `T.make()` of the bounded T has
// no value that could convert, and gives the union instead of a T.
func (c *Checker) onlyWholeUnionImplements(subject Type, iface InterfaceType, args []Type) string {
	static := ""
	for name, method := range iface.Methods {
		if (len(method.Params) == 0 || !typeContainsSelf(method.Params[0])) && (static == "" || name < static) {
			static = name
		}
	}
	if static == "" || len(c.implementations) == 0 {
		return ""
	}
	matches, _ := c.collectImplementationMatches(subject, iface, args)
	for _, match := range matches {
		if len(match.spec.UnionVariants) == 0 {
			return ""
		}
	}
	if len(matches) == 0 {
		return ""
	}
	return fmt.Sprintf("the static method '%s' of the implementation for %s belongs to that union", static, formatType(matches[0].spec.Target))
}
