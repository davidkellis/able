package interpreter

import (
	"fmt"
	"math"
	"math/big"
	"strings"

	"able/interpreter-go/pkg/runtime"
)

// ApplyBinaryOperatorFast performs a best-effort operator evaluation without invoking interpreter dispatch.
// It returns handled=false when it cannot safely evaluate the operation.
func ApplyBinaryOperatorFast(op string, left runtime.Value, right runtime.Value) (runtime.Value, bool, error) {
	rawOp := op
	op, dotted := normalizeOperator(op)
	rawLeft := unwrapInterfaceValue(left)
	rawRight := unwrapInterfaceValue(right)
	rawLeft = unwrapFastBinaryScalarValue(rawLeft)
	rawRight = unwrapFastBinaryScalarValue(rawRight)

	if isRatioValue(rawLeft) || isRatioValue(rawRight) {
		return nil, false, nil
	}

	switch op {
	case "+", "-", "*", "^":
		if op == "^" && dotted {
			if isIntegerValue(rawLeft) && isIntegerValue(rawRight) {
				val, err := evaluateBitwise(op, rawLeft, rawRight)
				return val, true, err
			}
			return nil, false, nil
		}
		if op == "+" {
			if ls, ok := stringFromValue(rawLeft); ok {
				if rs, ok := stringFromValue(rawRight); ok {
					return runtime.StringValue{Val: ls + rs}, true, nil
				}
				return nil, false, nil
			}
			if _, ok := stringFromValue(rawRight); ok {
				return nil, false, nil
			}
		}
		if isNumericValue(rawLeft) && isNumericValue(rawRight) {
			val, err := evaluateArithmeticFast(op, rawLeft, rawRight)
			return val, true, err
		}
		return nil, false, nil
	case "/":
		if isNumericValue(rawLeft) && isNumericValue(rawRight) {
			val, err := evaluateDivisionFast(rawLeft, rawRight)
			return val, true, err
		}
		return nil, false, nil
	case "//", "%":
		if isIntegerValue(rawLeft) && isIntegerValue(rawRight) {
			val, err := evaluateDivModFast(op, rawLeft, rawRight)
			return val, true, err
		}
		return nil, false, nil
	case "/%":
		return nil, false, nil
	case "<", "<=", ">", ">=", "==", "!=":
		if li, ok := bytecodeDirectIntegerValue(rawLeft); ok {
			if ri, ok := bytecodeDirectIntegerValue(rawRight); ok {
				return runtime.BoolValue{Val: integerComparisonResult(op, li, ri)}, true, nil
			}
		}
		if ls, ok := rawLeft.(runtime.StringValue); ok {
			if rs, ok := rawRight.(runtime.StringValue); ok {
				return runtime.BoolValue{Val: comparisonOp(op, strings.Compare(ls.Val, rs.Val))}, true, nil
			}
		}
		_, leftIsString := stringFromValue(rawLeft)
		_, rightIsString := stringFromValue(rawRight)
		if (isNumericValue(rawLeft) && isNumericValue(rawRight)) || (leftIsString && rightIsString) {
			val, err := evaluateComparison(op, rawLeft, rawRight)
			return val, true, err
		}
		return nil, false, nil
	case "&", "|", "<<", ">>":
		if isIntegerValue(rawLeft) && isIntegerValue(rawRight) {
			val, err := evaluateBitwise(op, rawLeft, rawRight)
			return val, true, err
		}
		return nil, false, nil
	default:
		_ = rawOp
		return nil, false, nil
	}
}

