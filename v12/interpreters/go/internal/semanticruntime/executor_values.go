package semanticruntime

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"strconv"
	"unicode/utf8"

	"able/interpreter-go/internal/semanticabi"
)

type uint128 struct {
	high uint64
	low  uint64
}

type primitiveResultAux struct {
	aux   uint32
	known bool
}

func (executor *Executor) loadConstant(constant semanticabi.ConstantRecord) (executionValue, error) {
	switch constant.Tag {
	case semanticabi.TagKindBool:
		return boolValue(len(constant.Data) != 0 && constant.Data[0] != 0), nil
	case semanticabi.TagKindNil:
		return executionImmediate(semanticabi.TagKindNil, 0, 0)
	case semanticabi.TagKindVoid:
		return executionImmediate(semanticabi.TagKindVoid, 0, 0)
	case semanticabi.TagKindChar:
		value, size := utf8.DecodeRune(constant.Data)
		if value == utf8.RuneError && size == 0 {
			return executionValue{}, fmt.Errorf(
				"semanticruntime: empty char constant",
			)
		}
		return executionImmediate(
			semanticabi.TagKindChar,
			0,
			uint64(value),
		)
	case semanticabi.TagKindFloat:
		if len(constant.Data) != 8 {
			return executionValue{}, fmt.Errorf("semanticruntime: float constant has %d bytes", len(constant.Data))
		}
		return executionImmediate(
			semanticabi.TagKindFloat, constant.Aux,
			binary.LittleEndian.Uint64(constant.Data),
		)
	case semanticabi.TagKindInteger:
		return executor.integerConstant(constant.Aux, constant.Data)
	case semanticabi.TagKindString:
		cell, err := executor.newString(string(constant.Data))
		return executionCell(cell), err
	default:
		return executionValue{}, fmt.Errorf("semanticruntime: unsupported constant tag %d", constant.Tag)
	}
}

func (executor *Executor) integerConstant(aux uint32, data []byte) (executionValue, error) {
	if len(data) == 0 {
		return executionValue{}, fmt.Errorf("semanticruntime: empty integer constant")
	}
	negative := data[0] != 0
	magnitude := data[1:]
	if len(magnitude) == 0 {
		magnitude = []byte{0}
	}
	var value uint128
	for _, current := range magnitude {
		value.high = value.high<<8 | value.low>>56
		value.low = value.low<<8 | uint64(current)
	}
	if negative {
		value.low, _ = bits.Sub64(0, value.low, 0)
		value.high, _ = bits.Sub64(0, value.high, boolToCarry(value.low != 0))
	}
	integer := integerKind(aux)
	if integer.bits <= 64 {
		return executionImmediate(semanticabi.TagKindInteger, aux, value.low)
	}
	return executor.newWideInteger(aux, value)
}

func (executor *Executor) unary(operator, resultType string, operand executionValue) (executionValue, error) {
	return executor.unaryResult(
		operator, resultType, primitiveResultAux{}, false, operand,
	)
}

func (executor *Executor) unaryPredecoded(
	operator string,
	resultAux primitiveResultAux,
	operand executionValue,
) (executionValue, error) {
	return executor.unaryResult(operator, "", resultAux, true, operand)
}

func (executor *Executor) unaryResult(
	operator string,
	resultType string,
	resultAux primitiveResultAux,
	predecoded bool,
	operand executionValue,
) (executionValue, error) {
	switch operator {
	case "-":
		if operand.tag() == semanticabi.TagKindFloat {
			return executionImmediate(
				semanticabi.TagKindFloat, operand.aux(),
				math.Float64bits(-math.Float64frombits(operand.payload())),
			)
		}
		if operand.tag() == semanticabi.TagKindInteger {
			kind := integerKind(resolvePrimitiveResultAux(
				resultType, resultAux, predecoded, operand.aux(),
			))
			if kind.bits > 64 {
				value, err := executor.wideInteger(operand)
				if err != nil {
					return executionValue{}, err
				}
				value.low, _ = bits.Sub64(0, value.low, 0)
				value.high, _ = bits.Sub64(0, value.high, boolToCarry(value.low != 0))
				return executor.newWideInteger(kind.aux, value)
			}
			return executionImmediate(semanticabi.TagKindInteger, kind.aux, uint64(-int64(operand.payload())))
		}
	case "!", "not":
		value, err := executor.truthy(operand)
		if err != nil {
			return executionValue{}, err
		}
		return boolValue(!value), nil
	case "~", ".~":
		if operand.tag() != semanticabi.TagKindInteger {
			break
		}
		kind := integerKind(resolvePrimitiveResultAux(
			resultType, resultAux, predecoded, operand.aux(),
		))
		if kind.bits > 64 {
			value, err := executor.wideInteger(operand)
			if err != nil {
				return executionValue{}, err
			}
			return executor.newWideInteger(kind.aux, uint128{high: ^value.high, low: ^value.low})
		}
		return executionImmediate(semanticabi.TagKindInteger, kind.aux, maskInteger(^operand.payload(), kind.bits))
	}
	return executionValue{}, fmt.Errorf("semanticruntime: unsupported unary operator %s", operator)
}

