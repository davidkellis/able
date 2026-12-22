package typechecker

// A composite interface (`interface ReadWrite = Reader + Writer`) names the
// intersection of its constituents (§10.1.5): a type implements it when it
// implements each of them, with the composite's arguments substituted, and
// its target pattern admits the type.
func (c *Checker) implementsComposite(subject Type, iface InterfaceType, args []Type) (bool, string) {
	if !iface.Composite || len(iface.Bases) == 0 {
		return false, ""
	}
	subst := interfaceBaseSubstitution(iface, args, subject)
	if !c.compositeTargetAdmits(subject, iface, args) {
		return false, formatType(subject) + " does not match the self type of " + iface.InterfaceName
	}
	for _, base := range iface.Bases {
		constituent, baseArgs, ok := resolveInterfaceDecl(base, nil)
		if !ok {
			return false, ""
		}
		baseArgs = substituteTypes(baseArgs, subst)
		if ok, detail := c.typeImplementsInterface(subject, constituent, baseArgs); !ok {
			if detail == "" {
				detail = formatType(subject) + " does not implement " + formatInterfaceApplication(constituent, baseArgs)
			}
			return false, detail
		}
	}
	return true, ""
}

func (c *Checker) compositeTargetAdmits(subject Type, iface InterfaceType, args []Type) bool {
	pattern := explicitSelfTypePattern(iface.SelfTypePattern)
	if pattern == nil || subject == nil || isTypeParameter(subject) {
		return true
	}
	if _, _, ok := interfaceFromType(subject); ok {
		return true
	}
	pattern = instantiateCompositeBaseSelfPattern(iface, args)
	collector := &declarationCollector{env: c.global}
	return collector.doesSelfPatternMatchTarget(pattern, compositeSelfPatternExpressionFromType(subject), collectGenericParamNameSet(iface.TypeParams))
}
