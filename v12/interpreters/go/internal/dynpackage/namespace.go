package dynpackage

// Resolve appends a `def`/`eval` package header to the receiving namespace
// (spec 6.10): the header has one segment (spec 13.2), and an absolute
// destination is reached through that package's own object instead.
func Resolve(base, target []string) []string {
	combined := make([]string, 0, len(base)+len(target))
	combined = append(combined, base...)
	return append(combined, target...)
}
