package typechecker

// typeProvesBound reports whether a type's own implementation meets a bound or
// a derived field's requirement. A union upcasts to an interface when each
// member does, but as a type argument it needs an implementation for the union:
// only equality comes from the members (§14.1.5).
func (c *Checker) typeProvesBound(subject Type, iface InterfaceType, args []Type) (bool, string) {
	switch normalizeSpecialType(expandAliasForUnion(subject)).(type) {
	case NullableType, UnionLiteralType:
	default:
		return c.typeImplementsInterface(subject, iface, args)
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
	if ok || !iface.Composite || isAmbiguousImplementationDetail(detail) {
		return ok, detail
	}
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
