package graal

import "able/interpreter-go/pkg/ast"

// countOperator reports the operators whose right operand is a count: it
// keeps its own type and the result has the left operand's (spec 6.3.2).
func countOperator(op string) bool {
	return op == ".<<" || op == ".>>" || op == "^"
}

// emitIntegerPower evaluates `base ^ exponent` in the base's type. Any
// integer exponent is reduced to a non-negative long first.
func (g *gen) emitIntegerPower(expr *ast.BinaryExpression, base, exponent valType) (valType, error) {
	if _, err := g.emitExpected(expr.Left, base); err != nil {
		return valType{}, err
	}
	previous, hinted := g.hint, g.hinted
	g.hinted = false
	got, err := g.emitExpected(expr.Right, exponent)
	g.hint, g.hinted = previous, hinted
	if err != nil {
		return valType{}, err
	}
	switch {
	case got.kind == kindWide:
		g.a.iconst(boolInt(got.unsigned))
		g.a.invoke(0xb8, wideClass, "exponent", "("+wideDesc+"Z)J", false)
	case got.unsigned && got.bits() == 64:
		g.a.invoke(0xb8, wideClass, "exponent", "(J)J", false)
	}
	if base.kind != kindWide && !(base.unsigned && base.bits() == 64) {
		g.emitPow()
		g.checkIntegerRange(base)
		return base, nil
	}
	return g.emitNumericOperation(func() (valType, error) {
		if base.kind != kindWide {
			g.a.invoke(0xb8, wideClass, "powUnsigned", "(JJ)J", false)
			return base, nil
		}
		g.a.iconst(boolInt(base.unsigned))
		g.a.invoke(0xb8, wideClass, "pow", "("+wideDesc+"JZ)"+wideDesc, false)
		return base, nil
	})
}
