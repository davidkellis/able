package typechecker

import "able/interpreter-go/pkg/ast"

// CallableSelectionMap freezes the exact source declaration selected at each
// statically checked call site. Lowering translates this identity to the
// declaration's deterministic numeric program-image function ID.
type CallableSelectionMap map[*ast.FunctionCall]*ast.FunctionDefinition

func (m CallableSelectionMap) Clone() CallableSelectionMap {
	if m == nil {
		return nil
	}
	out := make(CallableSelectionMap, len(m))
	for call, definition := range m {
		out[call] = definition
	}
	return out
}

func (c *Checker) CallableSelections() CallableSelectionMap {
	if c == nil {
		return nil
	}
	return c.callableSelections.Clone()
}

func (c *Checker) recordCallableSelection(call *ast.FunctionCall, definition *ast.FunctionDefinition) {
	if c == nil || call == nil || definition == nil {
		return
	}
	if c.callableSelections == nil {
		c.callableSelections = make(CallableSelectionMap)
	}
	c.callableSelections[call] = definition
}
