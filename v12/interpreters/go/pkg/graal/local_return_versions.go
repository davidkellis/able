package graal

import "able/interpreter-go/pkg/ast"

// Return inference revisits expressions after scanning the complete body.
// Keep the versions visible at each return, and at each `!` whose failures
// join an inferred return type, instead of reading the final ones.
func (g *gen) noteReturnVersions(stmt ast.Node) {
	state := g.localVersions
	if state == nil || len(state.eligible) == 0 {
		return
	}
	if state.returns == nil {
		state.returns = map[ast.Node]map[string]binding{}
	}
	visible := map[string]binding{}
	for name := range state.eligible {
		if bound, ok := g.lookupBinding(name); ok {
			visible[name] = bound
		}
	}
	state.returns[stmt] = visible
}

func (g *gen) enterReturnVersions(stmt ast.Node) func() {
	state := g.localVersions
	if state == nil {
		return func() {}
	}
	visible, found := state.returns[stmt]
	if !found {
		return func() {}
	}
	previous := g.bindings
	g.bindings = make(map[string]binding, len(previous))
	for name, bound := range previous {
		g.bindings[name] = bound
	}
	for name := range state.eligible {
		if bound, ok := visible[name]; ok {
			g.bindings[name] = bound
		} else {
			delete(g.bindings, name)
		}
	}
	return func() { g.bindings = previous }
}
