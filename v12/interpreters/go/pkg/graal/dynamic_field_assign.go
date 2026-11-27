package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) openFieldTarget(member *ast.MemberAccessExpression) bool {
	if g.inDynamicRealm() && g.directDynamicResult(member.Object) {
		return true
	}
	value, err := g.inferType(member.Object)
	return err == nil && g.openFieldReceiver(value)
}

func (g *gen) emitOpenFieldAssignment(member *ast.MemberAccessExpression, rhs ast.Expression, wantValue bool) error {
	name, err := g.openFieldName(member)
	if err != nil {
		return err
	}
	if value, err := g.inferType(rhs); err == nil && value.kind == kindNever {
		_, err := g.emitTransferExpr(rhs)
		return err
	}
	// Preserve the raw RHS until the actual field contract is known. In
	// particular, observing a Future here could deadlock receiver evaluation.
	if err := g.emitBoundaryValue(rhs); err != nil {
		return err
	}
	owner, err := g.emitExpectedRaw(member.Object, fieldValueType())
	if err != nil {
		return err
	}
	if err := g.emitSemanticValue(owner); err != nil {
		return err
	}
	_, err = g.emitKernelOperation(func() (valType, error) {
		g.a.ldcString(name)
		g.a.iconst(boolInt(g.inDynamicRealm()))
		g.a.invoke(0xb8, fieldValueClass, "assignField", methodDesc([]valType{fieldValueType(), fieldValueType(), stringType(), boolType()}, fieldValueType()), false)
		return dynamicValueType(), nil
	})
	if err == nil {
		if wantValue {
			g.a.invoke(0xb6, fieldValueClass, "asOutcome", "()"+fieldValueType().descriptor(), true)
		} else {
			g.a.popCat1()
		}
	}
	return err
}
