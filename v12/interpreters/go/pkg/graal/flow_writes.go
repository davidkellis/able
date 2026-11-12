package graal

import "able/interpreter-go/pkg/ast"

// Unlike immediate flow effects, capture stability includes deferred bodies.
// Initial declarations do not mutate an existing resolved binding.
func (g *gen) reassignedBindings(node ast.Node) map[string]bool {
	names := map[string]bool{}
	g.walkFactSyntax(node, func(child ast.Node) bool {
		if assignment, ok := child.(*ast.AssignmentExpression); ok && assignment.Operator != ast.AssignmentDeclare {
			for _, id := range globalPatternNames(assignment.Left) {
				names[id.Name] = true
			}
		}
		return true
	})
	return names
}

// Deferred bodies have their own flow. Their free bindings are excluded from
// refinement by initNonNilFacts, rather than treated as immediate writes.
func (g *gen) flowWrites(node ast.Node, omitDestination bool) map[string]bool {
	names := map[string]bool{}
	if node == nil {
		return names
	}
	g.walkFactSyntax(node, func(child ast.Node) bool {
		switch value := child.(type) {
		case *ast.LambdaExpression, *ast.IteratorLiteral, *ast.FunctionDefinition, *ast.SpawnExpression:
			return false
		case *ast.AssignmentExpression:
			if child != node || !omitDestination {
				for _, id := range globalPatternNames(value.Left) {
					names[id.Name] = true
				}
			}
		}
		return true
	})
	return names
}

func (g *gen) forgetWrittenFacts(node ast.Node, omitDestination bool) {
	if len(g.nonNilReads) == 0 {
		return
	}
	for name := range g.flowWrites(node, omitDestination) {
		delete(g.nonNilReads, name)
	}
}

// A complex expression may write between two reads (including in call
// arguments). Conservatively forget those bindings for the whole expression.
// A root assignment evaluates its RHS before writing its own destination.
func (g *gen) enterOperandFacts(node ast.Node) func() {
	if len(g.nonNilReads) == 0 {
		return func() {}
	}
	switch node.(type) {
	case *ast.BlockExpression, *ast.IfExpression, *ast.WhileLoop, *ast.ForLoop, *ast.LoopExpression:
		return func() {} // Their statement sequences and loop entries own joins.
	}
	_, assignment := node.(*ast.AssignmentExpression)
	writes := g.flowWrites(node, assignment)
	intersects := false
	for name := range writes {
		intersects = intersects || g.nonNilReads[name]
	}
	if !intersects {
		return func() {}
	}
	leave := g.enterSequenceFacts()
	for name := range writes {
		delete(g.nonNilReads, name)
	}
	return leave
}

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

func factBodies(body *ast.BlockExpression) []*ast.BlockExpression {
	bodies := []*ast.BlockExpression{body}
	seen := map[*ast.BlockExpression]bool{body: true}
	for i := 0; i < len(bodies); i++ {
		ast.Walk(bodies[i], func(node ast.Node) bool {
			if expr, ok := node.(*ast.OrElseExpression); ok {
				if nested := nilHandlerScopes[expr].body; nested != nil && !seen[nested] {
					seen[nested] = true
					bodies = append(bodies, nested)
				}
			}
			return true
		})
	}
	return bodies
}

// An incoming fact cannot survive a backedge that can reassign the binding.
// Conditions/guards inside the loop can establish fresh per-iteration facts.
func (g *gen) enterLoopFacts(node ast.Node) func() {
	leave := g.enterSequenceFacts()
	g.forgetWrittenFacts(node, false)
	return leave
}

func (g *gen) enterConditionFacts(condition ast.Expression) func() {
	leave := g.enterSequenceFacts()
	g.noteNonNilCondition(condition, true)
	return leave
}
