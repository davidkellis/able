package graal

import (
	"math/big"

	"able/interpreter-go/pkg/ast"
)

// For an odd d, multiplication by its inverse modulo 2^64 maps every
// multiple of d to its quotient. An unsigned interval test then recognizes
// exactly those quotients representable by the original signed/unsigned input.
// The multiplication and bias intentionally wrap in the JVM carrier; no source
// arithmetic operation is removed except the remainder/equality themselves.
func divisibilityConstants(divisor uint64, unsigned bool) (inverse, bias, limit uint64) {
	modulus := new(big.Int).Lsh(big.NewInt(1), 64)
	d := new(big.Int).SetUint64(divisor)
	inverse = new(big.Int).ModInverse(d, modulus).Uint64()
	if unsigned {
		limit = (^uint64(0)) / divisor
	} else {
		bias = (uint64(1) << 63) / divisor
		limit = bias + (uint64(1)<<63-1)/divisor
	}
	return
}

func (g *gen) emitConstantDivisibility(expr *ast.BinaryExpression, left, right valType) (bool, error) {
	if expr.Operator != "==" && expr.Operator != "!=" {
		return false, nil
	}
	remainder, ok := expr.Left.(*ast.BinaryExpression)
	zero, zeroType, zeroFirst := expr.Right, right, false
	if !ok || remainder.Operator != "%" {
		remainder, ok = expr.Right.(*ast.BinaryExpression)
		zero, zeroType, zeroFirst = expr.Left, left, true
	}
	if !ok || remainder.Operator != "%" {
		return false, nil
	}
	value := integerLiteralValue(zero)
	divisor, literal := remainder.Right.(*ast.IntegerLiteral)
	if value == nil || value.Sign() != 0 || !literal || divisor.Value == nil || !divisor.Value.IsUint64() {
		return false, nil
	}
	d := divisor.Value.Uint64()
	if d <= 1 || d&1 == 0 {
		return false, nil
	}
	input, denominator, err := g.inferNumericOperands(remainder)
	if err != nil {
		return true, err
	}
	result := integerPromotion(input, denominator)
	if input.kind != kindLong || denominator.kind != kindLong || result.kind != kindLong || input.character || denominator.character {
		return false, nil
	}
	emitZero := func() error {
		if _, err := g.emitExpected(zero, zeroType); err != nil {
			return err
		}
		g.a.popLong()
		return nil
	}
	if zeroFirst {
		if err := emitZero(); err != nil {
			return true, err
		}
	}
	if _, err := g.emitExpected(remainder.Left, input); err != nil {
		return true, err
	}
	// Keep literal type/range validation, including explicit narrow suffixes.
	if _, err := g.emitExpected(remainder.Right, denominator); err != nil {
		return true, err
	}
	g.a.popLong()
	inverse, bias, limit := divisibilityConstants(d, result.unsigned)
	g.a.lconst(int64(inverse))
	g.a.lmul()
	if bias != 0 {
		g.a.lconst(int64(bias))
		g.a.ladd()
	}
	g.a.lconst(int64(limit))
	g.a.invoke(0xb8, "java/lang/Long", "compareUnsigned", "(JJ)I", false)
	op := byte(0x9e) // ifle: inverse product lies inside the quotient interval.
	if expr.Operator == "!=" {
		op = 0x9d
	}
	if err := g.emitBoolFromBranch(op); err != nil {
		return true, err
	}
	if !zeroFirst {
		if err := emitZero(); err != nil {
			return true, err
		}
	}
	return true, nil
}
