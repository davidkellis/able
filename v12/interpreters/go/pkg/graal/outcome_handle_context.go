package graal

import "able/interpreter-go/pkg/ast"

// Member receivers require the handle view. Record the value-flow edges before
// scanning so an or plan is not cached after implicitly joining its Future.
// Expected Future destinations also retain handles; ordinary or operands keep
// their value view so returned task errors remain available to the handler.
func (g *gen) planHandleOutcomeReceivers(body *ast.BlockExpression) {
	g.orHandles = map[*ast.OrElseExpression]bool{}
	walkScalarArrayAST(body, nil, false, func(node, parent ast.Node, _ bool) {
		if member, ok := node.(*ast.MemberAccessExpression); ok {
			g.markHandleOutcome(member.Object)
		}
	})
}

func expectsFutureHandle(typ valType) bool {
	switch typ.kind {
	case kindFuture:
		return true
	case kindOption, kindResult:
		return typ.elem != nil && expectsFutureHandle(*typ.elem)
	case kindUnion:
		for _, variant := range unionValueLayout(typ).variants {
			if expectsFutureHandle(variant) {
				return true
			}
		}
	}
	return false
}

func (g *gen) markHandleOutcome(expr ast.Expression) {
	switch value := expr.(type) {
	case *ast.OrElseExpression:
		g.orHandles[value] = true
		g.markHandleOutcome(value.Expression)
		g.markHandleOutcome(value.Handler)
		if scope := nilHandlerScopes[value]; scope.body != nil {
			g.markHandleOutcome(scope.body)
		}
	case *ast.BlockExpression:
		if value != nil && len(value.Body) > 0 {
			if last, ok := value.Body[len(value.Body)-1].(ast.Expression); ok {
				g.markHandleOutcome(last)
			}
		}
	case *ast.IfExpression:
		g.markHandleOutcome(value.IfBody)
		for _, branch := range value.ElseIfClauses {
			g.markHandleOutcome(branch.Body)
		}
		g.markHandleOutcome(value.ElseBody)
	case *ast.MatchExpression:
		for _, clause := range value.Clauses {
			if clause != nil {
				g.markHandleOutcome(clause.Body)
			}
		}
	case *ast.RescueExpression:
		g.markHandleOutcome(value.MonitoredExpression)
		for _, clause := range value.Clauses {
			if clause != nil {
				g.markHandleOutcome(clause.Body)
			}
		}
	case *ast.EnsureExpression:
		g.markHandleOutcome(value.TryExpression)
	}
}
