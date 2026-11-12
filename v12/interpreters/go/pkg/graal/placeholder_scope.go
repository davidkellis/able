package graal

import "able/interpreter-go/pkg/ast"

// A declared callable argument owns its placeholders. Searching for an outer
// shorthand lambda must not capture those parameters a second time.
func (g *gen) unclaimedPlaceholder(expr ast.Expression) bool {
	switch n := expr.(type) {
	case *ast.PlaceholderExpression:
		return true
	case *ast.FunctionCall:
		if g.unclaimedPlaceholder(n.Callee) {
			return true
		}
		params := g.declaredArgumentContexts(n)
		for i, arg := range n.Arguments {
			if i < len(params) && params[i].kind == kindFunc {
				continue
			}
			if g.unclaimedPlaceholder(arg) {
				return true
			}
		}
	case *ast.BinaryExpression:
		return !isPipe(n.Operator) && (g.unclaimedPlaceholder(n.Left) || g.unclaimedPlaceholder(n.Right))
	case *ast.UnaryExpression:
		return g.unclaimedPlaceholder(n.Operand)
	case *ast.TypeCastExpression:
		return g.unclaimedPlaceholder(n.Expression)
	case *ast.MemberAccessExpression:
		return g.unclaimedPlaceholder(n.Object)
	case *ast.IndexExpression:
		return g.unclaimedPlaceholder(n.Object) || g.unclaimedPlaceholder(n.Index)
	case *ast.BlockExpression:
		for _, statement := range n.Body {
			if expr, ok := statement.(ast.Expression); ok && g.unclaimedPlaceholder(expr) {
				return true
			}
		}
	}
	return false
}
