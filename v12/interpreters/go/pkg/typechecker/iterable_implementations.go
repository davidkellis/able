package typechecker

// Syntax uses visible nominal protocol evidence, including the substitutions
// and constraints used for ordinary implementation selection.
func (c *Checker) checkedIterableElement(t Type) (Type, bool, string) {
	if element, ok := iterableElementType(t); ok {
		return element, true, ""
	}
	for _, name := range []string{"Iterator", "Iterable"} {
		// Imported implementations retain their declaration even when the
		// protocol's local name was renamed or is hidden by another binding.
		iface := InterfaceType{InterfaceName: name}
		for _, spec := range c.implementations {
			if spec.InterfaceName == name && spec.Interface.InterfaceName != "" {
				iface = spec.Interface
				break
			}
		}
		matches := c.iterationImplementationMatches(t, name)
		if len(matches) == 0 {
			continue
		}
		if ok, detail := c.selectMostSpecificImplementationMatch(matches, iface, t); !ok {
			if !iterationElementsAgree(matches) {
				return UnknownType{}, false, detail
			}
		}
		best := matches[0]
		for _, candidate := range matches[1:] {
			if compareImplementationMatches(candidate, best) > 0 {
				best = candidate
			}
		}
		return argumentOrUnknown(best.actualArgs, 0), true, ""
	}
	return UnknownType{}, false, ""
}

// Select through the declared protocol application, keeping the original
// implementation's constraints and specificity. A derived interface's first
// argument need not be the element type, and its bases may apply it further.
func (c *Checker) iterationImplementationMatches(subject Type, protocol string) []implementationMatch {
	seen := make(map[string]bool)
	var result []implementationMatch
	for _, spec := range c.implementations {
		iface := spec.Interface
		if iface.InterfaceName == "" || seen[iface.InterfaceName] {
			continue
		}
		seen[iface.InterfaceName] = true
		if _, ok := interfaceIterationElement(iface, protocol, map[string]bool{}); !ok {
			continue
		}
		matches, _ := c.collectImplementationMatches(subject, iface, nil)
		for _, match := range matches {
			application := AppliedType{Base: iface, Arguments: match.actualArgs}
			if element, ok := interfaceIterationElement(application, protocol, map[string]bool{}); ok {
				// Bases may mention the implementing Self recursively, including
				// an explicitly higher-kinded Self application. The element is
				// already in the caller's terms, so only Self is substituted:
				// the implementation's and interface's own parameter names may
				// coincide with the caller's (`T` in both).
				substitution := map[string]Type{}
				if self, ok := match.substitution["Self"]; ok {
					substitution["Self"] = self
				}
				c.applySelfPatternConstructorSubstitution(substitution, iface, subject)
				match.actualArgs = []Type{substituteType(element, substitution)}
				result = append(result, match)
			}
		}
	}
	return result
}

// iterationElementsAgree reports whether every match yields the same element
// type, in which case the choice between them cannot change the program.
func iterationElementsAgree(matches []implementationMatch) bool {
	first := argumentOrUnknown(matches[0].actualArgs, 0)
	for _, match := range matches[1:] {
		if !typesEquivalentForSignature(first, argumentOrUnknown(match.actualArgs, 0)) {
			return false
		}
	}
	return true
}
