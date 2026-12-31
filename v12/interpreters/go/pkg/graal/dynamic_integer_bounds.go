package graal

import "able/interpreter-go/pkg/ast"

// A private invariant open bound can justify a unit step only when its raw
// value is an ordinary signed integer. Other shapes retain checked arithmetic.
func (g *gen) enterOpenWhileStep(loop *ast.WhileLoop) {
	condition, ok := loop.Condition.(*ast.BinaryExpression)
	if !ok || loop.Body == nil || condition.Operator != "<" && condition.Operator != ">" {
		return
	}
	up, down := "+", "-"
	if condition.Operator == ">" {
		up, down = down, up
	}
	for _, pair := range []struct {
		counter, bound ast.Expression
		op             string
	}{
		{condition.Left, condition.Right, up},
		{condition.Right, condition.Left, down},
	} {
		id, ok := pair.bound.(*ast.Identifier)
		counter, named := pair.counter.(*ast.Identifier)
		if !ok || !named {
			continue
		}
		if local, found := g.lookupBinding(counter.Name); !found || !local.typ.same(longType()) {
			continue // a dynamic integer has up to 64 bits
		}
		bound, ok := g.lookupBinding(id.Name)
		if !ok || bound.slot < 0 || !bound.typ.same(fieldValueType()) || g.undefinedSlots[bound.slot] != "" {
			continue
		}
		if _, captured := g.cellSlot(bound.slot); captured {
			continue
		}
		node := g.proveUnitStep(loop.Body, pair.counter, pair.op)
		if node == nil {
			continue
		}
		invariant := true
		ast.Walk(loop.Body, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression:
				invariant = invariant && !deferredMentionsLoopBindings(n, id.Name)
				return false
			}
			if assignment, ok := n.(*ast.AssignmentExpression); ok && deferredMentionsLoopBindings(assignment.Left, id.Name) {
				invariant = false
			}
			return invariant
		})
		if !invariant {
			continue
		}
		plans := make(map[ast.Node]binding, len(g.openIntegerSteps)+1)
		for n, b := range g.openIntegerSteps {
			plans[n] = b
		}
		plans[node] = bound
		g.openIntegerSteps = plans
	}
}
