package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) openIndexAssignment(target *ast.IndexExpression) bool {
	if g.openIndexReceiver(target) {
		return true
	}
	owner, err := g.inferType(target.Object)
	return err == nil && owner.kind == kindNever
}

func (g *gen) emitOpenIndexAssignment(target *ast.IndexExpression, rhs ast.Expression, keep bool) error {
	for i, operand := range []ast.Expression{rhs, target.Object, target.Index} {
		if typ, err := g.inferType(operand); err == nil && typ.kind == kindNever {
			_, err := g.emitTransferExpr(operand)
			return err
		}
		if err := g.emitBoundaryValue(operand); err != nil {
			return err
		}
		if i == 1 {
			g.a.invoke(0xb6, fieldValueClass, "valueView", "()"+fieldValueType().descriptor(), true)
		}
	}
	_, err := g.emitKernelOperation(func() (valType, error) {
		g.a.iconst(boolInt(g.inDynamicRealm()))
		g.a.invoke(0xb8, fieldValueClass, "assign", methodDesc([]valType{fieldValueType(), fieldValueType(), fieldValueType(), boolType()}, fieldValueType()), false)
		return dynamicValueType(), nil
	})
	if err == nil {
		if keep {
			g.a.invoke(0xb6, fieldValueClass, "asOutcome", "()"+fieldValueType().descriptor(), true)
		} else {
			g.a.popCat1()
		}
	}
	return err
}
