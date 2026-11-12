package graal

import "able/interpreter-go/pkg/ast"

// A transfer has no implicit tail value. Deferred bodies have their own returns.
func (g *gen) statementTerminates(stmt ast.Statement) bool {
	if expr, ok := stmt.(ast.Expression); ok && g.flowNever(expr) {
		return true
	}
	if loop, ok := stmt.(*ast.WhileLoop); ok {
		result, exists := g.whileResults[loop]
		return exists && result.typ.kind == kindNever
	}
	switch n := stmt.(type) {
	case *ast.ReturnStatement, *ast.RaiseStatement, *ast.RethrowStatement, *ast.BreakStatement, *ast.ContinueStatement:
		return true
	case *ast.BlockExpression:
		for _, child := range n.Body {
			if g.statementTerminates(child) {
				return true
			}
		}
	case *ast.EnsureExpression:
		if protected, ok := n.TryExpression.(ast.Statement); ok {
			return g.statementTerminates(protected)
		}
	case *ast.RescueExpression:
		protected, ok := n.MonitoredExpression.(ast.Statement)
		if !ok || !g.statementTerminates(protected) {
			return false
		}
		for _, clause := range n.Clauses {
			body, ok := clause.Body.(ast.Statement)
			if !ok || !g.statementTerminates(body) {
				return false
			}
		}
		return true
	case *ast.IfExpression:
		if n.ElseBody == nil || !g.statementTerminates(n.IfBody) || !g.statementTerminates(n.ElseBody) {
			return false
		}
		for _, clause := range n.ElseIfClauses {
			if !g.statementTerminates(clause.Body) {
				return false
			}
		}
		return true
	}
	return false
}
