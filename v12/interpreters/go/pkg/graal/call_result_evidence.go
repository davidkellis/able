package graal

// callerEvidence drops from an expression's type the chosen evidence (named
// implementations, and the total order of a float) that a call inside it
// selected for the callee's bounds. It is not part of the value's type
// (§10.3.5): `id(p) using ByX` yields a plain Point. It stays when this body's
// own type parameters carry it, or when it is the choice a bounded struct
// keeps (§10.3.6).
func (g *gen) callerEvidence(value valType) valType {
	if !carriesChosen(value) {
		return value
	}
	held := map[*ifaceLayout]bool{}
	for _, typ := range g.subst {
		collectChosen(typ, held)
	}
	holdNamed(value, g.subst, held)
	if g.fn != nil {
		collectChosen(g.fn.self, held)
		for _, typ := range g.fn.subst {
			collectChosen(typ, held)
		}
		holdNamed(value, g.fn.subst, held)
	}
	return withoutForeignChosen(value, held)
}

func carriesChosen(value valType) bool {
	for _, dictionary := range value.dictionaries {
		if chosenEvidence(value, dictionary) {
			return true
		}
	}
	for _, parts := range [][]valType{value.arguments, value.variants} {
		for _, part := range parts {
			if carriesChosen(part) {
				return true
			}
		}
	}
	return value.elem != nil && carriesChosen(*value.elem)
}

func collectChosen(value valType, held map[*ifaceLayout]bool) {
	for _, dictionary := range value.dictionaries {
		if chosenEvidence(value, dictionary) {
			held[dictionary] = true
		}
	}
	for _, argument := range value.arguments {
		collectChosen(argument, held)
	}
	for _, variant := range value.variants {
		collectChosen(variant, held)
	}
	if value.elem != nil {
		collectChosen(*value.elem, held)
	}
}

func withoutForeignChosen(value valType, held map[*ifaceLayout]bool) valType {
	if !carriesChosen(value) {
		return value
	}
	var kept []*ifaceLayout
	for _, dictionary := range value.dictionaries {
		if !chosenEvidence(value, dictionary) || held[dictionary] {
			kept = append(kept, dictionary)
		}
	}
	value.dictionaries = kept
	if value.kind == kindStruct && layoutCaptureBounds(layoutByClassName(nil, value.class)) != nil {
		return value
	}
	strip := func(parts []valType) []valType {
		if parts == nil {
			return nil
		}
		out := make([]valType, len(parts))
		for i, part := range parts {
			out[i] = withoutForeignChosen(part, held)
		}
		return out
	}
	value.arguments, value.variants = strip(value.arguments), strip(value.variants)
	if value.elem != nil {
		element := withoutForeignChosen(*value.elem, held)
		value.elem = &element
	}
	return value
}
