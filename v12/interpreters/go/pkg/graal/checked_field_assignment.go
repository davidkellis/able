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
	return g.emitCheckedAssignment(rhs, field.typ, keep, func(converted binding) error {
		// Conversion precedes receiver evaluation, including Future observation.
		if _, err := g.emitExpr(member.Object); err != nil {
			return err
		}
		g.load(converted.slot, converted.typ)
		g.putStructField(layout.className, field.name, field.typ)
		return nil
	})
}
