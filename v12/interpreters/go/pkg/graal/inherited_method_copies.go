package graal

// A derived interface's impl inherits its base's default methods, so a
// receiver with both `impl Iterable T for Array T` and `impl Enumerable A for
// Array {}` reaches Iterable's `max` twice. Both are the same declaration with
// the same body; they are one candidate, not an ambiguity. Candidates are
// duplicates only when they share the signature node and an impl body (a
// default), so distinct overrides still compete.

func distinctMethodTemplates(templates []ifaceMethod) []ifaceMethod {
	if len(templates) < 2 {
		return templates
	}
	kept := templates[:0:0]
	for _, candidate := range templates {
		duplicate := false
		for _, existing := range kept {
			if sameInheritedDefault(existing, candidate) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			kept = append(kept, candidate)
		}
	}
	return kept
}

func distinctBoundMethods(found []boundMethod) []boundMethod {
	if len(found) < 2 {
		return found
	}
	kept := found[:0:0]
	for _, candidate := range found {
		duplicate := false
		for _, existing := range kept {
			// An inherited copy of a parent's method bound under the child
			// interface is the parent's implementation, not a second one.
			sameImplementation := existing.sig != nil && existing.sig == candidate.sig && existing.jvm == candidate.jvm
			if (sameImplementation || sameInheritedDefault(existing.method, candidate.method)) && sameMethodTypes(existing.method, candidate.method) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			kept = append(kept, candidate)
		}
	}
	return kept
}

func sameInheritedDefault(a, b ifaceMethod) bool {
	return a.sig != nil && a.sig == b.sig && a.sig.DefaultImpl != nil
}

func sameMethodTypes(a, b ifaceMethod) bool {
	if len(a.params) != len(b.params) || !a.ret.same(b.ret) {
		return false
	}
	for i := range a.params {
		if !a.params[i].same(b.params[i]) {
			return false
		}
	}
	return true
}

// separateBaseMethods drops a base method that a derived interface's
// implementation redefines when the base has its own implementation for the
// type: that one serves the base (§10.2.2).
func separateBaseMethods(found []boundMethod) []boundMethod {
	if len(found) < 2 {
		return found
	}
	kept := found[:0:0]
	for _, candidate := range found {
		separate := false
		for _, other := range found {
			separate = separate || other.method.owner != nil && candidate.method.owner != nil &&
				other.method.owner.className == candidate.method.owner.className &&
				other.iface.className == other.method.owner.className &&
				candidate.iface.className != other.iface.className && interfaceProvides(candidate.iface, other.iface.className)
		}
		if !separate {
			kept = append(kept, candidate)
		}
	}
	return kept
}

// parameterBoundMethods keeps, for a value typed by one of this body's type
// parameters, the application of a generic interface its bound names:
// `T: Conv String` does not see the type's other `Conv i32` (§10.2.5).
func (g *gen) parameterBoundMethods(value valType, found []boundMethod) []boundMethod {
	if len(found) < 2 || len(value.dictionaries) == 0 {
		return found
	}
	kept := found[:0:0]
	for _, candidate := range found {
		if !g.outsideParameterBounds(value, candidate.iface) {
			kept = append(kept, candidate)
		}
	}
	return kept
}

func (g *gen) outsideParameterBounds(value valType, iface *ifaceLayout) bool {
	if iface.template == nil || len(value.dictionaries) == 0 {
		return false
	}
	scopes := []map[string]valType{g.subst}
	if g.fn != nil {
		scopes = append(scopes, g.fn.subst)
	}
	outside := false
	for _, scope := range scopes {
		for _, typ := range scope {
			if !typ.same(value) {
				continue
			}
			for _, dictionary := range typ.dictionaries {
				if dictionary.template != iface.template || !carriesDictionary(value, dictionary) {
					continue
				}
				if dictionary.className == iface.className {
					return false
				}
				outside = true
			}
		}
	}
	return outside
}
