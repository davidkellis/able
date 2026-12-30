package graal

import "able/interpreter-go/pkg/ast"

// Using i as an Array index bounds it. `xs.get(i)!` completes only when i is an
// element's index and `xs.write_slot(i, v)` only when the Array can hold that
// many elements, so i + 1 and i - 1 then fit i32 and i64 whatever becomes of the
// Array. `xs.read_slot(i)` raises only for a negative i (past the end it yields
// a zero value), which bounds i - 1 alone.
//
// enterAccessStepProof records the step stmts[at] when a statement before it in
// the same list used that index and neither it nor anything between assigns the
// variable. Statements of one list run in order: reaching the step means the
// access completed.
func (g *gen) enterAccessStepProof(stmts []ast.Statement, at int) func() {
	name, step, amount := linearAssignmentBinary(stmts[at])
	if at == 0 || name == nil || step.Operator != "+" && step.Operator != "-" {
		return func() {}
	}
	value := integerLiteralValue(amount)
	if value == nil || !value.IsInt64() || value.Int64() != 1 || !g.stableIndexLocal(name.Name) {
		return func() {}
	}
	for i := at - 1; i >= 0; i-- {
		if assigns(stmts[i], name.Name) {
			break
		}
		if !mentionsPlaceholder(stmts[i]) && g.boundsIndex(stmts[i], name.Name, step.Operator) {
			previous := g.provenIntegerSteps
			g.provenIntegerSteps = make(map[ast.Node]string, len(previous)+1)
			for node, op := range previous {
				g.provenIntegerSteps[node] = op
			}
			g.provenIntegerSteps[step] = step.Operator
			if local, _ := g.lookupBinding(name.Name); !local.typ.same(longType()) {
				g.provenIntegerSteps[step] = provenI32 + step.Operator
			}
			return func() { g.provenIntegerSteps = previous }
		}
	}
	return func() {}
}

// provenI32 marks proofs that hold for an i32 result, not only for i64.
const provenI32 = "i32"

func mentionsPlaceholder(node ast.Node) bool {
	found := false
	ast.Walk(node, func(child ast.Node) bool {
		_, placeholder := child.(*ast.PlaceholderExpression)
		found = found || placeholder
		return !found
	})
	return found
}

// stableIndexLocal reports an i32 or i64 local that no closure, task or
// iterator of the function mentions: only the function's own statements,
// which assigns inspects, can change it.
func (g *gen) stableIndexLocal(name string) bool {
	local, ok := g.lookupBinding(name)
	if !ok || local.slot < 0 || !local.typ.same(longType()) && !local.typ.same(integerType(32, false)) {
		return false
	}
	if _, captured := g.cellSlot(local.slot); captured || g.fn == nil || g.fn.fn == nil || g.fn.fn.Body == nil {
		return false
	}
	stable := true
	ast.Walk(g.fn.fn.Body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression:
			stable = stable && !deferredMentionsLoopBindings(node, name)
			return false
		}
		return stable
	})
	return stable
}

// assigns reports whether node contains an assignment to the named local.
func assigns(node ast.Node, name string) bool {
	found := false
	ast.Walk(node, func(child ast.Node) bool {
		if assignment, ok := child.(*ast.AssignmentExpression); ok && !found {
			found = deferredMentionsLoopBindings(assignment.Left, name)
		}
		return !found
	})
	return found
}

// boundsIndex reports whether completing node always includes an access that
// bounds the named index for a unit step by op. It follows only operands that
// are always evaluated.
func (g *gen) boundsIndex(node ast.Node, name, op string) bool {
	switch n := node.(type) {
	case *ast.AssignmentExpression:
		return g.boundsIndex(n.Right, name, op)
	case *ast.IfExpression:
		return g.boundsIndex(n.IfCondition, name, op)
	case *ast.BinaryExpression:
		if isPipe(n.Operator) {
			return false
		}
		return g.boundsIndex(n.Left, name, op) || n.Operator != "&&" && n.Operator != "||" && g.boundsIndex(n.Right, name, op)
	case *ast.UnaryExpression:
		return g.boundsIndex(n.Operand, name, op)
	case *ast.TypeCastExpression:
		return !n.Optional && g.boundsIndex(n.Expression, name, op)
	case *ast.UnwrapExpression:
		return g.optionalBoundsIndex(n.Expression, name, op)
	case *ast.PropagationExpression:
		return g.optionalBoundsIndex(n.Expression, name, op)
	case *ast.FunctionCall:
		if member, ok := n.Callee.(*ast.MemberAccessExpression); ok {
			if member.Safe {
				return false
			}
			if indexArgument(n, name) && (op == "-" && g.kernelArrayCall(n, "read_slot") || g.kernelArrayCall(n, "write_slot")) {
				return true
			}
			if g.boundsIndex(member.Object, name, op) {
				return true
			}
		}
		for _, argument := range n.Arguments {
			if g.boundsIndex(argument, name, op) {
				return true
			}
		}
	}
	return false
}

// optionalBoundsIndex is boundsIndex for the operand of `!` or `!!`:
// `xs.get(i)` is nil when i is not an element's index.
func (g *gen) optionalBoundsIndex(expr ast.Expression, name, op string) bool {
	if call, ok := expr.(*ast.FunctionCall); ok && indexArgument(call, name) && g.kernelArrayCall(call, "get") {
		return true
	}
	return g.boundsIndex(expr, name, op)
}

func indexArgument(call *ast.FunctionCall, name string) bool {
	if len(call.Arguments) == 0 {
		return false
	}
	id, ok := call.Arguments[0].(*ast.Identifier)
	return ok && id.Name == name
}
