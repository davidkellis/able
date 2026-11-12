package graal

import "able/interpreter-go/pkg/ast"

// Primitive leaves keep their native lowerer. Only its unmatched receiver path
// asks the actual producer for an ordinary nominal protocol invocation.
func (g *gen) emitOpenBinaryFallback(expr *ast.BinaryExpression, literals [2]bool) error {
	for i, operand := range []ast.Expression{expr.Left, expr.Right} {
		if literals[i] {
			if err := g.emitBoundaryValue(operand); err != nil {
				return err
			}
		} else {
			g.a.aload(i)
		}
	}
	g.a.ldcString(expr.Operator)
	g.a.invoke(0xb8, fieldValueClass, "binary", "("+fieldValueType().descriptor()+fieldValueType().descriptor()+"Ljava/lang/String;)"+fieldValueType().descriptor(), false)
	g.emitOpenOperatorResult(expr.Operator)
	return nil
}

func (g *gen) emitOpenUnaryFallback(expr *ast.UnaryExpression) {
	g.a.aload(0)
	name := "neg"
	if expr.Operator == ast.UnaryOperatorBitNot {
		name = "not"
	}
	g.a.ldcString(name)
	g.a.invoke(0xb8, fieldValueClass, "unary", "("+fieldValueType().descriptor()+"Ljava/lang/String;)"+fieldValueType().descriptor(), false)
	g.emitOpenOperatorResult(string(expr.Operator))
}

func (g *gen) emitOpenOperatorResult(op string) {
	success := g.fresh("operator_result")
	g.a.dup()
	g.a.ifNonNull(success)
	g.a.popCat1()
	g.dynamicOperatorFailure(op)
	g.a.setStack([]vinfo{fieldValueType().vinfo()})
	g.a.label(success)
	g.a.areturn()
}
