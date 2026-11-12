package graal

import "able/interpreter-go/pkg/ast"

// Euclidean remainder by a positive power of two is a bit mask for every
// signed or unsigned input, including negative signed minima. Preserve both
// operand emissions so literal fit checks and source errors still occur.
func (g *gen) emitPowerOfTwoRemainder(expr *ast.BinaryExpression, left, right, result valType) (valType, bool, error) {
	if expr.Operator != "%" || left.kind != kindLong || right.kind != kindLong || result.kind != kindLong {
		return valType{}, false, nil
	}
	constant, ok := expr.Right.(*ast.IntegerLiteral)
	if !ok || constant.Value == nil || !constant.Value.IsUint64() {
		return valType{}, false, nil
	}
	divisor := constant.Value.Uint64()
	if divisor == 0 || divisor&(divisor-1) != 0 {
		return valType{}, false, nil
	}
	if _, err := g.emitExpected(expr.Left, left); err != nil {
		return valType{}, true, err
	}
	if _, err := g.emitExpected(expr.Right, right); err != nil {
		return valType{}, true, err
	}
	g.a.popLong()
	g.a.lconst(int64(divisor - 1))
	g.a.land()
	return result, true, nil
}
