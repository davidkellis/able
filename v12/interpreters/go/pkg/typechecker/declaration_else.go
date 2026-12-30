package typechecker

import "able/interpreter-go/pkg/ast"

// blockExits reports whether every path through expr ends in return, raise,
// rethrow, break or continue (spec 5.4: a declaration's else block must not
// complete normally).
func blockExits(expr ast.Node) bool {
	switch n := expr.(type) {
	case *ast.ReturnStatement, *ast.RaiseStatement, *ast.RethrowStatement, *ast.BreakStatement, *ast.ContinueStatement:
		return true
	case *ast.BlockExpression:
		for _, stmt := range n.Body {
			if blockExits(stmt) {
				return true // later statements are unreachable
			}
		}
		return false
	case *ast.IfExpression:
		if n.ElseBody == nil || !blockExits(n.IfBody) || !blockExits(n.ElseBody) {
			return false
		}
		for _, clause := range n.ElseIfClauses {
			if clause == nil || !blockExits(clause.Body) {
				return false
			}
		}
		return true
	case *ast.EnsureExpression:
		return blockExits(n.TryExpression) || blockExits(n.EnsureBlock)
	case *ast.RescueExpression:
		if !blockExits(n.MonitoredExpression) {
			return false
		}
		for _, clause := range n.Clauses {
			if clause == nil || !blockExits(clause.Body) {
				return false
			}
		}
		return true
	case *ast.MatchExpression:
		if n.Optional || len(n.Clauses) == 0 {
			return false
		}
		for _, clause := range n.Clauses {
			if clause == nil || !blockExits(clause.Body) {
				return false
			}
		}
		return true
	}
	return false
}
