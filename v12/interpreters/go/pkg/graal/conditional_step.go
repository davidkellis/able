package graal

import "able/interpreter-go/pkg/ast"

// conditionalStep recognises `if c { x = x + k }` (also `-`, `+=` and `-=`)
// without an else, where k is an integer literal, and returns x, the operation
// and k.
func conditionalStep(expr *ast.IfExpression) (*ast.AssignmentExpression, string, *ast.IntegerLiteral) {
	if expr.ElseBody != nil || len(expr.ElseIfClauses) != 0 || expr.IfBody == nil || len(expr.IfBody.Body) != 1 {
		return nil, "", nil
	}
	assign, ok := expr.IfBody.Body[0].(*ast.AssignmentExpression)
	if !ok {
		return nil, "", nil
	}
	target, ok := assign.Left.(*ast.Identifier)
	if !ok {
		return nil, "", nil
	}
	op, right := "", assign.Right
	switch assign.Operator {
	case ast.AssignmentAdd:
		op = "+"
	case ast.AssignmentSub:
		op = "-"
	case ast.AssignmentAssign:
		sum, ok := right.(*ast.BinaryExpression)
		if !ok || sum.Operator != "+" && sum.Operator != "-" {
			return nil, "", nil
		}
		if term, ok := sum.Left.(*ast.Identifier); !ok || term.Name != target.Name {
			return nil, "", nil
		}
		op, right = sum.Operator, sum.Right
	}
	step, ok := right.(*ast.IntegerLiteral)
	if op == "" || !ok {
		return nil, "", nil
	}
	return assign, op, step
}

// emitConditionalStep lowers a conditional integer step as `x = x + (c ? k : 0)`.
// Adding zero never overflows, so the checked addition behaves the same, but
// it leaves the branch: a JIT turns the choice of a constant into a conditional
// move, and cannot do so around an operation that may raise.
func (g *gen) emitConditionalStep(expr *ast.IfExpression) (bool, error) {
	assign, op, step := conditionalStep(expr)
	if assign == nil {
		return false, nil
	}
	if state := g.localVersions; state != nil {
		if _, planned := state.writes[assign]; planned {
			return false, nil
		}
	}
	simple := true // the condition neither binds nor changes a name itself
	ast.Walk(expr.IfCondition, func(node ast.Node) bool {
		if _, ok := node.(*ast.AssignmentExpression); ok {
			simple = false
		}
		return simple
	})
	if !simple {
		return false, nil
	}
	name := assign.Left.(*ast.Identifier).Name
	b, ok := g.lookupBinding(name)
	if !ok || b.typ.kind != kindLong || b.typ.character || g.checkedBindingAssignmentNeeded(assign, b.typ) {
		return false, nil
	}
	// A variable shared with a closure or task must not see an extra write.
	if _, cell := g.cellSlot(b.slot); cell {
		return false, nil
	}
	if typ, err := g.integerLiteralType(step); err != nil || step.IntegerType != nil && !typ.same(b.typ) {
		return false, nil
	}
	if err := g.emitCondition(expr.IfCondition); err != nil {
		return true, err
	}
	defer g.source(assign)()
	zero, join := g.fresh("step_zero"), g.fresh("step_end")
	g.a.ifBranch(0x99, zero)
	prefix := append([]vinfo(nil), g.a.stack...)
	g.load(b.slot, b.typ)
	if _, err := g.emitExpected(step, b.typ); err != nil {
		return true, err
	}
	g.a.gotoLabel(join)
	g.a.setStack(prefix)
	g.a.label(zero)
	g.load(b.slot, b.typ)
	g.a.lconst(0)
	g.a.label(join)
	if _, err := g.emitLoadedInteger(op, b.typ, assign); err != nil {
		return true, err
	}
	g.store(b.slot, b.typ)
	return true, nil
}
