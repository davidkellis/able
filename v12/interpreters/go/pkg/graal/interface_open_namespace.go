package graal

import "fmt"

// An open interface qualifier is a compile-time namespace. Its arguments come
// from the receiver's applicable interface applications, never a runtime type
// definition or a same-spelled declaration in another package.
func (g *gen) openInterfaceApplication(value valType, want *ifaceLayout) (*ifaceLayout, error) {
	applications := map[string]*ifaceLayout{}
	var candidates []*ifaceLayout
	add := func(iface *ifaceLayout) {
		if iface == nil || iface.className == "" || want.declaration == "" ||
			iface.declaration != want.declaration || iface.name != want.name || iface.idPrefix != want.idPrefix {
			return
		}
		if applications[iface.className] == nil {
			applications[iface.className] = iface
			candidates = append(candidates, iface)
		}
	}
	seen := map[*ifaceLayout]bool{}
	var visit func(*ifaceLayout)
	visit = func(iface *ifaceLayout) {
		if iface == nil || seen[iface] {
			return
		}
		seen[iface] = true
		add(iface)
		for _, base := range iface.bases {
			visit(base)
		}
		for _, base := range iface.concreteBaseLayouts {
			visit(base)
		}
	}
	if value.kind == kindInterface {
		iface, err := interfaceValueLayout(value, g.structs, g.ifaces)
		if err != nil {
			return nil, err
		}
		visit(iface)
	} else {
		for _, dictionary := range value.dictionaries {
			visit(dictionary)
		}
		if len(applications) == 0 {
			if err := ensureInterfaceImpls(value, g.structs); err != nil {
				return nil, err
			}
			for _, layout := range implementationLayoutsFor(value, g.structs) {
				for _, method := range layout.methodImpls {
					if dictionaryAllows(value, method.iface) {
						visit(method.iface)
					}
				}
				for _, method := range layout.genericImpls {
					iface := method.via
					if iface == nil {
						iface = method.method.owner
					}
					if dictionaryAllows(value, iface) {
						visit(iface)
					}
				}
			}
		}
	}
	if len(candidates) > 1 {
		return nil, ambiguousImplementations(want.name, candidates)
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("missing implementation of %s for qualified receiver", want.name)
	}
	return candidates[0], nil
}
