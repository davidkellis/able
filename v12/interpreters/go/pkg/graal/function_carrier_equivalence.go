package graal

// Callable boundaries are invariant. Anonymous unions can nevertheless have
// distinct inferred/declared JVM carriers for the same complete signature.
func equivalentFunctionCarrier(left, right valType, structs map[string]*structLayout) bool {
	if left.kind != kindFunc || right.kind != kindFunc {
		return false
	}
	a, aOK := knownFunctionShape(left)
	b, bOK := knownFunctionShape(right)
	if !aOK || !bOK || len(a.params) != len(b.params) {
		return false
	}
	for i, parameter := range a.params {
		if !equivalentCallableMember(parameter, b.params[i], structs) {
			return false
		}
	}
	return equivalentCallableMember(a.ret, b.ret, structs)
}

func equivalentCallableMember(left, right valType, structs map[string]*structLayout) bool {
	if left.kind == kindFunc || right.kind == kindFunc {
		return equivalentFunctionCarrier(left, right, structs)
	}
	if left.kind == kindFuture || right.kind == kindFuture {
		return equivalentFutureCarrier(left, right, structs)
	}
	if left.same(right) {
		return !conflictingTypeEvidence(left, right) &&
			!narrowsOpaqueTypeEvidence(left, right) && !narrowsOpaqueTypeEvidence(right, left) &&
			argumentDictionariesMatch(left, right, structs) && argumentDictionariesMatch(right, left, structs)
	}
	if (left.kind == kindOption || left.kind == kindResult) && left.kind == right.kind && left.elem != nil && right.elem != nil {
		return equivalentCallableMember(*left.elem, *right.elem, structs)
	}
	// Mutable storage is reusable only when its physical carrier already agrees.
	// In particular, canonical function elements need no array or record copy.
	if left.kind == right.kind && left.class == right.class && left.elem != nil && right.elem != nil {
		return sameCallableRepresentation(*left.elem, *right.elem) && equivalentCallableMember(*left.elem, *right.elem, structs) &&
			!conflictingTypeEvidence(left, right) &&
			!narrowsOpaqueTypeEvidence(left, right) && !narrowsOpaqueTypeEvidence(right, left) &&
			argumentDictionariesMatch(left, right, structs) && argumentDictionariesMatch(right, left, structs)
	}
	if left.kind != kindUnion || right.kind != kindUnion {
		return false
	}
	a, b := unionValueLayout(left), unionValueLayout(right)
	if a == nil || b == nil || a.source != "" || b.source != "" || len(a.variants) != len(b.variants) {
		return false
	}
	used := make([]bool, len(b.variants))
	for _, member := range a.variants {
		found := false
		for i, candidate := range b.variants {
			if !used[i] && equivalentCallableMember(member, candidate, structs) {
				used[i], found = true, true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
