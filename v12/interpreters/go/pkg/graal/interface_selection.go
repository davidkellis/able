package graal

import (
	"fmt"
	"slices"
)

func selectTypeInterfaceImplementation(value valType, want *ifaceLayout, structs map[string]*structLayout) (*ifaceLayout, error) {
	defer seekImplementation(value, want.className)()
	value = withBodyEvidence(value)
	if err := ensureInterfaceImpls(value, structs); err != nil {
		return nil, err
	}
	for _, dictionary := range value.dictionaries {
		if interfaceProvides(dictionary, want.className) {
			return dictionary, nil
		}
	}
	if want.template != nil {
		if err := ensureInterfaceImpls(value, structs, want); err != nil {
			return nil, err
		}
	}
	layouts := implementationLayoutsFor(value, structs)
	selected, err := selectInterfaceImplementation(layouts, want, value)
	if err != nil && !want.composite {
		if follows, failure := followUnionMembers(value, want, structs); follows {
			return selectInterfaceImplementation(implementationLayoutsFor(value, structs), want, value)
		} else if failure != nil {
			return nil, failure
		}
	}
	if err == nil || !want.composite {
		return selected, err
	}
	for _, layout := range layouts {
		for _, method := range layout.methodImpls {
			if interfaceProvides(method.iface, want.className) && dictionaryAllows(value, method.iface, want) {
				return nil, err // An ambiguous explicit implementation stays ambiguous.
			}
		}
		for _, method := range layout.genericImpls {
			if method.via != nil && interfaceProvides(method.via, want.className) && dictionaryAllows(value, method.via, want) {
				return nil, err
			}
		}
	}
	return compositeImplementation(value, want, structs)
}

func dictionaryAllows(value valType, iface *ifaceLayout, requested ...*ifaceLayout) bool {
	if iface == nil {
		return true
	}
	value = withBodyEvidence(value)
	for _, dictionary := range value.dictionaries {
		if dictionary == iface {
			return true
		}
	}
	for _, dictionary := range value.dictionaries {
		if interfaceProvides(dictionary, iface.className) {
			return false
		}
	}
	if followsMembers(iface) && (iface.implementation.withdrawn || !implementationTarget(iface).same(value)) {
		return false // Its members have their own.
	}
	return implementationVisible(iface) && implementationEvidenceAllows(value, iface, requested...)
}

func interfaceProvides(iface *ifaceLayout, class string) bool {
	if iface.className == class || ifaceExtends(iface.className, class) {
		return true
	}
	for _, base := range iface.concreteBases {
		if base == class || ifaceExtends(base, class) {
			return true
		}
	}
	return false
}

func selectInterfaceImplementation(layouts []*structLayout, want *ifaceLayout, value valType) (*ifaceLayout, error) {
	if len(layouts) == 0 {
		return nil, fmt.Errorf("missing implementation of %s", want.name)
	}
	var candidates []*ifaceLayout
	seen := map[*ifaceLayout]bool{}
	add := func(iface *ifaceLayout) {
		if iface != nil && !seen[iface] && interfaceProvides(iface, want.className) && dictionaryAllows(value, iface, want) {
			seen[iface] = true
			candidates = append(candidates, iface)
		}
	}
	for _, layout := range layouts {
		for _, bound := range layout.methodImpls {
			add(bound.iface)
		}
		for _, impl := range layout.genericImpls {
			add(impl.via)
			if impl.via == nil {
				add(impl.method.owner)
			}
		}
	}
	var exact []*ifaceLayout
	for _, candidate := range candidates {
		if candidate.className == want.className {
			exact = append(exact, candidate)
		}
	}
	if total := totalEqualities(value, want, candidates); len(total) != 0 {
		candidates = total
	} else if len(exact) != 0 {
		candidates = exact
	}
	candidates = withoutDelegates(layouts, candidates, want)
	var selected *ifaceLayout
	for _, candidate := range candidates {
		mostSpecific := true
		for _, other := range candidates {
			if candidate != other && !implementationMoreSpecific(candidate, other) &&
				(candidate.className == other.className || !interfaceProvides(candidate, other.className)) {
				mostSpecific = false
				break
			}
		}
		if mostSpecific {
			if selected != nil {
				return nil, ambiguousImplementations(want.name, candidates)
			}
			selected = candidate
		}
	}
	if selected == nil {
		if len(candidates) > 0 {
			return nil, ambiguousImplementations(want.name, candidates)
		}
		return nil, fmt.Errorf("missing implementation of %s", want.name)
	}
	return selected, nil
}

// totalEqualities are the implementations of Eq among candidates for
// PartialEq: a PartialEq beside them covers the other cases (spec 14.1.5). One
// that `using` selected stays.
func totalEqualities(value valType, want *ifaceLayout, candidates []*ifaceLayout) []*ifaceLayout {
	if want.name != "PartialEq" || slices.ContainsFunc(candidates, func(iface *ifaceLayout) bool { return slices.Contains(value.dictionaries, iface) }) {
		return nil
	}
	var total []*ifaceLayout
	for _, candidate := range candidates {
		if candidate.name == "Eq" {
			total = append(total, candidate)
		}
	}
	return total
}

// withoutDelegates leaves out a dictionary that has all its methods of want
// from another one (`impl Keyed for Square` takes `to_string` from
// `impl Solid for Square`): the two are one implementation of want.
func withoutDelegates(layouts []*structLayout, candidates []*ifaceLayout, want *ifaceLayout) []*ifaceLayout {
	if len(candidates) < 2 || len(want.methods) == 0 || len(want.genericMethods) != 0 {
		return candidates
	}
	supply := func(iface *ifaceLayout) map[string]*fnSig {
		functions := map[string]*fnSig{}
		for _, layout := range layouts {
			for _, bound := range layout.methodImpls {
				if bound.iface != iface || bound.sig == nil {
					continue
				}
				if name := bound.method.declaredName(); bound.method.replaced == "" && functions[name] == nil || bound.method.replaced != "" && bound.method.owner.className == want.className {
					functions[name] = bound.sig
				}
			}
		}
		return functions
	}
	var kept []*ifaceLayout
	var supplies []map[string]*fnSig
	for _, candidate := range candidates {
		functions := supply(candidate)
		delegate := slices.ContainsFunc(supplies, func(other map[string]*fnSig) bool {
			return !slices.ContainsFunc(want.methods, func(method ifaceMethod) bool {
				return functions[method.name] == nil || functions[method.name] != other[method.name]
			})
		})
		if !delegate {
			kept, supplies = append(kept, candidate), append(supplies, functions)
		}
	}
	return kept
}
