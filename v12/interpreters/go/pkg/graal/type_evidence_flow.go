package graal

// A carrier can be shared by specializations that selected different private
// implementations. Never silently use one selection for the other.
func conflictingTypeEvidence(left, right valType) bool {
	left, right = withoutCapturedEvidence(left), withoutCapturedEvidence(right)
	for _, a := range left.dictionaries {
		for _, b := range right.dictionaries {
			// A named implementation is a type parameter's explicit selection
			// (§10.3.5); it is not part of the value's type.
			if a.className == b.className && a != b && !a.isOpaqueProof && !b.isOpaqueProof &&
				!namedDictionary(a) && !namedDictionary(b) {
				return true
			}
		}
	}
	if left.elem != nil && right.elem != nil && conflictingTypeEvidence(*left.elem, *right.elem) {
		return true
	}
	if len(left.arguments) == len(right.arguments) {
		for i, arg := range left.arguments {
			if conflictingTypeEvidence(arg, right.arguments[i]) {
				return true
			}
		}
	}
	if len(left.variants) == len(right.variants) {
		for i, variant := range left.variants {
			if conflictingTypeEvidence(variant, right.variants[i]) {
				return true
			}
		}
	}
	return false
}

func mergeTypeEvidence(left, right valType) valType {
	if !left.same(right) {
		return left
	}
	left.dictionaries = append([]*ifaceLayout(nil), left.dictionaries...)
	for _, dictionary := range right.dictionaries {
		found := false
		for i, existing := range left.dictionaries {
			found = found || existing == dictionary
			if existing.className == dictionary.className && (existing.isOpaqueProof || dictionary.isOpaqueProof) {
				found = true
				left.dictionaries[i] = opaqueInterfaceProof(existing.className)
			}
		}
		if !found {
			left.dictionaries = append(left.dictionaries, dictionary)
		}
	}
	if left.elem != nil && right.elem != nil {
		element := mergeTypeEvidence(*left.elem, *right.elem)
		left.elem = &element
	}
	if len(left.arguments) == 0 {
		left.arguments = right.arguments
	} else if len(left.arguments) == len(right.arguments) {
		left.arguments = append([]valType(nil), left.arguments...)
		for i, arg := range left.arguments {
			left.arguments[i] = mergeTypeEvidence(arg, right.arguments[i])
		}
	}
	if len(left.variants) == 0 {
		left.variants = right.variants
	} else if len(left.variants) == len(right.variants) {
		left.variants = append([]valType(nil), left.variants...)
		for i, variant := range left.variants {
			left.variants[i] = mergeTypeEvidence(variant, right.variants[i])
		}
	}
	if left.groups == nil {
		left.groups = right.groups
	}
	return left
}

// Only evidence available on every reachable edge survives a control-flow join.
func commonTypeEvidence(left, right valType) valType {
	out := left
	out.dictionaries = nil
	for _, a := range left.dictionaries {
		for _, b := range right.dictionaries {
			if a == b {
				out.dictionaries = append(out.dictionaries, a)
				break
			}
		}
	}
	out.dictionaries = commonInterfaceObligations(left.dictionaries, right.dictionaries, out.dictionaries)
	if left.elem != nil && right.elem != nil {
		element := commonTypeEvidence(*left.elem, *right.elem)
		out.elem = &element
	}
	if len(left.arguments) == len(right.arguments) {
		out.arguments = make([]valType, len(left.arguments))
		for i, arg := range left.arguments {
			out.arguments[i] = commonTypeEvidence(arg, right.arguments[i])
		}
	} else {
		out.arguments = eraseTypeEvidence(left).arguments
	}
	if len(left.variants) == len(right.variants) {
		out.variants = make([]valType, len(left.variants))
		for i, variant := range left.variants {
			out.variants[i] = commonTypeEvidence(variant, right.variants[i])
		}
	} else {
		out.variants = eraseUnionVariants(left.variants)
	}
	if !sameUnionGroups(left.groups, right.groups) {
		out.groups = nil
	}
	return out
}