func (executor *Executor) binary(operator, resultType string, left, right executionValue) (executionValue, error) {
	return executor.binaryResult(
		operator, resultType, primitiveResultAux{}, false, left, right,
	)
}

func (executor *Executor) binaryPredecoded(
	operator string,
	resultAux primitiveResultAux,
	left, right executionValue,
) (executionValue, error) {
	return executor.binaryResult(operator, "", resultAux, true, left, right)
}

func (executor *Executor) binaryResult(
	operator string,
	resultType string,
	resultAux primitiveResultAux,
	predecoded bool,
	left, right executionValue,
) (executionValue, error) {
	if (operator == "==" || operator == "!=") &&
		left.tag() == semanticabi.TagKindString &&
		right.tag() == semanticabi.TagKindString {
		leftString, err := executor.stringValue(left)
		if err != nil {
			return executionValue{}, err
		}
		rightString, err := executor.stringValue(right)
		if err != nil {
			return executionValue{}, err
		}
		equal := leftString == rightString
		if operator == "!=" {
			equal = !equal
		}
		return boolValue(equal), nil
	}
	if left.tag() == semanticabi.TagKindFloat || right.tag() == semanticabi.TagKindFloat {
		return executor.floatBinary(operator, left, right)
	}
	if left.tag() == semanticabi.TagKindInteger && right.tag() == semanticabi.TagKindInteger {
		if operator == "/" {
			divisor, err := executor.cellFloat(right)
			if err != nil {
				return executionValue{}, err
			}
			if divisor == 0 {
				return executionValue{}, executor.nominalRaised(
					"DivisionByZeroError",
					"division by zero",
				)
			}
			dividend, err := executor.cellFloat(left)
			if err != nil {
				return executionValue{}, err
			}
			return executionImmediate(
				semanticabi.TagKindFloat,
				2,
				math.Float64bits(dividend/divisor),
			)
		}
		return executor.integerBinaryResult(
			operator, resultType, resultAux, predecoded, left, right,
		)
	}
	if operator == "==" || operator == "!=" {
		equal := left == right
		if operator == "!=" {
			equal = !equal
		}
		return boolValue(equal), nil
	}
	return executionValue{}, fmt.Errorf("semanticruntime: unsupported operands for %s", operator)
}

func (executor *Executor) floatBinary(operator string, left, right executionValue) (executionValue, error) {
	l, err := executor.cellFloat(left)
	if err != nil {
		return executionValue{}, err
	}
	r, err := executor.cellFloat(right)
	if err != nil {
		return executionValue{}, err
	}
	switch operator {
	case "<", "<=", ">", ">=", "==", "!=":
		return boolValue(compareFloat(operator, l, r)), nil
	}
	var result float64
	switch operator {
	case "+":
		result = l + r
	case "-":
		result = l - r
	case "*":
		result = l * r
	case "/":
		result = l / r
	default:
		return executionValue{}, fmt.Errorf("semanticruntime: unsupported float operator %s", operator)
	}
	return executionImmediate(semanticabi.TagKindFloat, 2, math.Float64bits(result))
}

func (executor *Executor) integerBinary(operator, resultType string, left, right executionValue) (executionValue, error) {
	return executor.integerBinaryResult(
		operator, resultType, primitiveResultAux{}, false, left, right,
	)
}

