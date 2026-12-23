package graal

func numericPatternWidening(got, want valType) bool {
	if primitiveWidening(got, want) {
		return true
	}
	if !got.integer() || !want.floating() {
		return false
	}
	bits := got.bits()
	if !got.unsigned {
		bits--
	}
	precision := 53
	if want.kind == kindFloat {
		precision = 24
	}
	return bits <= precision
}

// closerWidening orders two union members a primitive widens to: an integer
// stays an integer, then the narrowest member, then the one of its own
// signedness, so the order the union is written in never matters.
func closerWidening(source, a, b valType) bool {
	if a.floating() != b.floating() {
		return a.floating() == source.floating()
	}
	if a.floating() {
		return a.kind == kindFloat && b.kind != kindFloat
	}
	if a.bits() != b.bits() {
		return a.bits() < b.bits()
	}
	return a.unsigned == source.unsigned && b.unsigned != source.unsigned
}
