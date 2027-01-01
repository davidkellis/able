package graal

import (
	"fmt"
	"slices"
)

// Dependent base types belong to the concrete implementation dictionary. They
// must never be published as global base edges of the erased interface.
func concreteInterfaceBases(iface *ifaceLayout, self valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, active map[string]bool) (*ifaceLayout, error) {
	if !dependentBases(iface) {
		return iface, nil
	}
	structs, ifaces, leave := enterInterfaceTypes(iface, structs, ifaces)
	defer leave()
	key := iface.className + ":" + typeIdentity(self)
	if active[key] {
		return nil, fmt.Errorf("cyclic interface base for %s", iface.name)
	}
	active[key] = true
	defer delete(active, key)
	copyIface := *iface
	copyIface.origin = iface
	copyIface.methods = append([]ifaceMethod(nil), iface.methods...)
	copyIface.genericMethods = append([]ifaceMethod(nil), iface.genericMethods...)
	bound := interfaceSelfBindings(iface, self, nil)
	var bases []*ifaceLayout
	for _, base := range iface.bases {
		if dependentBases(base) {
			bases = append(bases, base)
		}
	}
	fixed := len(bases)
	for _, expr := range iface.selfBases {
		base, err := interfaceByType(expr, structs, ifaces, bound)
		if err != nil {
			return nil, err
		}
		if err := validateInterfaceTarget(base, self, structs, ifaces); err != nil {
			return nil, err
		}
		bases = append(bases, base)
	}
	for i, base := range bases {
		base, err := concreteInterfaceBases(base, self, structs, ifaces, active)
		if err != nil {
			return nil, err
		}
		if i >= fixed { // the others are bases of the erased interface already
			copyIface.concreteBases = append(copyIface.concreteBases, base.className)
			copyIface.concreteBaseLayouts = append(copyIface.concreteBaseLayouts, base)
		}
		copyIface.concreteBases = append(copyIface.concreteBases, base.concreteBases...)
		copyIface.concreteBaseLayouts = append(copyIface.concreteBaseLayouts, base.concreteBaseLayouts...)
		for _, method := range base.methods {
			if existing := ifaceMethodNamed(&copyIface, method.name); existing != nil {
				a, err := concreteInterfaceMethod(*existing, self, structs, ifaces, nil)
				if err != nil {
					return nil, err
				}
				b, err := concreteInterfaceMethod(method, self, structs, ifaces, nil)
				if err != nil {
					return nil, err
				}
				if methodDesc(a.params, a.ret) != methodDesc(b.params, b.ret) {
					return nil, fmt.Errorf("interface %s changes method %s", iface.name, method.name)
				}
				continue
			}
			method.staticOnly = true
			copyIface.methods = append(copyIface.methods, method)
		}
		for _, method := range base.genericMethods {
			if genericMethodNamed(&copyIface, method.name) == nil {
				method.staticOnly = true
				copyIface.genericMethods = append(copyIface.genericMethods, method)
			}
		}
	}
	return &copyIface, nil
}

// dependentBases reports a base that depends on the implementing type, here or
// in a base: `Eq` extends `PartialEq T`, so `interface Ring for T : Eq` does.
func dependentBases(iface *ifaceLayout) bool {
	return iface != nil && (len(iface.selfBases) != 0 || slices.ContainsFunc(iface.bases, dependentBases))
}

func (g *gen) defaultInterfaceContext(obj valType) *ifaceLayout {
	if g.fn != nil && g.fn.defaultIface != nil && g.fn.self.same(obj) {
		return g.fn.defaultIface
	}
	return nil
}