// ApplyUnaryOperatorFast performs a best-effort unary operator evaluation without interpreter dispatch.
// It returns handled=false when it cannot safely evaluate the operation.
func ApplyUnaryOperatorFast(operator string, operand runtime.Value) (runtime.Value, bool, error) {
	rawOperand := unwrapInterfaceValue(operand)
	rawOperand = unwrapScalarValue(rawOperand)
	switch operator {
	case "-":
		switch v := rawOperand.(type) {
		case runtime.IntegerValue:
			// Int64 fast path for negation.
			if val, ok := v.ToInt64(); ok && val != math.MinInt64 {
				neg := -val
				info, err := getIntegerInfo(v.TypeSuffix)
				if err != nil {
					return nil, true, err
				}
				if err := ensureFitsInt64(info, neg); err != nil {
					return nil, true, err
				}
				return runtime.NewSmallInt(neg, v.TypeSuffix), true, nil
			}
			neg := new(big.Int).Neg(v.BigInt())
			info, err := getIntegerInfo(v.TypeSuffix)
			if err != nil {
				return nil, true, err
			}
			if err := ensureFitsInteger(info, neg); err != nil {
				return nil, true, err
			}
			return runtime.NewBigIntValue(neg, v.TypeSuffix), true, nil
		case runtime.FloatValue:
			return runtime.FloatValue{Val: -v.Val, TypeSuffix: v.TypeSuffix}, true, nil
		default:
			return nil, false, nil
		}
	case "~", ".~":
		switch v := rawOperand.(type) {
		case runtime.IntegerValue:
			if strings.HasPrefix(string(v.TypeSuffix), "u") {
				width := integerBitWidth(v.TypeSuffix)
				if width <= 0 {
					return nil, true, fmt.Errorf("unsupported integer width for bitwise not")
				}
				mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(width)), big.NewInt(1))
				val := new(big.Int).Set(v.BigInt())
				if val.Sign() < 0 {
					return nil, true, fmt.Errorf("bitwise not on unsigned requires non-negative operand")
				}
				result := new(big.Int).Xor(mask, val)
				return runtime.NewBigIntValue(result, v.TypeSuffix), true, nil
			}
			neg := new(big.Int).Neg(new(big.Int).Add(v.BigInt(), big.NewInt(1)))
			return runtime.NewBigIntValue(neg, v.TypeSuffix), true, nil
		default:
			return nil, false, nil
		}
	default:
		return nil, false, nil
	}
}

func unwrapFastBinaryScalarValue(val runtime.Value) runtime.Value {
	switch v := val.(type) {
	case *runtime.IntegerValue:
		if v != nil {
			return *v
		}
	case *runtime.FloatValue:
		if v != nil {
			return *v
		}
	case *runtime.StringValue:
		if v != nil {
			return *v
		}
	case *runtime.BoolValue:
		if v != nil {
			return *v
		}
	case *runtime.CharValue:
		if v != nil {
			return *v
		}
	}
	return val
}

func unwrapScalarValue(val runtime.Value) runtime.Value {
	if bytecodeIsRawIntegerCarrier(val) {
		return bytecodeMaterializeRawIntegerValue(val)
	}
	switch v := val.(type) {
	case *runtime.IntegerValue:
		if v != nil {
			return *v
		}
	case *runtime.FloatValue:
		if v != nil {
			return *v
		}
	case *runtime.StringValue:
		if v != nil {
			return *v
		}
	case *runtime.BoolValue:
		if v != nil {
			return *v
		}
	case *runtime.CharValue:
		if v != nil {
			return *v
		}
	}
	return val
}

func evaluateArithmeticFast(op string, left runtime.Value, right runtime.Value) (runtime.Value, error) {
	leftInt, leftIsInt := bytecodeDirectIntegerValue(left)
	rightInt, rightIsInt := bytecodeDirectIntegerValue(right)
	if leftIsInt && rightIsInt {
		return evaluateIntegerArithmeticFast(op, leftInt, rightInt)
	}
	if !isNumericValue(left) || !isNumericValue(right) {
		return nil, fmt.Errorf("Arithmetic requires numeric operands")
	}
	targetFloatKind := floatResultKind(left, right)
	leftFloat, err := numericToFloat(left)
	if err != nil {
		return nil, err
	}
	rightFloat, err := numericToFloat(right)
	if err != nil {
		return nil, err
	}
	var val float64
	switch op {
	case "+":
		val = leftFloat + rightFloat
	case "-":
		val = leftFloat - rightFloat
	case "*":
		val = leftFloat * rightFloat
	case "^":
		val = math.Pow(leftFloat, rightFloat)
	default:
		return nil, fmt.Errorf("unsupported arithmetic operator %s", op)
	}
	val = normalizeFloat(targetFloatKind, val)
	return runtime.FloatValue{Val: val, TypeSuffix: targetFloatKind}, nil
}

