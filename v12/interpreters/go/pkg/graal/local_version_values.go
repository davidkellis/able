package graal

import "able/interpreter-go/pkg/ast"

// Value inference may revisit a block before emission has advanced its local
// slots. Replay already-planned writes for its tail, without changing the
// environment in which the block's preceding statements will be emitted.
func (g *gen) enterBlockVersions(block *ast.BlockExpression) func() {
	state := g.localVersions
	if state == nil || len(state.writes) == 0 || block == nil || len(block.Body) < 2 {
		return func() {}
	}
	previous := g.bindings
	g.bindings = make(map[string]binding, len(previous))
	for name, bound := range previous {
		g.bindings[name] = bound
	}
	var replay func(ast.Node)
	replay = func(node ast.Node) {
		switch n := node.(type) {
		case *ast.BlockExpression:
			for _, stmt := range n.Body {
				replay(stmt)
			}
		case *ast.AssignmentExpression:
			replay(n.Right)
			if bound, ok := state.writes[n]; ok {
				g.bindings[n.Left.(*ast.Identifier).Name] = bound
			}
		}
	}
	for _, stmt := range block.Body[:len(block.Body)-1] {
		replay(stmt)
	}
	return func() { g.bindings = previous }
}
