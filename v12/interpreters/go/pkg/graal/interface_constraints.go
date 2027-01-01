package graal

import "fmt"

func bindConstraintDictionaries(value valType, classes []string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (valType, error) {
	value.dictionaries = append([]*ifaceLayout(nil), value.dictionaries...)
	value = withoutUndemandedFloatOrder(value, classes)
	for _, class := range classes {
		if !typeImplementsClass(value, class, structs) {
			return valType{}, fmt.Errorf("%s does not implement %s", value, interfaceLabel(class))
		}
		if value.kind == kindFuture && futureIsAwaitable(value, valType{kind: kindInterface, class: class}) {
			continue // awaited as the task it is
		}
		// An existential already carries its dictionary at runtime. Concrete
		// specialization records the caller's choice in its compile-time metadata.
		iface := interfaceLayoutForClass(ifaces, class)
		if value.kind == kindInterface || iface == nil || class == errorClass {
			continue
		}
		if outcomeHasStructuralEquality(value, class, structs) {
			bound, err := bindStructuralEquality(value, iface, structs, ifaces)
			if err != nil {
				return valType{}, err
			}
			value = bound
			continue
		}
		selected, err := selectTypeInterfaceImplementation(value, iface, structs)
		if err != nil {
			return valType{}, err
		}
		if servesOnlyWholeUnion(value, selected) {
			return valType{}, fmt.Errorf("%s does not implement %s: the static methods of the implementation for %s give that union", value, interfaceLabel(class), implementationTarget(selected))
		}
		seen := false
		for _, dictionary := range value.dictionaries {
			seen = seen || dictionary == selected
		}
		if !seen {
			value.dictionaries = append(value.dictionaries, selected)
		}
	}
	return value, nil
}

// servesOnlyWholeUnion reports an implementation for a union that has static
// methods. A value of a member converts into the receiver of the others, but
// `T.make()` of a bounded T has no value: its Self must be T itself.
func servesOnlyWholeUnion(value valType, iface *ifaceLayout) bool {
	target := implementationTarget(iface)
	if target.kind != kindUnion || target.same(value) {
		return false
	}
	for _, methods := range [][]ifaceMethod{iface.methods, iface.genericMethods} {
		for _, method := range methods {
			if method.static {
				return true
			}
		}
	}
	return false
}

func argumentDictionariesMatch(got, want valType, structs map[string]*structLayout) bool {
	evidenceReads++
	if want.kind == kindUnion && len(want.dictionaries) != 0 && (got.kind != kindUnion || got.class != want.class) {
		// A member value becomes a union value at the call; the proofs belong
		// to the union (`derive Hash for Key` hashes an i32 argument as a Key).
		got = want
		got.dictionaries = nil
	}
	if got.numeric() && want.numeric() && !got.same(want) {
		return true // The argument widens; the proofs are those of the parameter's type.
	}
	for _, dictionary := range want.dictionaries {
		if carriesDictionary(got, dictionary) || namedDictionary(dictionary) {
			continue // The proof was chosen where the parameter was bound.
		}
		selected, err := selectTypeInterfaceImplementation(got, dictionary, structs)
		if err != nil && len(got.dictionaries) == 0 && got.kind != kindInterface {
			// The value carries no proof, and no implementation visible
			// here contradicts the one chosen where its parameter was bound.
			continue
		}
		if err == nil && sameImplementationWithEvidence(selected, dictionary) {
			continue
		}
		if err != nil || selected != dictionary && !(dictionary.isOpaqueProof && interfaceProvides(selected, dictionary.className)) {
			return false
		}
	}
	return true
}

func carriesDictionary(value valType, dictionary *ifaceLayout) bool {
	for _, carried := range value.dictionaries {
		if carried == dictionary {
			return true
		}
	}
	return false
}

// sameImplementationWithEvidence reports whether selected and want specialize
// one implementation declaration for one type, with selected's type arguments
// carrying at least want's evidence. A value built by a generic constructor
// carries the constructor's dictionaries as well (TreeMap.from adds Clone to
// a key that the Eq implementation needs only Ord for); the extra evidence
// cannot change which implementation applies.
func sameImplementationWithEvidence(selected, want *ifaceLayout) bool {
	if selected == nil || want == nil || selected.implementation == nil || want.implementation == nil {
		return false
	}
	a, b := selected.implementation, want.implementation
	return a.declarationID == b.declarationID && a.family == b.family && evidenceCovers(a.target, b.target)
}

func evidenceCovers(have, want valType) bool {
	if have.kind != want.kind || have.class != want.class || len(have.arguments) != len(want.arguments) || len(have.variants) != len(want.variants) || (have.elem == nil) != (want.elem == nil) {
		return false
	}
	if want.elem != nil && !evidenceCovers(*have.elem, *want.elem) {
		return false
	}
	for i := range want.variants {
		if !evidenceCovers(have.variants[i], want.variants[i]) {
			return false
		}
	}
	for _, dictionary := range want.dictionaries {
		if !carriesDictionary(have, dictionary) {
			return false
		}
	}
	for i := range want.arguments {
		if !evidenceCovers(have.arguments[i], want.arguments[i]) {
			return false
		}
	}
	return true
}
