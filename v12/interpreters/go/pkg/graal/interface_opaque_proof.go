package graal

import "sort"

var opaqueInterfaceProofs map[string]*ifaceLayout

// A join can guarantee an obligation without knowing which implementation the
// value carries. This marker validates signatures but never supplies a method.
func opaqueInterfaceProof(class string) *ifaceLayout {
	if proof := opaqueInterfaceProofs[class]; proof != nil {
		return proof
	}
	if opaqueInterfaceProofs == nil {
		opaqueInterfaceProofs = map[string]*ifaceLayout{}
	}
	proof := &ifaceLayout{className: class, name: class, isOpaqueProof: true}
	if iface := interfaceLayoutForClass(nil, class); iface != nil {
		proof.name = iface.name
	}
	opaqueInterfaceProofs[class] = proof
	return proof
}

func proofClasses(proofs []*ifaceLayout) map[string]bool {
	classes := map[string]bool{}
	var add func(string)
	add = func(class string) {
		if classes[class] {
			return
		}
		classes[class] = true
		for _, base := range ifaceBases[class] {
			add(base)
		}
	}
	for _, proof := range proofs {
		add(proof.className)
		for _, base := range proof.concreteBases {
			add(base)
		}
	}
	return classes
}

func commonInterfaceObligations(left, right, exact []*ifaceLayout) []*ifaceLayout {
	a, b := proofClasses(left), proofClasses(right)
	var pending []string
	for class := range a {
		if !b[class] {
			continue
		}
		found := false
		for _, proof := range exact {
			found = found || interfaceProvides(proof, class)
		}
		if !found {
			pending = append(pending, class)
		}
	}
	sort.Strings(pending)
	for _, class := range pending {
		exact = append(exact, opaqueInterfaceProof(class))
	}
	return exact
}

func opaqueMethodObligation(value valType, name string) bool {
	for _, proof := range value.dictionaries {
		if !proof.isOpaqueProof {
			continue
		}
		iface := interfaceLayoutForClass(nil, proof.className)
		if iface == nil {
			continue
		}
		for _, method := range append(append([]ifaceMethod(nil), iface.methods...), iface.genericMethods...) {
			if method.name == name {
				return true
			}
		}
	}
	return false
}

func narrowsOpaqueTypeEvidence(got, want valType) bool {
	got, want = withoutCapturedEvidence(got), withoutCapturedEvidence(want)
	for _, actual := range got.dictionaries {
		if !actual.isOpaqueProof {
			continue
		}
		for _, expected := range want.dictionaries {
			if !expected.isOpaqueProof && interfaceProvides(expected, actual.className) {
				return true
			}
		}
	}
	if got.elem != nil && want.elem != nil && narrowsOpaqueTypeEvidence(*got.elem, *want.elem) {
		return true
	}
	if len(got.arguments) == len(want.arguments) {
		for i, argument := range got.arguments {
			if narrowsOpaqueTypeEvidence(argument, want.arguments[i]) {
				return true
			}
		}
	}
	if len(got.variants) == len(want.variants) {
		for i, variant := range got.variants {
			if narrowsOpaqueTypeEvidence(variant, want.variants[i]) {
				return true
			}
		}
	}
	return false
}