func evaluateIntegerArithmeticFast(op string, leftInt runtime.IntegerValue, rightInt runtime.IntegerValue) (runtime.Value, error) {
	if targetType, result, ok, err := evaluateIntegerArithmeticRawFast(op, leftInt, rightInt); ok || err != nil {
		if err != nil {
			return nil, err
		}
		return bytecodeRawIntegerResultValue(targetType, result), nil
	}

	// Big.Int fallback.
	targetType, err := promoteIntegerTypes(leftInt.TypeSuffix, rightInt.TypeSuffix)
	if err != nil {
		return nil, err
	}
	info, err := getIntegerInfo(targetType)
	if err != nil {
		return nil, err
	}
	lv := runtime.CloneBigInt(leftInt.BigInt())
	rv := runtime.CloneBigInt(rightInt.BigInt())
	result := new(big.Int)
	switch op {
	case "+":
		result.Add(lv, rv)
	case "-":
		result.Sub(lv, rv)
	case "*":
		result.Mul(lv, rv)
	case "^":
		if rv.Sign() < 0 {
			return nil, newNegativeExponentError()
		}
		result.Exp(lv, rv, nil)
	default:
		return nil, fmt.Errorf("unsupported arithmetic operator %s", op)
	}
	if err := ensureFitsInteger(info, result); err != nil {
		return nil, err
	}
	return runtime.NewBigIntValue(result, targetType), nil
}

func evaluateIntegerArithmeticRawFast(op string, leftInt runtime.IntegerValue, rightInt runtime.IntegerValue) (runtime.IntegerType, int64, bool, error) {
	if leftInt.TypeSuffix == rightInt.TypeSuffix {
		targetType := leftInt.TypeSuffix
		if l, lok := leftInt.ToInt64(); lok {
			if r, rok := rightInt.ToInt64(); rok {
				if result, ok, err := evaluateIntegerArithmeticInt64Raw(op, l, r); err != nil {
					return "", 0, true, err
				} else if ok {
					if err := ensureFitsInt64Type(targetType, result); err != nil {
						return "", 0, true, err
					}
					return targetType, result, true, nil
				}
			}
		}
	}

	targetType, err := promoteIntegerTypes(leftInt.TypeSuffix, rightInt.TypeSuffix)
	if err != nil {
		return "", 0, true, err
	}
	// Int64 fast path: avoid big.Int allocation when both operands fit in int64.
	if l, lok := leftInt.ToInt64(); lok {
		if r, rok := rightInt.ToInt64(); rok {
			if result, ok, err := evaluateIntegerArithmeticInt64Raw(op, l, r); err != nil {
				return "", 0, true, err
			} else if ok {
				if err := ensureFitsInt64Type(targetType, result); err != nil {
					return "", 0, true, err
				}
				return targetType, result, true, nil
			}
		}
	}
	return "", 0, false, nil
}

func evaluateIntegerArithmeticInt64Raw(op string, left int64, right int64) (int64, bool, error) {
	var (
		result   int64
		overflow bool
	)
	switch op {
	case "+":
		result, overflow = addInt64Overflow(left, right)
	case "-":
		result, overflow = subInt64Overflow(left, right)
	case "*":
		result, overflow = mulInt64Overflow(left, right)
	case "^":
		if right < 0 {
			return 0, true, newNegativeExponentError()
		}
		result, overflow = expInt64Overflow(left, right)
	default:
		return 0, true, fmt.Errorf("unsupported arithmetic operator %s", op)
	}
	if overflow {
		return 0, false, nil
	}
	return result, true, nil
}

