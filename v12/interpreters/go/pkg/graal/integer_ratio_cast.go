package graal

import "able/interpreter-go/pkg/ast"

// `(a / k) as i64` divides two integers as f64 and truncates the quotient. For
// a literal k >= 2 that is the JVM's integer division whenever |a| <= 2^52
// (Numerics.truncatedQuotient has the proof and handles the other values), and
// the quotient fits every signed type at least as wide as a's.
func (g *gen) emitTruncatedQuotient(expr *ast.TypeCastExpression, target valType) (bool, error) {
	ratio, ok := expr.Expression.(*ast.BinaryExpression)
	if !ok || expr.Optional || ratio.Operator != "/" || containsPlaceholder(ratio) || !signedInteger(target) {
		return false, nil
	}
	divisor := integerLiteralValue(ratio.Right)
	if divisor == nil || !divisor.IsInt64() || divisor.Int64() < 2 || integerLiteralValue(ratio.Left) != nil {
		return false, nil
	}
	left, err := g.inferType(ratio.Left)
	if err != nil || !signedInteger(left) || left.bits() > target.bits() || !integerFits(divisor, left) {
		return false, nil
	}
	if typ, err := g.inferType(ratio); err != nil || !typ.same(doubleType()) {
		return false, nil
	}
	got, err := g.emitExpected(ratio.Left, left)
	if err != nil {
		return true, err
	}
	if err := g.coerce(got, left, ratio.Left); err != nil {
		return true, err
	}
	g.a.lconst(divisor.Int64())
	if left.bits() <= 32 { // never near 2^52
		g.a.ldiv()
		return true, nil
	}
	g.a.invoke(0xb8, "able/prog/Numerics", "truncatedQuotient", "(JJ)J", false)
	return true, nil
}

func signedInteger(typ valType) bool {
	return typ.kind == kindLong && typ.integer() && !typ.character && !typ.unsigned
}
