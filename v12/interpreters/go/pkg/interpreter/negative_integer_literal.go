package interpreter

import (
	"math/big"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// The magnitude of a signed minimum is one above the positive maximum. Its
// unary-minus literal is nevertheless representable; no positive value needs
// to be constructed first. Other expressions retain normal overflow checks.
// An unsuffixed literal uses the carrier the checker selected for it
// (spec 6.1.1: `n: i8 := -128`).
func (i *Interpreter) signedMinimumLiteral(expr *ast.UnaryExpression) (runtime.Value, bool) {
	if expr == nil || expr.Operator != "-" {
		return nil, false
	}
	literal, ok := expr.Operand.(*ast.IntegerLiteral)
	if !ok || literal.Value == nil {
		return nil, false
	}
	var suffix runtime.IntegerType
	if literal.IntegerType != nil {
		suffix = runtime.IntegerType(*literal.IntegerType)
	} else if carrier := i.contextualNumericLiteralCarrier(literal); carrier != "" {
		suffix = runtime.IntegerType(carrier)
	} else {
		return nil, false
	}
	info, err := getIntegerInfo(suffix)
	if err != nil || !info.signed {
		return nil, false
	}
	negative := new(big.Int).Neg(literal.Value)
	if negative.Cmp(info.min) != 0 {
		return nil, false
	}
	return runtime.NewBigIntValue(negative, suffix), true
}