func (executor *Executor) integerBinaryResult(
	operator string,
	resultType string,
	resultAux primitiveResultAux,
	predecoded bool,
	left, right executionValue,
) (executionValue, error) {
	leftKind, rightKind := integerKind(left.aux()), integerKind(right.aux())
	if leftKind.bits > 64 || rightKind.bits > 64 {
		return executor.wideBinaryResult(
			operator, resultType, resultAux, predecoded, left, right,
		)
	}
	if isComparison(operator) {
		return boolValue(compareSmallInteger(operator, left.payload(), leftKind, right.payload(), rightKind)), nil
	}
	kind := integerKind(resolvePrimitiveResultAux(
		resultType,
		resultAux,
		predecoded,
		promoteIntegerAux(left.aux(), right.aux()),
	))
	shift := uint(right.payload())
	var value uint64
	switch operator {
	case "+":
		value = left.payload() + right.payload()
	case "-":
		value = left.payload() - right.payload()
	case "*":
		value = left.payload() * right.payload()
	case "//":
		if right.payload() == 0 {
			return executionValue{}, executor.nominalRaised(
				"DivisionByZeroError",
				"division by zero",
			)
		}
		if kind.signed {
			quotient, _ := euclideanDivModSmall(
				signedValue(left.payload(), leftKind.bits),
				signedValue(right.payload(), rightKind.bits),
			)
			value = uint64(quotient)
		} else {
			value = left.payload() / right.payload()
		}
	case "%":
		if right.payload() == 0 {
			return executionValue{}, executor.nominalRaised(
				"DivisionByZeroError",
				"division by zero",
			)
		}
		if kind.signed {
			_, remainder := euclideanDivModSmall(
				signedValue(left.payload(), leftKind.bits),
				signedValue(right.payload(), rightKind.bits),
			)
			value = uint64(remainder)
		} else {
			value = left.payload() % right.payload()
		}
	case "&", ".&":
		value = left.payload() & right.payload()
	case "|", ".|":
		value = left.payload() | right.payload()
	case "^", ".^":
		value = left.payload() ^ right.payload()
	case "<<", ".<<":
		value = left.payload() << shift
	case ">>", ".>>":
		if kind.signed {
			value = uint64(signedValue(left.payload(), leftKind.bits) >> shift)
		} else {
			value = left.payload() >> shift
		}
	default:
		return executionValue{}, fmt.Errorf("semanticruntime: unsupported integer operator %s", operator)
	}
	return executionImmediate(semanticabi.TagKindInteger, kind.aux, maskInteger(value, kind.bits))
}

func (executor *Executor) wideBinary(operator, resultType string, left, right executionValue) (executionValue, error) {
	return executor.wideBinaryResult(
		operator, resultType, primitiveResultAux{}, false, left, right,
	)
}

func (executor *Executor) wideBinaryResult(
	operator string,
	resultType string,
	resultAux primitiveResultAux,
	predecoded bool,
	left, right executionValue,
) (executionValue, error) {
	l, err := executor.integerAsWide(left)
	if err != nil {
		return executionValue{}, err
	}
	r, err := executor.integerAsWide(right)
	if err != nil {
		return executionValue{}, err
	}
	if isComparison(operator) {
		comparison := -1
		if l.high > r.high || l.high == r.high && l.low > r.low {
			comparison = 1
		} else if l == r {
			comparison = 0
		}
		return boolValue(compareOrder(operator, comparison)), nil
	}
	kind := integerKind(resolvePrimitiveResultAux(
		resultType,
		resultAux,
		predecoded,
		promoteIntegerAux(left.aux(), right.aux()),
	))
	var value uint128
	switch operator {
	case "+":
		value.low, _ = bits.Add64(l.low, r.low, 0)
		value.high, _ = bits.Add64(l.high, r.high, boolToCarry(value.low < l.low))
	case "-":
		value.low, _ = bits.Sub64(l.low, r.low, 0)
		value.high, _ = bits.Sub64(l.high, r.high, boolToCarry(l.low < r.low))
	case "&", ".&":
		value = uint128{high: l.high & r.high, low: l.low & r.low}
	case "|", ".|":
		value = uint128{high: l.high | r.high, low: l.low | r.low}
	case "<<", ".<<":
		value = shiftLeft128(l, uint(r.low))
	case ">>", ".>>":
		value = shiftRight128(l, uint(r.low))
	default:
		return executionValue{}, fmt.Errorf("semanticruntime: unsupported wide integer operator %s", operator)
	}
	if kind.bits <= 64 {
		return executionImmediate(semanticabi.TagKindInteger, kind.aux, maskInteger(value.low, kind.bits))
	}
	return executor.newWideInteger(kind.aux, value)
}

