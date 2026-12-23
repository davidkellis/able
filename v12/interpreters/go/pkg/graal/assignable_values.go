package graal

func (g *gen) assignable(got, want valType) bool {
	if futureIsAwaitable(got, want) {
		return true
	}
	got = g.regionEvidence(got, want)
	if assignableType(got, want, g.structs) {
		return true
	}
	view := g.dynamicOperandType(got)
	if !view.same(got) && assignableType(view, want, g.structs) {
		return true
	}
	if _, bridged := g.interfaceBridge(got, want); bridged {
		return true
	}
	// A native range is the kernel Range struct where an interface it
	// implements is expected (`HashSet.from(0..5)` given `Iterable T`).
	if structForm, ok := rangeStructType(got); ok && want.kind == kindInterface {
		return assignableType(structForm, want, g.structs)
	}
	return false
}
