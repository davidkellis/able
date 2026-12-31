package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitAssign(expr *ast.AssignmentExpression) error {
	if g.emitFiniteCallableWrite(expr) {
		return nil
	}
	if handled, err := g.emitUTF8SnapshotDeclaration(expr); handled || err != nil {
		return err
	}
	if handled, err := g.emitScalarDeclaration(expr); handled || err != nil {
		return err
	}
	if op, ok := compoundOp(expr.Operator); ok {
		return g.emitCompoundAssign(expr, op)
	}
	if discardAssign(expr) {
		if expr.Operator != ast.AssignmentAssign {
			return g.fail(expr, "discard assignment cannot declare")
		}
		// `_ = task` waits for the task and raises its failure (§12.3.3).
		typ, err := g.emitExpr(expr.Right)
		if err != nil {
			return err
		}
		g.discard(typ)
		return nil
	}
	if handled, err := g.emitPatternAssign(expr, false); handled || err != nil {
		return err
	}
	if index, ok := expr.Left.(*ast.IndexExpression); ok {
		if expr.Operator != ast.AssignmentAssign {
			return g.fail(expr, "array elements are updated with =")
		}
		return g.emitIndexAssign(index, expr.Right)
	}
	if handled, err := g.emitFieldAssign(expr); handled || err != nil {
		return err
	}
	var idName string
	switch left := expr.Left.(type) {
	case *ast.Identifier:
		idName = left.Name
	case *ast.TypedPattern:
		id, ok := left.Pattern.(*ast.Identifier)
		if !ok {
			return g.fail(expr, "assignment target must be a name")
		}
		idName = id.Name
	default:
		return g.fail(expr, "assignment target must be a name")
	}
	id := &ast.Identifier{Name: idName}
	switch expr.Operator {
	case ast.AssignmentDeclare, ast.AssignmentAssign:
	default:
		return g.fail(expr, "assignment %s is outside this prototype", expr.Operator)
	}
	b, ok := g.assignmentBinding(expr, id.Name)
	if !ok {
		return g.fail(expr, "%s", unknownName("unknown name "+id.Name, id.Name))
	}
	_, err := g.emitBindingAssignment(expr, b, false)
	return err
}

// Preserve the RHS before conversion into a union storage carrier. Assignment
// expressions expose the assigned value, not the set of other possible stores.
func (g *gen) emitBindingAssignment(expr *ast.AssignmentExpression, b binding, keep bool) (valType, error) {
	g.releaseLoopLocal(expr, b)
	if g.checkedBindingAssignmentNeeded(expr, b.typ) {
		return g.emitCheckedBindingAssignment(expr, b, keep)
	}
	if err := g.noteExpectedLambda(expr.Right, b.typ); err != nil {
		return valType{}, err
	}
	prev, had := g.hint, g.hinted
	if b.typ.kind == kindArray && b.typ.elem != nil {
		g.hint = b.typ
		g.hinted = true
	}
	typ, err := g.emitExpected(expr.Right, b.typ)
	g.hint, g.hinted = prev, had
	if err != nil {
		return valType{}, err
	}
	result := b.typ
	if keep {
		if typ.kind == kindNever {
			return typ, nil
		}
		if typ.kind == kindVoid {
			return valType{}, g.fail(expr, "assignment needs a value")
		}
		result = g.assignmentPayloadType(typ, b.typ)
		if err := g.coerce(typ, result, expr.Right); err != nil {
			return valType{}, err
		}
		typ = result
		g.duplicate(typ)
	}
	typ, err = g.fitUnion(typ, b.typ)
	if err != nil {
		return valType{}, err
	}
	if err := g.coerce(typ, b.typ, expr.Right); err != nil {
		return valType{}, err
	}
	if _, named := localFunctionDeclaration(expr); expr.Operator == ast.AssignmentDeclare && !named {
		g.freshHandlerCell(b)
	}
	g.store(b.slot, b.typ)
	if id, ok := expr.Left.(*ast.Identifier); ok {
		g.commitLocalVersion(expr, id.Name, b)
	}
	return result, nil
}
