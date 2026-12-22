package graal

// callerEvidence drops from an expression's type the named implementations
// that a call inside it selected for the callee's bounds. They are not part of
// the value's type (§10.3.5): `id(p) using ByX` yields a plain Point. A named
// implementation stays when this body's own type parameters carry it, or when
// it is the choice a bounded struct keeps (§10.3.6).
func (g *gen) callerEvidence(value valType) valType {
	if !carriesNamed(value) {
		return value
	}
	held := map[*ifaceLayout]bool{}
	for _, typ := range g.subst {
		collectNamed(typ, held)
	}
	if g.fn != nil {
		collectNamed(g.fn.self, held)
		for _, typ := range g.fn.subst {
			collectNamed(typ, held)
		}
	}
	return withoutForeignNamed(value, held)
}

func carriesNamed(value valType) bool {
	for _, dictionary := range value.dictionaries {
		if namedDictionary(dictionary) {
			return true
		}
	}
	for _, parts := range [][]valType{value.arguments, value.variants} {
		for _, part := range parts {
			if carriesNamed(part) {
				return true
			}
		}
	}
	return value.elem != nil && carriesNamed(*value.elem)
}

func collectNamed(value valType, held map[*ifaceLayout]bool) {
	for _, dictionary := range value.dictionaries {
		if namedDictionary(dictionary) {
			held[dictionary] = true
		}
	}
	for _, argument := range value.arguments {
		collectNamed(argument, held)
	}
	for _, variant := range value.variants {
		collectNamed(variant, held)
	}
	if value.elem != nil {
		collectNamed(*value.elem, held)
	}
}

func withoutForeignNamed(value valType, held map[*ifaceLayout]bool) valType {
	if !carriesNamed(value) {
		return value
	}
	var kept []*ifaceLayout
	for _, dictionary := range value.dictionaries {
		if !namedDictionary(dictionary) || held[dictionary] {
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
			out[i] = withoutForeignNamed(part, held)
		}
		return out
	}
	value.arguments, value.variants = strip(value.arguments), strip(value.variants)
	if value.elem != nil {
		element := withoutForeignNamed(*value.elem, held)
		value.elem = &element
	}
	return value
}