func (executor *Executor) cast(value executionValue, target string) (executionValue, error) {
	if value.tag() == semanticabi.TagKindError && target != "Error" {
		payload, matched, err := executor.errorPayloadForCast(value, target)
		if err != nil {
			return executionValue{}, err
		}
		if matched {
			return payload, nil
		}
	}
	if target == "f64" || target == "f32" {
		number, err := executor.cellFloat(value)
		if err != nil {
			return executionValue{}, err
		}
		aux := uint32(2)
		if target == "f32" {
			number = float64(float32(number))
			aux = 1
		}
		return executionImmediate(semanticabi.TagKindFloat, aux, math.Float64bits(number))
	}
	aux, ok := integerAuxForName(target)
	if !ok {
		return value, nil
	}
	kind := integerKind(aux)
	if value.tag() == semanticabi.TagKindFloat {
		return executor.castFloatToInteger(value, kind, target)
	}
	wide, err := executor.integerAsWide(value)
	if err != nil {
		return executionValue{}, err
	}
	if kind.bits <= 64 {
		return executionImmediate(semanticabi.TagKindInteger, aux, maskInteger(wide.low, kind.bits))
	}
	return executor.newWideInteger(aux, wide)
}

func (executor *Executor) errorPayloadForCast(
	value executionValue,
	target string,
) (executionValue, bool, error) {
	slot, err := executor.instance.Heap().resolveSlot(
		semanticabi.ObjectID(value.payload()),
	)
	if err != nil {
		return executionValue{}, false, err
	}
	if slot.object.LayoutID != semanticabi.LayoutError ||
		len(slot.object.Fields) < 2 ||
		len(slot.object.Fields[1].Cells) == 0 {
		return executionValue{}, false, fmt.Errorf(
			"semanticruntime: malformed Error cast subject",
		)
	}
	payload := executionCell(slot.object.Fields[1].Cells[0])
	if payload.tag() != semanticabi.TagKindStructInstance &&
		payload.tag() != semanticabi.TagKindTypeRef {
		return executionValue{}, false, nil
	}
	matched, err := executor.typeTest(payload, target)
	return payload, matched, err
}

func (executor *Executor) castFloatToInteger(
	value executionValue,
	kind integerSpec,
	target string,
) (executionValue, error) {
	number := math.Float64frombits(value.payload())
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: cannot cast non-finite float to %s",
			target,
		)
	}
	integer, _ := new(big.Float).SetFloat64(number).Int(nil)
	min, max := integerCastBounds(kind)
	if integer.Cmp(min) < 0 || integer.Cmp(max) > 0 {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: float is out of range for %s",
			target,
		)
	}
	encoded := new(big.Int).Set(integer)
	if encoded.Sign() < 0 {
		encoded.Add(encoded, new(big.Int).Lsh(big.NewInt(1), uint(kind.bits)))
	}
	if kind.bits <= 64 {
		return executionImmediate(
			semanticabi.TagKindInteger,
			kind.aux,
			maskInteger(encoded.Uint64(), kind.bits),
		)
	}
	bytes := encoded.FillBytes(make([]byte, 16))
	return executor.newWideInteger(kind.aux, uint128{
		high: binary.BigEndian.Uint64(bytes[:8]),
		low:  binary.BigEndian.Uint64(bytes[8:]),
	})
}

func integerCastBounds(kind integerSpec) (*big.Int, *big.Int) {
	if !kind.signed {
		return new(big.Int), new(big.Int).Sub(
			new(big.Int).Lsh(big.NewInt(1), uint(kind.bits)),
			big.NewInt(1),
		)
	}
	limit := new(big.Int).Lsh(big.NewInt(1), uint(kind.bits-1))
	return new(big.Int).Neg(new(big.Int).Set(limit)),
		new(big.Int).Sub(limit, big.NewInt(1))
}

func (executor *Executor) cellFloat(cell executionValue) (float64, error) {
	switch cell.tag() {
	case semanticabi.TagKindFloat:
		return math.Float64frombits(cell.payload()), nil
	case semanticabi.TagKindInteger:
		kind := integerKind(cell.aux())
		if kind.bits <= 64 {
			if kind.signed {
				return float64(signedValue(cell.payload(), kind.bits)), nil
			}
			return float64(cell.payload()), nil
		}
		value, err := executor.wideInteger(cell)
		if err != nil {
			return 0, err
		}
		return float64(value.high)*18446744073709551616.0 + float64(value.low), nil
	default:
		return 0, fmt.Errorf("semanticruntime: value tag %d is not numeric", cell.tag())
	}
}

