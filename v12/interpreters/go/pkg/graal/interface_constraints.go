package graal

import "fmt"

func bindConstraintDictionaries(value valType, classes []string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (valType, error) {
	value.dictionaries = append([]*ifaceLayout(nil), value.dictionaries...)
	for _, class := range classes {
		if !typeImplementsClass(value, class, structs) {
			return valType{}, fmt.Errorf("%s does not implement %s", value, class)
		}
		// An existential already carries its dictionary at runtime. Concrete
		// specialization records the caller's choice in its compile-time metadata.
		iface := interfaceLayoutForClass(ifaces, class)
		if value.kind == kindInterface || iface == nil || class == errorClass || outcomeHasStructuralEquality(value, class, structs) {
			continue
		}
		selected, err := selectTypeInterfaceImplementation(value, iface, structs)
		if err != nil {
			return valType{}, err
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

func argumentDictionariesMatch(got, want valType, structs map[string]*structLayout) bool {
	for _, dictionary := range want.dictionaries {
		selected, err := selectTypeInterfaceImplementation(got, dictionary, structs)
		if err != nil || selected != dictionary && !(dictionary.isOpaqueProof && interfaceProvides(selected, dictionary.className)) {
			return false
		}
	}
	return true
}
