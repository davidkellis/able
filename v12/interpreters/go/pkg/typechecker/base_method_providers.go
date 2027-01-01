package typechecker

import "fmt"

// baseImplementationProvides reports whether a method a derived interface
// takes from one of its bases is supplied by the target's own implementation
// of that base: `impl Numeric for i8` needs only zero and one when
// `impl Add i8 i8 for i8` and the other base implementations exist. The
// implementation being checked does not count: it would supply the method to
// itself (`impl Ord for T` without `partial_cmp`, spec 10.2.2). Neither does
// another one that lacks the method and needs it from elsewhere too.
func (c *Checker) baseImplementationProvides(spec ImplementationSpec, iface InterfaceType, subst map[string]Type, method string) bool {
	if len(iface.Bases) == 0 {
		return false
	}
	implementations, proofs, stack := c.implementations, c.constraintProofs, c.constraintProofStack
	c.constraintProofs, c.constraintProofStack = nil, nil
	c.implementations = make([]ImplementationSpec, 0, len(implementations))
	for _, other := range implementations {
		if other.Definition != spec.Definition && !leavesMethodOpen(other, method) {
			c.implementations = append(c.implementations, other)
		}
	}
	defer func() { c.implementations, c.constraintProofs, c.constraintProofStack = implementations, proofs, stack }()
	return c.otherImplementationProvides(spec, iface, subst, method, map[string]bool{})
}

// leavesMethodOpen reports an implementation in the module being checked whose
// interface requires a method that it does not define.
func leavesMethodOpen(spec ImplementationSpec, method string) bool {
	if spec.Package != "" || spec.IsBuiltin {
		return false
	}
	_, declared := spec.Interface.Methods[method]
	_, defined := spec.Methods[method]
	return declared && !defined && !spec.Interface.DefaultMethods[method]
}

func (c *Checker) otherImplementationProvides(spec ImplementationSpec, iface InterfaceType, subst map[string]Type, method string, seen map[string]bool) bool {
	seen[iface.InterfaceName] = true
	for _, base := range iface.Bases {
		baseIface, args, ok := resolveInterfaceDecl(substituteType(base, subst), nil)
		if !ok || seen[baseIface.InterfaceName] {
			continue
		}
		if _, declares := baseIface.Methods[method]; !declares {
			continue
		}
		if implemented, _ := c.typeImplementsInterface(spec.Target, baseIface, args); implemented || c.constructorImplements(spec, baseIface) {
			return true
		}
		if baseIface.ownMethods[method] {
			continue // Eq declares eq again: the one of a PartialEq is no Eq
		}
		inner := map[string]Type{"Self": subst["Self"]}
		for i, param := range baseIface.TypeParams {
			if i < len(args) {
				inner[param.Name] = args[i]
			}
		}
		if c.otherImplementationProvides(spec, baseIface, inner, method, seen) {
			return true
		}
	}
	return false
}

// constructorImplements finds an implementation of base for the type an
// implementation of a higher-kinded interface targets by its constructor
// (`impl Enumerable A for Bag` beside `impl Iterable T for Bag T`).
func (c *Checker) constructorImplements(spec ImplementationSpec, base InterfaceType) bool {
	target := nominalBaseName(spec.Target)
	if target == "" || interfaceConstructorArity(spec.Interface) == 0 {
		return false
	}
	for _, other := range c.implementations {
		if other.ImplName == "" && other.InterfaceName == base.InterfaceName && nominalBaseName(other.Target) == target {
			return true
		}
	}
	return false
}

// weakerProviderNote explains a missing method that the target has from a base
// of the interface that declares it again.
func (c *Checker) weakerProviderNote(spec ImplementationSpec, iface InterfaceType, subst map[string]Type, method string) string {
	for _, base := range iface.Bases {
		needed, _, ok := resolveInterfaceDecl(substituteType(base, subst), nil)
		if !ok || !needed.ownMethods[method] {
			continue
		}
		for _, weaker := range needed.Bases {
			have, args, ok := resolveInterfaceDecl(substituteType(weaker, subst), nil)
			if _, declares := have.Methods[method]; !ok || !declares {
				continue
			}
			if implemented, _ := c.typeImplementsInterface(spec.Target, have, args); implemented {
				target := describeImplTarget(c, spec)
				return fmt.Sprintf(": %s has the one of %s, but %s includes %s: write `impl %s for %s` instead",
					target, have.InterfaceName, iface.InterfaceName, needed.InterfaceName, needed.InterfaceName, target)
			}
		}
	}
	return ""
}
