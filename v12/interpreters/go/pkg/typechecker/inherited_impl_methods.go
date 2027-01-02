package typechecker

// dropInheritedImplementationCopies removes method candidates that an impl of
// a derived interface only inherits from a base interface when the receiver
// also has a direct impl of that base (`impl Iterable T for Array T` and
// `impl Enumerable A for Array {}` both reach Iterable's `count`). The derived
// impl supplies the base's methods only where no direct impl does, so the two
// are one implementation, not an ambiguity.
func (c *Checker) dropInheritedImplementationCopies(candidates []implementationMethodCandidate, name string) []implementationMethodCandidate {
	if len(candidates) < 2 {
		return candidates
	}
	kept := candidates[:0:0]
	for i, candidate := range candidates {
		inherited := false
		for j, other := range candidates {
			if i == j || other.match.spec.InterfaceName == candidate.match.spec.InterfaceName {
				continue
			}
			if declaresAnew(other.match.spec.Interface, candidate.match.spec.InterfaceName, name) || c.valuesImplement(other.match.spec, candidate.match.spec) {
				inherited = true // the derived interface's method replaces it (§10.1.5)
				break
			}
			if distinctParameters(candidate.method.Params, other.method.Params) ||
				declaresAnew(candidate.match.spec.Interface, other.match.spec.InterfaceName, name) {
				continue
			}
			// A base method the derived impl redefines serves the derived
			// interface only; the base's own impl serves the base (§10.2.2).
			_, declared := other.match.spec.Interface.Methods[name]
			if declared || !implementationDefinesMethod(candidate.match.spec, name) {
				if interfaceDeclInheritsFrom(candidate.match.spec.Interface, other.match.spec.InterfaceName, map[string]bool{}) {
					inherited = true
					break
				}
			}
		}
		if !inherited {
			kept = append(kept, candidate)
		}
	}
	if len(kept) == 0 {
		return candidates
	}
	return kept
}

func implementationDefinesMethod(spec ImplementationSpec, name string) bool {
	if spec.Definition == nil {
		return false
	}
	for _, def := range spec.Definition.Definitions {
		if def != nil && def.ID != nil && def.ID.Name == name {
			return true
		}
	}
	return false
}

// interfaceDeclInheritsFrom reports whether the declared interface names
// `base` among its (transitive) base interfaces.
func interfaceDeclInheritsFrom(derived InterfaceType, base string, seen map[string]bool) bool {
	if derived.InterfaceName == "" || base == "" || seen[derived.InterfaceName] {
		return false
	}
	seen[derived.InterfaceName] = true
	for _, baseType := range derived.Bases {
		iface, _, ok := resolveInterfaceDecl(baseType, nil)
		if !ok {
			continue
		}
		if iface.InterfaceName == base || interfaceDeclInheritsFrom(iface, base, seen) {
			return true
		}
	}
	return false
}

// namedImplementationDefault finds a method a named implementation takes from
// its interface's default (`Fancy.describe(value)`).
func (c *Checker) namedImplementationDefault(impl *ImplementationSpec, name string) (FunctionType, bool) {
	iface := impl.Interface
	if iface.InterfaceName == "" {
		iface = c.interfaceFromName(impl.InterfaceName).iface
	}
	method, declared := iface.Methods[name]
	return method, declared && iface.DefaultMethods[name]
}
