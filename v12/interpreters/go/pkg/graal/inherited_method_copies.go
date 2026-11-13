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
