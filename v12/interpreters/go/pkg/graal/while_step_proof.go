package graal

import "able/interpreter-go/pkg/ast"

// A strict signed bound proves that a unit step toward it cannot overflow.
// Keep this proof local to one body: no result caching or unchecked arithmetic
// is permitted for other expressions, even when they use the same binding.
func (g *gen) enterWhileStepProof(loop *ast.WhileLoop) func() {
	previous := g.provenIntegerSteps
	previousOpen := g.openIntegerSteps
	g.enterOpenWhileStep(loop)
	if condition, ok := loop.Condition.(*ast.BinaryExpression); ok && loop.Body != nil {
		g.addStepProof(loop.Body, condition, condition.Operator)
	}
	return func() { g.provenIntegerSteps = previous; g.openIntegerSteps = previousOpen }
}

// enterLoopStepProof is the same proof for a loop that starts by leaving when
// the counter reaches its bound: `loop { if i >= n { break } ... }` runs the
// rest of its body under the condition of `while i < n`.
func (g *gen) enterLoopStepProof(loop *ast.LoopExpression) func() {
	previous := g.provenIntegerSteps
	if len(loop.Body.Body) != 0 {
		if exit, ok := loop.Body.Body[0].(*ast.IfExpression); ok && len(exit.ElseIfClauses) == 0 && exit.ElseBody == nil && leavesLoop(exit.IfBody) {
			if condition, ok := exit.IfCondition.(*ast.BinaryExpression); ok {
				g.addStepProof(loop.Body, condition, map[string]string{">=": "<", "<=": ">"}[condition.Operator])
			}
		}
	}
	return func() { g.provenIntegerSteps = previous }
}

// leavesLoop reports a block that ends by leaving the innermost loop.
func leavesLoop(body *ast.BlockExpression) bool {
	if body == nil || len(body.Body) == 0 {
		return false
	}
	switch body.Body[len(body.Body)-1].(type) {
	case *ast.BreakStatement, *ast.ReturnStatement:
		return true
	}
	return false
}

func (g *gen) addStepProof(body *ast.BlockExpression, condition *ast.BinaryExpression, operator string) {
	node, op := g.proveConditionStep(body, condition, operator)
	if node == nil {
		return
	}
	previous := g.provenIntegerSteps
	g.provenIntegerSteps = make(map[ast.Node]string, len(previous)+1)
	for node, op := range previous {
		g.provenIntegerSteps[node] = op
	}
	g.provenIntegerSteps[node] = op
}

// proveConditionStep finds the step that `left operator right` bounds.
func (g *gen) proveConditionStep(body *ast.BlockExpression, condition *ast.BinaryExpression, operator string) (ast.Node, string) {
	if operator != "<" && operator != ">" {
		return nil, ""
	}
	op := "+"
	if operator == ">" {
		op = "-"
	}
	if node := g.proveBoundedStep(body, condition.Left, condition.Right, op); node != nil {
		return node, op
	}
	if op == "+" {
		op = "-"
	} else {
		op = "+"
	}
	return g.proveBoundedStep(body, condition.Right, condition.Left, op), op
}

func (g *gen) proveBoundedStep(body *ast.BlockExpression, counter, bound ast.Expression, op string) ast.Node {
	if !g.signedLongBound(bound) {
		return nil
	}
	return g.proveUnitStep(body, counter, op)
}

func (g *gen) proveUnitStep(body *ast.BlockExpression, counter ast.Expression, op string) ast.Node {
	id, ok := counter.(*ast.Identifier)
	if !ok {
		return nil
	}
	binding, ok := g.lookupBinding(id.Name)
	if !ok || binding.slot < 0 || !binding.typ.same(longType()) {
		return nil
	}
	if _, captured := g.cellSlot(binding.slot); captured {
		return nil
	}
	var candidate ast.Node
	for _, statement := range body.Body {
		left, binary, rhs := linearAssignmentBinary(statement)
		if left == nil || left.Name != id.Name || binary.Operator != op {
			continue
		}
		candidate = binary
		value := integerLiteralValue(rhs)
		if value == nil || !value.IsInt64() || value.Int64() != 1 {
			candidate = nil
		}
	}
	if candidate == nil {
		return nil
	}
	writes, barrier := 0, false
	ast.Walk(body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FunctionDefinition, *ast.LambdaExpression:
			barrier = barrier || deferredMentionsLoopBindings(node, id.Name)
			return false
		case *ast.IteratorLiteral, *ast.SpawnExpression:
			barrier = true
			return false
		}
		if assignment, ok := node.(*ast.AssignmentExpression); ok {
			ast.Walk(assignment.Left, func(target ast.Node) bool {
				if target, ok := target.(*ast.Identifier); ok && target.Name == id.Name {
					writes++
				}
				return true
			})
		}
		return true
	})
	if barrier || writes != 1 {
		return nil
	}
	return candidate
}

func (g *gen) signedLongBound(bound ast.Expression) bool {
	if value := integerLiteralValue(bound); value != nil {
		return value.IsInt64()
	}
	id, ok := bound.(*ast.Identifier)
	if !ok {
		return false
	}
	binding, ok := g.lookupBinding(id.Name)
	return ok && binding.typ.integer() && !binding.typ.character &&
		binding.typ.kind == kindLong && (binding.typ.bits() < 64 || !binding.typ.unsigned)
}

// Capture slots exclude escaping locals. This syntax check also rejects direct
// references before capture allocation and keeps deferred writes out of the
// current loop's write count. Resolved bindings have distinct lexical names.
func deferredMentionsLoopBindings(node ast.Node, names ...string) bool {
	found := false
	ast.Walk(node, func(child ast.Node) bool {
		if id, ok := child.(*ast.Identifier); ok {
			for _, name := range names {
				if id.Name == name {
					found = true
					return false
				}
			}
		}
		return !found
	})
	return found
}
