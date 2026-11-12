package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) scanFieldAssignmentValue(member *ast.MemberAccessExpression, rhs ast.Expression) error {
	if g.openFieldTarget(member) {
		if _, err := g.openFieldName(member); err != nil {
			return err
		}
		return g.scanExpr(rhs)
	}
	owner, err := g.inferType(member.Object)
	if err != nil {
		return err
	}
	target, err := g.fieldAssignmentStorageType(owner, member)
	if err != nil {
		return err
	}
	saved, hinted := g.hint, g.hinted
	g.hint, g.hinted = target, true
	defer func() { g.hint, g.hinted = saved, hinted }()
	if err := g.noteExpectedLambda(rhs, target); err != nil {
		return err
	}
	return g.scanExpr(rhs)
}

func (g *gen) fieldAssignmentStorageType(owner valType, member *ast.MemberAccessExpression) (valType, error) {
	if owner.kind == kindArray {
		return g.arrayMetadataFieldType(member)
	}
	layout := g.layoutByClass(owner.class)
	if owner.kind != kindStruct || layout == nil {
		return valType{}, g.fail(member, "field assignment requires a struct")
	}
	field, err := g.memberValueField(owner, layout, member.Member)
	return field.typ, err
}