func (executor *Executor) formatValue(cell executionValue) (string, error) {
	switch cell.tag() {
	case semanticabi.TagKindString:
		return executor.stringValue(cell)
	case semanticabi.TagKindBool:
		if cell.payload() != 0 {
			return "true", nil
		}
		return "false", nil
	case semanticabi.TagKindNil:
		return "nil", nil
	case semanticabi.TagKindVoid:
		return "", nil
	case semanticabi.TagKindFloat:
		return strconv.FormatFloat(math.Float64frombits(cell.payload()), 'g', -1, 64), nil
	case semanticabi.TagKindInteger:
		return executor.formatInteger(cell)
	case semanticabi.TagKindIteratorEnd:
		return "[iterator_end]", nil
	case semanticabi.TagKindIterator:
		return "[iterator]", nil
	case semanticabi.TagKindStructInstance:
		definition, err := executor.cellDefinition(cell)
		if err != nil {
			return "", err
		}
		return executor.symbol(executor.program.Definitions[definition].Name), nil
	default:
		return "", fmt.Errorf("semanticruntime: cannot format tag %d", cell.tag())
	}
}

type integerSpec struct {
	aux    uint32
	bits   int
	signed bool
}

func integerKind(aux uint32) integerSpec {
	aux &^= semanticabi.CellAuxIndirect
	switch aux {
	case 1:
		return integerSpec{aux: aux, bits: 8, signed: true}
	case 2:
		return integerSpec{aux: aux, bits: 16, signed: true}
	case 0, 3:
		return integerSpec{aux: aux, bits: 32, signed: true}
	case 4:
		return integerSpec{aux: aux, bits: 64, signed: true}
	case 5:
		return integerSpec{aux: aux, bits: 128, signed: true}
	case 6:
		return integerSpec{aux: aux, bits: 8}
	case 7:
		return integerSpec{aux: aux, bits: 16}
	case 8:
		return integerSpec{aux: aux, bits: 32}
	case 9:
		return integerSpec{aux: aux, bits: 64}
	case 10:
		return integerSpec{aux: aux, bits: 128}
	default:
		return integerSpec{aux: aux, bits: 64, signed: true}
	}
}

func integerAuxForName(name string) (uint32, bool) {
	switch baseTypeName(name) {
	case "i8":
		return 1, true
	case "i16":
		return 2, true
	case "i32":
		return 3, true
	case "i64", "isize", "ArrayHandle":
		return 4, true
	case "i128":
		return 5, true
	case "u8":
		return 6, true
	case "u16":
		return 7, true
	case "u32":
		return 8, true
	case "u64", "usize":
		return 9, true
	case "u128":
		return 10, true
	default:
		return 0, false
	}
}

func auxForType(name string, fallback uint32) uint32 {
	if aux, ok := integerAuxForName(name); ok {
		return aux
	}
	return fallback &^ semanticabi.CellAuxIndirect
}

func predecodePrimitiveResultAux(name string) primitiveResultAux {
	aux, known := integerAuxForName(name)
	return primitiveResultAux{aux: aux, known: known}
}

func (result primitiveResultAux) resolve(fallback uint32) uint32 {
	if result.known {
		return result.aux
	}
	return fallback &^ semanticabi.CellAuxIndirect
}

func resolvePrimitiveResultAux(
	resultType string,
	resultAux primitiveResultAux,
	predecoded bool,
	fallback uint32,
) uint32 {
	if predecoded {
		return resultAux.resolve(fallback)
	}
	return auxForType(resultType, fallback)
}

func promoteIntegerAux(left, right uint32) uint32 {
	left &^= semanticabi.CellAuxIndirect
	right &^= semanticabi.CellAuxIndirect
	if integerKind(left).bits >= integerKind(right).bits {
		return left
	}
	return right
}

func signedValue(value uint64, width int) int64 {
	if width >= 64 {
		return int64(value)
	}
	shift := 64 - width
	return int64(value<<shift) >> shift
}

func euclideanDivModSmall(dividend, divisor int64) (int64, int64) {
	quotient := dividend / divisor
	remainder := dividend % divisor
	if remainder < 0 {
		if divisor > 0 {
			quotient--
			remainder += divisor
		} else {
			quotient++
			remainder -= divisor
		}
	}
	return quotient, remainder
}

