package graal

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

// A strict bound proves that a unit step toward it cannot overflow: with i < n
// no number lies between i + 1 and n, and the counter's type holds n.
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
	if node == nil || strings.HasPrefix(op, provenNarrow) && unrolledByJIT(condition) {
		return
	}
	previous := g.provenIntegerSteps
	g.provenIntegerSteps = make(map[ast.Node]string, len(previous)+1)
	for node, op := range previous {
		g.provenIntegerSteps[node] = op
	}
	g.provenIntegerSteps[node] = op
}

// unrolledByJIT reports a loop that counts to a small number. Graal writes
// all its rounds out (at most 600, FullUnrollMaxIterations) and calculates the
// counter and its check while doing so. Leaving the check out gains nothing
// there, but changes what Graal unrolls: sudoku took 14% more cycles. The
// builder of executables does not depend on it.
func unrolledByJIT(condition *ast.BinaryExpression) bool {
	if nativeImage {
		return false
	}
	for _, bound := range []ast.Expression{condition.Left, condition.Right} {
		if value := integerLiteralValue(bound); value != nil && value.IsInt64() && value.Int64() >= -600 && value.Int64() <= 600 {
			return true
		}
	}
	return false
}

// provenStep marks a proof for a step of a variable of typ.
func provenStep(op string, typ valType) string {
	if typ.same(longType()) {
		return op
	}
	return provenNarrow + op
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
	if node, proof := g.proveBoundedStep(body, condition.Left, condition.Right, op); node != nil {
		return node, proof
	}
	if op == "+" {
		op = "-"
	} else {
		op = "+"
	}
	return g.proveBoundedStep(body, condition.Right, condition.Left, op)
}

func (g *gen) proveBoundedStep(body *ast.BlockExpression, counter, bound ast.Expression, op string) (ast.Node, string) {
	id, ok := counter.(*ast.Identifier)
	if !ok {
		return nil, ""
	}
	local, ok := g.lookupBinding(id.Name)
	if !ok || !g.boundWithin(bound, local.typ) {
		return nil, ""
	}
	return g.proveUnitStep(body, counter, op), provenStep(op, local.typ)
}

func (g *gen) proveUnitStep(body *ast.BlockExpression, counter ast.Expression, op string) ast.Node {
	id, ok := counter.(*ast.Identifier)
	if !ok {
		return nil
	}
	binding, ok := g.lookupBinding(id.Name)
	if !ok || binding.slot < 0 || !steppedType(binding.typ) {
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

// steppedType reports the types whose additions can leave out their check.
func steppedType(typ valType) bool {
	return typ.kind == kindLong && typ.integer() && !typ.character && (typ.bits() < 64 || !typ.unsigned)
}

// boundWithin reports a literal or variable whose every value typ holds.
func (g *gen) boundWithin(bound ast.Expression, typ valType) bool {
	if !steppedType(typ) {
		return false
	}
	if value := integerLiteralValue(bound); value != nil {
		return integerFits(value, typ)
	}
	id, ok := bound.(*ast.Identifier)
	if !ok {
		return false
	}
	binding, ok := g.lookupBinding(id.Name)
	if !ok || !steppedType(binding.typ) {
		return false
	}
	if binding.typ.unsigned == typ.unsigned {
		return binding.typ.bits() <= typ.bits()
	}
	return binding.typ.unsigned && binding.typ.bits() < typ.bits()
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
