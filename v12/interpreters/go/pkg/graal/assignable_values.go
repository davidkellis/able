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
	if g.calledAsFunction(got, want) != nil {
		return true
	}
	if _, bridged := g.interfaceBridge(got, want); bridged {
		return true
	}
	return false
}
