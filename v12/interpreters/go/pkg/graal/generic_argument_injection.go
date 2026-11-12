package graal

// A fixed parameter may admit an existing union member without discarding it.
// Keep other void-containing conversions on their previous inference path.
func fixedArgumentConversionAllowed(got, want valType, structs map[string]*structLayout) bool {
	if fixedArgumentContextAllowed(want) {
		return true
	}
	return argumentInjectionFits(got, want, structs, map[string]bool{})
}

func argumentInjectionFits(got, want valType, structs map[string]*structLayout, active map[string]bool) bool {
	if got.kind == kindFieldValue || want.kind == kindFieldValue {
		return false
	}
	if got.same(want) {
		return true
	}
	if want.kind == kindVoid || want.kind == kindUnit {
		return false
	}
	key := typeKey(got) + ":" + typeKey(want)
	if active[key] {
		return false
	}
	active[key] = true
	defer delete(active, key)
	fits := func(source, target valType) bool {
		return argumentInjectionFits(source, target, structs, active)
	}
	if (got.kind == kindOption || got.kind == kindResult) && got.elem != nil {
		failure := nilType()
		if got.kind == kindResult {
			failure = errorType()
		}
		return fits(failure, want) && fits(*got.elem, want)
	}
	if got.kind == kindUnion {
		layout := unionValueLayout(got)
		if layout == nil || len(layout.variants) == 0 {
			return false
		}
		for _, member := range layout.variants {
			if !fits(member, want) {
				return false
			}
		}
		return true
	}
	switch want.kind {
	case kindOption, kindResult:
		failure := nilType()
		if want.kind == kindResult {
			failure = errorType()
		}
		return fits(got, failure) || want.elem != nil && fits(got, *want.elem)
	case kindUnion:
		if layout := unionValueLayout(want); layout != nil {
			for _, member := range layout.variants {
				if fits(got, member) {
					return true
				}
			}
		}
		return false
	}
	// This correction does not decide whether nil or void may implement Error.
	if got.kind == kindNil || got.kind == kindVoid || got.kind == kindUnit {
		return false
	}
	return assignableType(got, want, structs)
}
