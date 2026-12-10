package interpreter

import (
	"fmt"
	"math"
	"math/big"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func applyBinaryOperator(i *Interpreter, op string, left runtime.Value, right runtime.Value) (runtime.Value, error) {
	rawOp := op
	op, dotted := normalizeOperator(op)
	rawLeft := unwrapInterfaceValue(left)
	rawRight := unwrapInterfaceValue(right)
	switch op {
	case "+", "-", "*", "^":
		if op == "^" && dotted {
			if isIntegerValue(rawLeft) && isIntegerValue(rawRight) {
				return evaluateBitwise(op, rawLeft, rawRight)
			}
			if result, ok, err := i.applyOperatorInterface(rawOp, left, right); ok {
				return result, err
			}
			return evaluateBitwise(op, rawLeft, rawRight)
		}
		if op == "+" {
			if ls, ok := stringFromValue(rawLeft); ok {
				if rs, ok := stringFromValue(rawRight); ok {
					return runtime.StringValue{Val: ls + rs}, nil
				}
			}
		}
		if isNumericValue(rawLeft) && isNumericValue(rawRight) {
			return evaluateArithmetic(i, op, rawLeft, rawRight)
		}
		if op != "^" {
			if result, ok, err := i.applyOperatorInterface(rawOp, left, right); ok {
				return result, err
			}
		}
		return evaluateArithmetic(i, op, rawLeft, rawRight)
	case "/":
		if isNumericValue(rawLeft) && isNumericValue(rawRight) {
			return evaluateDivision(i, rawLeft, rawRight)
		}
		if result, ok, err := i.applyOperatorInterface(rawOp, left, right); ok {
			return result, err
		}
		return evaluateDivision(i, rawLeft, rawRight)
	case "//", "%", "/%":
		if op == "%" {
			if isIntegerValue(rawLeft) && isIntegerValue(rawRight) {
				return evaluateDivMod(i, op, rawLeft, rawRight)
			}
			if result, ok, err := i.applyOperatorInterface(rawOp, left, right); ok {
				return result, err
			}
			return evaluateDivMod(i, op, rawLeft, rawRight)
		}
		return evaluateDivMod(i, op, rawLeft, rawRight)
	case "<", "<=", ">", ">=":
		if isNumericValue(rawLeft) && isNumericValue(rawRight) {
			return evaluateComparison(op, rawLeft, rawRight)
		}
		if _, ok := stringFromValue(rawLeft); ok {
			if _, ok := stringFromValue(rawRight); ok {
				return evaluateComparison(op, rawLeft, rawRight)
			}
		}
		if result, ok, err := i.applyOrderingInterface(op, left, right); ok {
			return result, err
		}
		return evaluateComparison(op, rawLeft, rawRight)
	case "==":
		if isNumericValue(rawLeft) && isNumericValue(rawRight) {
			return evaluateComparison(op, rawLeft, rawRight)
		}
		if ls, ok := stringFromValue(rawLeft); ok {
			if rs, ok := stringFromValue(rawRight); ok {
				return runtime.BoolValue{Val: ls == rs}, nil
			}
		}
		if _, ok := rawLeft.(runtime.NilValue); ok {
			return runtime.BoolValue{Val: valuesEqual(rawLeft, rawRight)}, nil
		}
		if _, ok := rawRight.(runtime.NilValue); ok {
			return runtime.BoolValue{Val: valuesEqual(rawLeft, rawRight)}, nil
		}
		if _, ok := rawLeft.(*runtime.NilValue); ok {
			return runtime.BoolValue{Val: valuesEqual(rawLeft, rawRight)}, nil
		}
		if _, ok := rawRight.(*runtime.NilValue); ok {
			return runtime.BoolValue{Val: valuesEqual(rawLeft, rawRight)}, nil
		}
		if result, ok, err := i.applyEqualityInterface(op, left, right); ok {
			return result, err
		}
		return equalityWithoutInterface(op, rawLeft, rawRight)
	case "!=":
		if isNumericValue(rawLeft) && isNumericValue(rawRight) {
			return evaluateComparison(op, rawLeft, rawRight)
		}
		if ls, ok := stringFromValue(rawLeft); ok {
			if rs, ok := stringFromValue(rawRight); ok {
				return runtime.BoolValue{Val: ls != rs}, nil
			}
		}
		if _, ok := rawLeft.(runtime.NilValue); ok {
			return runtime.BoolValue{Val: !valuesEqual(rawLeft, rawRight)}, nil
		}
		if _, ok := rawRight.(runtime.NilValue); ok {
			return runtime.BoolValue{Val: !valuesEqual(rawLeft, rawRight)}, nil
		}
		if _, ok := rawLeft.(*runtime.NilValue); ok {
			return runtime.BoolValue{Val: !valuesEqual(rawLeft, rawRight)}, nil
		}
		if _, ok := rawRight.(*runtime.NilValue); ok {
			return runtime.BoolValue{Val: !valuesEqual(rawLeft, rawRight)}, nil
		}
		if result, ok, err := i.applyEqualityInterface(op, left, right); ok {
			return result, err
		}
		return equalityWithoutInterface(op, rawLeft, rawRight)
	case "&", "|", "<<", ">>":
		if isIntegerValue(rawLeft) && isIntegerValue(rawRight) {
			return evaluateBitwise(op, rawLeft, rawRight)
		}
		if result, ok, err := i.applyOperatorInterface(rawOp, left, right); ok {
			return result, err
		}
		return evaluateBitwise(op, rawLeft, rawRight)
	default:
		return nil, fmt.Errorf("unsupported binary operator %s", op)
	}
}

// ApplyBinaryOperator exposes binary operator dispatch for compiled/runtime interop.
func (i *Interpreter) ApplyBinaryOperator(op string, left runtime.Value, right runtime.Value) (runtime.Value, error) {
	return applyBinaryOperator(i, op, left, right)
}

func evaluateDivision(i *Interpreter, left runtime.Value, right runtime.Value) (runtime.Value, error) {
	if isRatioValue(left) || isRatioValue(right) {
		leftRatio, err := coerceToRatio(left)
		if err != nil {
			return nil, err
		}
		rightRatio, err := coerceToRatio(right)
		if err != nil {
			return nil, err
		}
		num := new(big.Int).Mul(leftRatio.num, rightRatio.den)
		den := new(big.Int).Mul(leftRatio.den, rightRatio.num)
		normalized, err := normalizeRatioParts(num, den)
		if err != nil {
			return nil, err
		}
		return i.makeRatioValue(normalized)
	}
	if !isNumericValue(left) || !isNumericValue(right) {
		return nil, fmt.Errorf("Arithmetic requires numeric operands")
	}
	_, leftIsFloat := left.(runtime.FloatValue)
	_, rightIsFloat := right.(runtime.FloatValue)
	if leftIsFloat || rightIsFloat {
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
	leftInt, ok := bytecodeDirectIntegerValue(left)
	if !ok {
		return nil, fmt.Errorf("Arithmetic requires numeric operands")
	}
	rightInt, ok := bytecodeDirectIntegerValue(right)
	if !ok {
		return nil, fmt.Errorf("Arithmetic requires numeric operands")
	}
	// Integer operands divide as f64 under IEEE-754 (spec §6.3.2): a zero
	// divisor gives ±Inf or NaN rather than an error.
	if l, lok := leftInt.ToInt64(); lok {
		if r, rok := rightInt.ToInt64(); rok {
			val := normalizeFloat(runtime.FloatF64, float64(l)/float64(r))
			return runtime.FloatValue{Val: val, TypeSuffix: runtime.FloatF64}, nil
		}
	}
	leftFloat := bigIntToFloat(leftInt.BigInt())
	rightFloat := bigIntToFloat(rightInt.BigInt())
	val := normalizeFloat(runtime.FloatF64, leftFloat/rightFloat)
	return runtime.FloatValue{Val: val, TypeSuffix: runtime.FloatF64}, nil
}

func evaluateDivMod(i *Interpreter, op string, left runtime.Value, right runtime.Value) (runtime.Value, error) {
	lv, ok := bytecodeDirectIntegerValue(left)
	if !ok {
		return nil, fmt.Errorf("Arithmetic requires integer operands")
	}
	rv, ok := bytecodeDirectIntegerValue(right)
	if !ok {
		return nil, fmt.Errorf("Arithmetic requires integer operands")
	}
	targetType, err := promoteIntegerTypes(lv.TypeSuffix, rv.TypeSuffix)
	if err != nil {
		return nil, err
	}
	if l, lok := lv.ToInt64(); lok {
		if r, rok := rv.ToInt64(); rok {
			if r == 0 {
				return nil, newDivisionByZeroError()
			}
			if op == "%" {
				return boxedOrSmallIntegerValue(targetType, euclideanRemInt64(l, r)), nil
			}
			q, rem, fits := euclideanDivModInt64(l, r)
			if err := ensureFitsInt64Type(targetType, q); fits && err == nil {
				if err := ensureFitsInt64Type(targetType, rem); err == nil {
					switch op {
					case "//":
						return boxedOrSmallIntegerValue(targetType, q), nil
					case "/%":
						return i.makeDivModResult(
							targetType,
							runtime.NewSmallInt(q, targetType),
							runtime.NewSmallInt(rem, targetType),
						)
					}
				}
			}
		}
	}
	if op == "%" {
		remainder, err := computeRemainder(lv, rv)
		if err != nil {
			return nil, err
		}
		if boxed, ok := maybeBoxedIntegerValue(remainder); ok {
			return boxed, nil
		}
		return remainder, nil
	}
	quotient, remainder, targetType, err := computeDivMod(lv, rv)
	if err != nil {
		return nil, err
	}
	switch op {
	case "//":
		if boxed, ok := maybeBoxedIntegerValue(quotient); ok {
			return boxed, nil
		}
		return quotient, nil
	case "/%":
		return i.makeDivModResult(targetType, quotient, remainder)
	default:
		return nil, fmt.Errorf("unsupported div/mod operator %s", op)
	}
}

func boxedOrSmallIntegerValue(kind runtime.IntegerType, value int64) runtime.Value {
	if boxed, ok := bytecodeBoxedIntegerValue(kind, value); ok {
		return boxed
	}
	return runtime.NewSmallInt(value, kind)
}

func maybeBoxedIntegerValue(value runtime.IntegerValue) (runtime.Value, bool) {
	intVal, ok := value.ToInt64()
	if !ok {
		return nil, false
	}
	if boxed, ok := bytecodeBoxedIntegerValue(value.TypeSuffix, intVal); ok {
		return boxed, true
	}
	return nil, false
}

func evaluateBitwise(op string, left runtime.Value, right runtime.Value) (runtime.Value, error) {
	lv, ok := bytecodeDirectIntegerValue(left)
	if !ok {
		return nil, fmt.Errorf("Bitwise requires integer operands")
	}
	rv, ok := bytecodeDirectIntegerValue(right)
	if !ok {
		return nil, fmt.Errorf("Bitwise requires integer operands")
	}
	if op == "<<" || op == ">>" {
		info, err := getIntegerInfo(lv.TypeSuffix)
		if err != nil {
			return nil, err
		}
		if smallResult, handled, err := evaluateSmallIntegerShiftFast(op, lv, rv, info); handled {
			return smallResult, err
		}

		lVal := runtime.CloneBigInt(lv.BigInt())
		rVal := runtime.CloneBigInt(rv.BigInt())
		if !rVal.IsInt64() {
			return nil, newShiftOutOfRangeError(0)
		}
		count := int(rVal.Int64())
		var shifted *big.Int
		if op == "<<" {
			shifted, err = shiftValueLeft(lVal, count, info)
		} else {
			shifted, err = shiftValueRight(lVal, count, info)
		}
		if err != nil {
			return nil, err
		}
		if err := ensureFitsInteger(info, shifted); err != nil {
			return nil, err
		}
		return runtime.NewBigIntValue(shifted, lv.TypeSuffix), nil
	}
	targetType, err := promoteIntegerTypes(lv.TypeSuffix, rv.TypeSuffix)
	if err != nil {
		return nil, err
	}
	info, err := getIntegerInfo(targetType)
	if err != nil {
		return nil, err
	}
	if smallResult, handled, err := evaluateSmallIntegerBitwiseFast(op, lv, rv, targetType, info); handled {
		return smallResult, err
	}
	lVal := runtime.CloneBigInt(lv.BigInt())
	rVal := runtime.CloneBigInt(rv.BigInt())
	var result *big.Int
	switch op {
	case "&":
		leftPattern := bitPattern(lVal, info)
		rightPattern := bitPattern(rVal, info)
		tmp := new(big.Int).And(leftPattern, rightPattern)
		result = patternToInteger(tmp, info)
	case "|":
		leftPattern := bitPattern(lVal, info)
		rightPattern := bitPattern(rVal, info)
		tmp := new(big.Int).Or(leftPattern, rightPattern)
		result = patternToInteger(tmp, info)
	case "^":
		leftPattern := bitPattern(lVal, info)
		rightPattern := bitPattern(rVal, info)
		tmp := new(big.Int).Xor(leftPattern, rightPattern)
		result = patternToInteger(tmp, info)
	default:
		return nil, fmt.Errorf("unsupported bitwise operator %s", op)
	}
	if err := ensureFitsInteger(info, result); err != nil {
		return nil, err
	}
	return runtime.NewBigIntValue(result, targetType), nil
}

func evaluateSmallIntegerBitwiseFast(op string, left runtime.IntegerValue, right runtime.IntegerValue, targetType runtime.IntegerType, info integerInfo) (runtime.Value, bool, error) {
	if op != "&" && op != "|" && op != "^" {
		return nil, false, nil
	}
	leftVal, leftOK := left.ToInt64()
	rightVal, rightOK := right.ToInt64()
	if !leftOK || !rightOK || info.bits <= 0 || info.bits > 64 {
		return nil, false, nil
	}
	leftPattern, ok := integerBitPatternUint64(leftVal, info)
	if !ok {
		return nil, false, nil
	}
	rightPattern, ok := integerBitPatternUint64(rightVal, info)
	if !ok {
		return nil, false, nil
	}
	var resultPattern uint64
	switch op {
	case "&":
		resultPattern = leftPattern & rightPattern
	case "|":
		resultPattern = leftPattern | rightPattern
	case "^":
		resultPattern = leftPattern ^ rightPattern
	default:
		return nil, false, nil
	}
	result, ok := integerFromBitPatternUint64(resultPattern, info)
	if !ok {
		return nil, false, nil
	}
	return boxedOrSmallIntegerValue(targetType, result), true, nil
}

func evaluateSmallIntegerShiftFast(op string, left runtime.IntegerValue, right runtime.IntegerValue, info integerInfo) (runtime.Value, bool, error) {
	leftVal, leftOK := left.ToInt64()
	rightVal, rightOK := right.ToInt64()
	if !leftOK || !rightOK || info.bits <= 0 || info.bits > 64 {
		return nil, false, nil
	}
	if rightVal < 0 || rightVal >= int64(info.bits) {
		return nil, true, newShiftOutOfRangeError(rightVal)
	}
	count := uint(rightVal)
	if op != "<<" && op != ">>" {
		return nil, false, nil
	}

	leftPattern, ok := integerBitPatternUint64(leftVal, info)
	if !ok {
		return nil, false, nil
	}
	mask := integerMaskUint64(info.bits)

	switch op {
	case ">>":
		if info.signed {
			return boxedOrSmallIntegerValue(left.TypeSuffix, leftVal>>count), true, nil
		}
		result, ok := integerFromBitPatternUint64(leftPattern>>count, info)
		if !ok {
			return nil, false, nil
		}
		return boxedOrSmallIntegerValue(left.TypeSuffix, result), true, nil
	case "<<":
		if info.signed {
			truncated := (leftPattern << count) & mask
			result, ok := integerFromBitPatternUint64(truncated, info)
			if !ok {
				return nil, false, nil
			}
			if result>>count != leftVal {
				return nil, true, newOverflowError("integer overflow")
			}
			return boxedOrSmallIntegerValue(left.TypeSuffix, result), true, nil
		}
		if count > 0 && leftPattern > (mask>>count) {
			return nil, true, newOverflowError("integer overflow")
		}
		result, ok := integerFromBitPatternUint64((leftPattern<<count)&mask, info)
		if !ok {
			return nil, false, nil
		}
		return boxedOrSmallIntegerValue(left.TypeSuffix, result), true, nil
	default:
		return nil, false, nil
	}
}

func bigFromLiteral(val interface{}) *big.Int {
	switch v := val.(type) {
	case int:
		return big.NewInt(int64(v))
	case int64:
		return big.NewInt(v)
	case float64:
		return big.NewInt(int64(v))
	case string:
		if bi, ok := new(big.Int).SetString(v, 10); ok {
			return bi
		}
		return big.NewInt(0)
	case *big.Int:
		return runtime.CloneBigInt(v)
	default:
		return big.NewInt(0)
	}
}

func evaluateArithmetic(i *Interpreter, op string, left runtime.Value, right runtime.Value) (runtime.Value, error) {
	if isRatioValue(left) || isRatioValue(right) {
		switch op {
		case "+", "-", "*", "/":
			leftRatio, err := coerceToRatio(left)
			if err != nil {
				return nil, err
			}
			rightRatio, err := coerceToRatio(right)
			if err != nil {
				return nil, err
			}
			var num *big.Int
			var den *big.Int
			switch op {
			case "+":
				num = new(big.Int).Add(new(big.Int).Mul(leftRatio.num, rightRatio.den), new(big.Int).Mul(rightRatio.num, leftRatio.den))
				den = new(big.Int).Mul(leftRatio.den, rightRatio.den)
			case "-":
				num = new(big.Int).Sub(new(big.Int).Mul(leftRatio.num, rightRatio.den), new(big.Int).Mul(rightRatio.num, leftRatio.den))
				den = new(big.Int).Mul(leftRatio.den, rightRatio.den)
			case "*":
				num = new(big.Int).Mul(leftRatio.num, rightRatio.num)
				den = new(big.Int).Mul(leftRatio.den, rightRatio.den)
			case "/":
				num = new(big.Int).Mul(leftRatio.num, rightRatio.den)
				den = new(big.Int).Mul(leftRatio.den, rightRatio.num)
			}
			normalized, err := normalizeRatioParts(num, den)
			if err != nil {
				return nil, err
			}
			return i.makeRatioValue(normalized)
		default:
			return nil, fmt.Errorf("unsupported arithmetic operator %s", op)
		}
	}

	leftInt, leftIsInt := bytecodeDirectIntegerValue(left)
	rightInt, rightIsInt := bytecodeDirectIntegerValue(right)
	if leftIsInt && rightIsInt {
		targetType, err := promoteIntegerTypes(leftInt.TypeSuffix, rightInt.TypeSuffix)
		if err != nil {
			return nil, err
		}
		// Int64 fast path.
		if l, lok := leftInt.ToInt64(); lok {
			if r, rok := rightInt.ToInt64(); rok {
				var result int64
				var overflow bool
				switch op {
				case "+":
					result, overflow = addInt64Overflow(l, r)
				case "-":
					result, overflow = subInt64Overflow(l, r)
				case "*":
					result, overflow = mulInt64Overflow(l, r)
				case "^":
					if r < 0 {
						return nil, newNegativeExponentError()
					}
					result, overflow = expInt64Overflow(l, r)
				default:
					return nil, fmt.Errorf("unsupported arithmetic operator %s", op)
				}
				if !overflow {
					if err := ensureFitsInt64Type(targetType, result); err != nil {
						return nil, err
					}
					return boxedOrSmallIntegerValue(targetType, result), nil
				}
			}
		}
		info, err := getIntegerInfo(targetType)
		if err != nil {
			return nil, err
		}
		// Big.Int fallback.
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

func computeDivMod(left runtime.IntegerValue, right runtime.IntegerValue) (runtime.IntegerValue, runtime.IntegerValue, runtime.IntegerType, error) {
	if right.IsZero() {
		return runtime.IntegerValue{}, runtime.IntegerValue{}, runtime.IntegerI32, newDivisionByZeroError()
	}
	targetType, err := promoteIntegerTypes(left.TypeSuffix, right.TypeSuffix)
	if err != nil {
		return runtime.IntegerValue{}, runtime.IntegerValue{}, runtime.IntegerI32, err
	}
	// Int64 fast path.
	if l, lok := left.ToInt64(); lok {
		if r, rok := right.ToInt64(); rok {
			if r == 0 {
				return runtime.IntegerValue{}, runtime.IntegerValue{}, runtime.IntegerI32, newDivisionByZeroError()
			}
			q, rem, fits := euclideanDivModInt64(l, r)
			if err := ensureFitsInt64Type(targetType, q); fits && err == nil {
				if err := ensureFitsInt64Type(targetType, rem); err == nil {
					return runtime.NewSmallInt(q, targetType),
						runtime.NewSmallInt(rem, targetType),
						targetType, nil
				}
			}
		}
	}
	info, err := getIntegerInfo(targetType)
	if err != nil {
		return runtime.IntegerValue{}, runtime.IntegerValue{}, runtime.IntegerI32, err
	}
	dividend := runtime.CloneBigInt(left.BigInt())
	divisor := runtime.CloneBigInt(right.BigInt())
	quotient, remainder, err := euclideanDivModBig(dividend, divisor)
	if err != nil {
		return runtime.IntegerValue{}, runtime.IntegerValue{}, runtime.IntegerI32, err
	}
	if err := ensureFitsInteger(info, quotient); err != nil {
		return runtime.IntegerValue{}, runtime.IntegerValue{}, runtime.IntegerI32, err
	}
	if err := ensureFitsInteger(info, remainder); err != nil {
		return runtime.IntegerValue{}, runtime.IntegerValue{}, runtime.IntegerI32, err
	}
	return runtime.NewBigIntValue(quotient, targetType), runtime.NewBigIntValue(remainder, targetType), targetType, nil
}

// computeRemainder is `%`: only the remainder must fit the promoted type, and
// a Euclidean remainder always does, so MIN % -1 is 0 rather than overflow.
func computeRemainder(left runtime.IntegerValue, right runtime.IntegerValue) (runtime.IntegerValue, error) {
	if right.IsZero() {
		return runtime.IntegerValue{}, newDivisionByZeroError()
	}
	targetType, err := promoteIntegerTypes(left.TypeSuffix, right.TypeSuffix)
	if err != nil {
		return runtime.IntegerValue{}, err
	}
	if l, lok := left.ToInt64(); lok {
		if r, rok := right.ToInt64(); rok {
			return runtime.NewSmallInt(euclideanRemInt64(l, r), targetType), nil
		}
	}
	_, remainder, err := euclideanDivModBig(runtime.CloneBigInt(left.BigInt()), runtime.CloneBigInt(right.BigInt()))
	if err != nil {
		return runtime.IntegerValue{}, err
	}
	return runtime.NewBigIntValue(remainder, targetType), nil
}

func euclideanDivModBig(dividend *big.Int, divisor *big.Int) (*big.Int, *big.Int, error) {
	if divisor == nil || divisor.Sign() == 0 {
		return nil, nil, newDivisionByZeroError()
	}
	quotient := new(big.Int).Quo(dividend, divisor)
	remainder := new(big.Int).Rem(dividend, divisor)
	if remainder.Sign() < 0 {
		if divisor.Sign() > 0 {
			quotient.Sub(quotient, big.NewInt(1))
			remainder.Add(remainder, divisor)
		} else {
			quotient.Add(quotient, big.NewInt(1))
			remainder.Sub(remainder, divisor)
		}
	}
	return quotient, remainder, nil
}

func (i *Interpreter) makeDivModResult(kind runtime.IntegerType, quotient runtime.IntegerValue, remainder runtime.IntegerValue) (runtime.Value, error) {
	def, err := i.ensureDivModStruct()
	if err != nil {
		return nil, err
	}
	fields := map[string]runtime.Value{
		"quotient":  quotient,
		"remainder": remainder,
	}
	typeArg := ast.NewSimpleTypeExpression(ast.NewIdentifier(string(kind)))
	return &runtime.StructInstanceValue{
		Definition:    def,
		Fields:        fields,
		TypeArguments: []ast.TypeExpression{typeArg},
	}, nil
}

func (i *Interpreter) ensureDivModStruct() (*runtime.StructDefinitionValue, error) {
	if i.divModStruct != nil {
		return i.divModStruct, nil
	}
	if val, err := i.global.Get("DivMod"); err == nil {
		if def, conv := toStructDefinitionValue(val, "DivMod"); conv == nil {
			i.divModStruct = def
			return def, nil
		}
	}
	typeParam := ast.NewGenericParameter(ast.NewIdentifier("T"), nil)
	quotientField := ast.NewStructFieldDefinition(ast.NewSimpleTypeExpression(ast.NewIdentifier("T")), ast.NewIdentifier("quotient"))
	remainderField := ast.NewStructFieldDefinition(ast.NewSimpleTypeExpression(ast.NewIdentifier("T")), ast.NewIdentifier("remainder"))
	definition := ast.NewStructDefinition(
		ast.NewIdentifier("DivMod"),
		[]*ast.StructFieldDefinition{quotientField, remainderField},
		ast.StructKindNamed,
		[]*ast.GenericParameter{typeParam},
		nil,
		false,
	)
	if _, err := i.evaluateStructDefinition(definition, i.global); err != nil {
		return nil, err
	}
	val, err := i.global.Get("DivMod")
	if err != nil {
		return nil, err
	}
	structDef, conv := toStructDefinitionValue(val, "DivMod")
	if conv != nil {
		return nil, conv
	}
	i.divModStruct = structDef
	return structDef, nil
}
