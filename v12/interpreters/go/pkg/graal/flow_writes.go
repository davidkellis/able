package graal

import "able/interpreter-go/pkg/ast"

// Walks a body and the handler bodies of its not-yet-planned `or` expressions.
func (g *gen) walkFactSyntax(node ast.Node, visit func(ast.Node) bool) {
	g.walkFlowSyntax(node, func(child ast.Node) bool {
		if !visit(child) {
			return false
		}
		if expr, ok := child.(*ast.OrElseExpression); ok {
			if _, ready := g.orPlans[expr]; !ready {
				if body := nilHandlerScopes[expr].body; body != nil {
					g.walkFactSyntax(body, visit)
				}
			}
		}
		return true
	})
}
