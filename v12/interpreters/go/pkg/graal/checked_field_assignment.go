package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) checkedFieldAssignmentType(member *ast.MemberAccessExpression, rhs ast.Expression) bool {
	if !g.inDynamicRealm() || g.openFieldTarget(member) {
		return false
	}
	owner, err := g.inferType(member.Object)
	if err != nil || owner.kind != kindStruct {
		return false
	}
	layout := g.layoutByClass(owner.class)
	if layout == nil {
		return false
	}
	field, err := g.memberValueField(owner, layout, member.Member)
	return err == nil && g.checkedAssignmentNeeded(rhs, field.typ)
}

func (g *gen) emitCheckedFieldAssignment(member *ast.MemberAccessExpression, rhs ast.Expression, layout *structLayout, field structField, keep bool) error {
	var receiver binding
	return g.emitCheckedAssignment(rhs, field.typ, keep, true, func() error {
		typ, err := g.emitExpr(member.Object)
		if err != nil {
			return err
		}
		receiver = g.allocDynamicCallStage(typ)
		g.store(receiver.slot, receiver.typ)
		return nil
	}, func(converted binding) error {
		g.load(receiver.slot, receiver.typ)
		g.load(converted.slot, converted.typ)
		g.putStructField(layout.className, field.name, field.typ)
		return nil
	})
}