func maskInteger(value uint64, width int) uint64 {
	if width >= 64 {
		return value
	}
	return value & (uint64(1)<<width - 1)
}

func compareSmallInteger(operator string, left uint64, leftKind integerSpec, right uint64, rightKind integerSpec) bool {
	if leftKind.signed && rightKind.signed {
		l, r := signedValue(left, leftKind.bits), signedValue(right, rightKind.bits)
		return compareOrder(operator, orderInt64(l, r))
	}
	if !leftKind.signed && !rightKind.signed {
		return compareOrder(operator, orderUint64(left, right))
	}
	if leftKind.signed {
		l := signedValue(left, leftKind.bits)
		if l < 0 {
			return compareOrder(operator, -1)
		}
		return compareOrder(operator, orderUint64(uint64(l), right))
	}
	r := signedValue(right, rightKind.bits)
	if r < 0 {
		return compareOrder(operator, 1)
	}
	return compareOrder(operator, orderUint64(left, uint64(r)))
}

func compareFloat(operator string, left, right float64) bool {
	comparison := 0
	if left < right {
		comparison = -1
	} else if left > right {
		comparison = 1
	}
	return compareOrder(operator, comparison)
}

func compareOrder(operator string, comparison int) bool {
	switch operator {
	case "<":
		return comparison < 0
	case "<=":
		return comparison <= 0
	case ">":
		return comparison > 0
	case ">=":
		return comparison >= 0
	case "==":
		return comparison == 0
	case "!=":
		return comparison != 0
	default:
		return false
	}
}

func isComparison(operator string) bool {
	switch operator {
	case "<", "<=", ">", ">=", "==", "!=":
		return true
	default:
		return false
	}
}

func orderInt64(left, right int64) int {
	if left < right {
		return -1
	}
	if left > right {
		return 1
	}
	return 0
}

func orderUint64(left, right uint64) int {
	if left < right {
		return -1
	}
	if left > right {
		return 1
	}
	return 0
}

func shiftLeft128(value uint128, shift uint) uint128 {
	if shift >= 128 {
		return uint128{}
	}
	if shift >= 64 {
		return uint128{high: value.low << (shift - 64)}
	}
	if shift == 0 {
		return value
	}
	return uint128{high: value.high<<shift | value.low>>(64-shift), low: value.low << shift}
}

func shiftRight128(value uint128, shift uint) uint128 {
	if shift >= 128 {
		return uint128{}
	}
	if shift >= 64 {
		return uint128{low: value.high >> (shift - 64)}
	}
	if shift == 0 {
		return value
	}
	return uint128{high: value.high >> shift, low: value.low>>shift | value.high<<(64-shift)}
}

func boolToCarry(value bool) uint64 {
	if value {
		return 1
	}
	return 0
}

func boolValue(value bool) executionValue {
	payload := uint64(0)
	if value {
		payload = 1
	}
	cell, _ := executionImmediate(semanticabi.TagKindBool, 0, payload)
	return cell
}

func valueBool(cell executionValue) (bool, error) {
	if cell.tag() != semanticabi.TagKindBool {
		return false, fmt.Errorf("semanticruntime: value tag %d is not bool", cell.tag())
	}
	return cell.payload() != 0, nil
}

func (executor *Executor) truthy(value executionValue) (bool, error) {
	switch value.tag() {
	case semanticabi.TagKindBool:
		return value.payload() != 0, nil
	case semanticabi.TagKindNil, semanticabi.TagKindError:
		return false, nil
	case semanticabi.TagKindStructInstance:
		definition, err := executor.cellDefinition(value)
		if err != nil {
			return false, err
		}
		return !executor.errorTypes[definition], nil
	case semanticabi.TagKindInterfaceValue:
		slot, err := executor.instance.Heap().resolveSlot(semanticabi.ObjectID(value.payload()))
		if err != nil {
			return false, err
		}
		if slot.object.LayoutID != semanticabi.LayoutInterfaceValue ||
			len(slot.object.Fields) < 2 || len(slot.object.Fields[1].Cells) != 1 {
			return false, fmt.Errorf("semanticruntime: malformed interface value")
		}
		return executor.truthy(executionCell(slot.object.Fields[1].Cells[0]))
	default:
		return true, nil
	}
}
