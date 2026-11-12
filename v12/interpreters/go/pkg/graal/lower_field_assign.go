package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitFieldAssign(expr *ast.AssignmentExpression) (bool, error) {
	return g.emitFieldAssignValue(expr, false)
}

func (g *gen) emitFieldAssignValue(expr *ast.AssignmentExpression, wantValue bool) (bool, error) {
	if implicit, ok := expr.Left.(*ast.ImplicitMemberExpression); ok {
		if implicit.Member == nil {
			return true, g.fail(expr, "implicit member is missing a name")
		}
		copied := *expr
		copied.Left = &ast.MemberAccessExpression{Object: &ast.Identifier{Name: "self"}, Member: implicit.Member}
		return g.emitFieldAssignValue(&copied, wantValue)
	}
	mem, ok := expr.Left.(*ast.MemberAccessExpression)
	if !ok {
		return false, nil
	}
	if expr.Operator != ast.AssignmentAssign {
		return true, g.fail(expr, "struct fields are updated with =")
	}
	if g.openFieldTarget(mem) {
		return true, g.emitOpenFieldAssignment(mem, expr.Right, wantValue)
	}
	obj, err := g.inferType(mem.Object)
	if err != nil {
		return true, err
	}
	if obj.kind == kindArray {
		return true, g.emitArrayMetadataAssignment(mem, expr.Right, obj, wantValue)
	}
	if obj.kind != kindStruct {
		return true, g.fail(mem, "field access requires a struct")
	}
	layout := g.layoutByClass(obj.class)
	if layout == nil {
		return true, g.fail(mem, "unknown struct value")
	}
	field, err := g.memberValueField(obj, layout, mem.Member)
	if err != nil {
		return true, err
	}
	if value, err := g.inferType(expr.Right); err == nil && value.kind == kindNever {
		_, err := g.emitTransferExpr(expr.Right)
		return true, err
	}
	if g.checkedAssignmentNeeded(expr.Right, field.typ) {
		return true, g.emitCheckedFieldAssignment(mem, expr.Right, layout, field, wantValue)
	}
	got, err := g.emitExpected(expr.Right, field.typ)
	if err != nil {
		return true, err
	}
	if wantValue {
		logical := g.assignmentPayloadType(got, field.typ)
		if err := g.coerce(got, logical, expr.Right); err != nil {
			return true, err
		}
		g.duplicate(logical)
		got = logical
	}
	if err := g.coerce(got, field.typ, expr.Right); err != nil {
		return true, err
	}

	// The RHS (including conversions) precedes receiver evaluation, spec 5.3.
	if _, err := g.emitExpr(mem.Object); err != nil {
		return true, err
	}
	if field.typ.slots() == 2 {
		g.a.dupX2()
		g.a.popCat1()
	} else {
		g.a.swap()
	}
	g.putStructField(layout.className, field.name, field.typ)
	return true, nil
}
