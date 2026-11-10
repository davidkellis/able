package dynpackage

// Resolve preserves an explicit root path or an already-qualified receiver
// path. Other declarations name a subpackage of the receiving namespace.
func Resolve(base, target []string) []string {
	if len(target) == 0 {
		return base
	}
	if target[0] == "root" {
		return target
	}
	if len(base) > 0 && len(target) >= len(base) {
		matches := true
		for i := range base {
			if target[i] != base[i] {
				matches = false
				break
			}
		}
		if matches {
			return target
		}
	}
	combined := make([]string, 0, len(base)+len(target))
	combined = append(combined, base...)
	return append(combined, target...)
}