func evaluateDivisionFast(left runtime.Value, right runtime.Value) (runtime.Value, error) {
	if !isNumericValue(left) || !isNumericValue(right) {
		return nil, fmt.Errorf("Arithmetic requires numeric operands")
	}
	leftInt, leftIsInt := bytecodeDirectIntegerValue(left)
	rightInt, rightIsInt := bytecodeDirectIntegerValue(right)
	if leftIsInt && rightIsInt {
		if rightInt.IsZero() {
			return nil, newDivisionByZeroError()
		}
		// Int64 fast path for integer-to-float division.
		if l, lok := leftInt.ToInt64(); lok {
			if r, rok := rightInt.ToInt64(); rok {
				if r == 0 {
					return nil, newDivisionByZeroError()
				}
				val := normalizeFloat(runtime.FloatF64, float64(l)/float64(r))
				return runtime.FloatValue{Val: val, TypeSuffix: runtime.FloatF64}, nil
			}
		}
		leftFloat := bigIntToFloat(leftInt.BigInt())
		rightFloat := bigIntToFloat(rightInt.BigInt())
		if rightFloat == 0 {
			return nil, newDivisionByZeroError()
		}
		val := normalizeFloat(runtime.FloatF64, leftFloat/rightFloat)
		return runtime.FloatValue{Val: val, TypeSuffix: runtime.FloatF64}, nil
	}
	targetFloatKind := floatResultKind(left, right)
	leftFloat, err := numericToFloat(left)
	if err != nil {
		return nil, err
	}
	rightFloat, err := numericToFloat(right)
	if err != nil {
		return nil, err
	}
	val := normalizeFloat(targetFloatKind, leftFloat/rightFloat)
	return runtime.FloatValue{Val: val, TypeSuffix: targetFloatKind}, nil
}

func evaluateDivModFast(op string, left runtime.Value, right runtime.Value) (runtime.Value, error) {
	lv, ok := bytecodeDirectIntegerValue(left)
	if !ok {
		return nil, fmt.Errorf("Arithmetic requires integer operands")
	}
	rv, ok := bytecodeDirectIntegerValue(right)
	if !ok {
		return nil, fmt.Errorf("Arithmetic requires integer operands")
	}
	// Int64 fast path.
	if l, lok := lv.ToInt64(); lok {
		if r, rok := rv.ToInt64(); rok {
			if r == 0 {
				return nil, newDivisionByZeroError()
			}
			targetType, err := promoteIntegerTypes(lv.TypeSuffix, rv.TypeSuffix)
			if err != nil {
				return nil, err
			}
			q, rem, fits := euclideanDivModInt64(l, r)
			if !fits {
				return evaluateDivModFastWide(op, lv, rv)
			}
			// All division-family operations validate the Euclidean pair,
			// including a quotient discarded by remainder-only syntax.
			if err := ensureFitsInt64Type(targetType, q); err != nil {
				return nil, err
			}
			switch op {
			case "//":
				return bytecodeRawIntegerResultValue(targetType, q), nil
			case "%":
				if err := ensureFitsInt64Type(targetType, rem); err != nil {
					return nil, err
				}
				return bytecodeRawIntegerResultValue(targetType, rem), nil
			default:
				return nil, fmt.Errorf("unsupported div/mod operator %s", op)
			}
		}
	}
	return evaluateDivModFastWide(op, lv, rv)
}

func evaluateDivModFastWide(op string, lv, rv runtime.IntegerValue) (runtime.Value, error) {
	quotient, remainder, targetType, err := computeDivMod(lv, rv)
	if err != nil {
		return nil, err
	}
	switch op {
	case "//":
		if raw, ok := quotient.ToInt64(); ok {
			return bytecodeRawIntegerResultValue(targetType, raw), nil
		}
		if boxed, ok := maybeBoxedIntegerValue(quotient); ok {
			return boxed, nil
		}
		return quotient, nil
	case "%":
		if raw, ok := remainder.ToInt64(); ok {
			return bytecodeRawIntegerResultValue(targetType, raw), nil
		}
		if boxed, ok := maybeBoxedIntegerValue(remainder); ok {
			return boxed, nil
		}
		return remainder, nil
	default:
		return nil, fmt.Errorf("unsupported div/mod operator %s", op)
	}
}
