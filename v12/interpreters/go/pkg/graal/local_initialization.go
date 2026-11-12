package graal

import "sort"

// Initialization precedes the source body. Emit it in slot order so map
// iteration cannot change bytecode layout or the JIT's input between builds.
func orderLocalBindings(bindings []binding) []binding {
	sort.Slice(bindings, func(i, j int) bool {
		if bindings[i].slot != bindings[j].slot {
			return bindings[i].slot < bindings[j].slot
		}
		return bindings[i].typ.descriptor() < bindings[j].typ.descriptor()
	})
	return bindings
}

func (g *gen) zeroNamedLocals() {
	bindings := make([]binding, 0, len(g.bindings))
	for _, b := range g.bindings {
		bindings = append(bindings, b)
	}
	for _, b := range orderLocalBindings(bindings) {
		g.zeroLocal(b)
	}
}
