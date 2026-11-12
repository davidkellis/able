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
