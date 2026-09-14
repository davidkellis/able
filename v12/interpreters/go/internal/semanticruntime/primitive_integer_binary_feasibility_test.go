package semanticruntime_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"strings"
	"testing"
)

const (
	primitiveIntegerOK primitiveIntegerError = iota
	primitiveIntegerDivisionByZero
	primitiveIntegerUnsupported
)

type primitiveIntegerError uint8

type primitiveIntegerOpcode uint8

const (
	primitiveIntegerAdd primitiveIntegerOpcode = iota + 1
	primitiveIntegerSubtract
	primitiveIntegerMultiply
	primitiveIntegerDivide
	primitiveIntegerRemainder
	primitiveIntegerAnd
	primitiveIntegerOr
	primitiveIntegerXor
	primitiveIntegerShiftLeft
	primitiveIntegerShiftRight
	primitiveIntegerLess
	primitiveIntegerLessEqual
	primitiveIntegerGreater
	primitiveIntegerGreaterEqual
	primitiveIntegerEqual
	primitiveIntegerNotEqual
)

type primitiveIntegerCarrier struct {
	aux    uint32
	bits   uint8
	signed bool
}

type primitiveIntegerPlan struct {
	Opcode     primitiveIntegerOpcode  `json:"opcode"`
	LeftAux    uint32                  `json:"left_aux"`
	RightAux   uint32                  `json:"right_aux"`
	ResultAux  uint32                  `json:"result_aux"`
	ResultBool bool                    `json:"result_bool"`
	Left       primitiveIntegerCarrier `json:"-"`
	Right      primitiveIntegerCarrier `json:"-"`
	Result     primitiveIntegerCarrier `json:"-"`
}

type primitiveIntegerValue struct {
	aux     uint32
	payload uint64
	boolean bool
}

type primitiveIntegerWork struct {
	operator   string
	resultType string
	left       primitiveIntegerValue
	right      primitiveIntegerValue
	plan       primitiveIntegerPlan
}

var primitiveIntegerBenchmarkSink primitiveIntegerValue

func TestPrimitiveIntegerBinaryPlanFailsClosed(t *testing.T) {
	tests := []struct {
		name, operator, left, right, result string
		staticNominal                       bool
		want                                bool
	}{
		{name: "small arithmetic", operator: "+", left: "i64", right: "i64", result: "i64", want: true},
		{name: "mixed comparison", operator: "<", left: "i64", right: "u32", result: "bool", want: true},
		{name: "dynamic left", operator: "+", left: "Any", right: "i64", result: "i64"},
		{name: "nominal left", operator: "+", left: "Meter", right: "i64", result: "i64"},
		{name: "qualified primitive alias", operator: "+", left: "pkg.i64", right: "i64", result: "i64"},
		{name: "generic spelling", operator: "+", left: "i64<T>", right: "i64", result: "i64"},
		{name: "whitespace spelling", operator: "+", left: " i64 ", right: "i64", result: "i64"},
		{name: "float division", operator: "/", left: "i64", right: "i64", result: "f64"},
		{name: "unknown operator", operator: "**", left: "i64", right: "i64", result: "i64"},
		{name: "comparison integer result", operator: "==", left: "i64", right: "i64", result: "i64"},
		{name: "arithmetic bool result", operator: "+", left: "i64", right: "i64", result: "bool"},
		{name: "narrow arithmetic result", operator: "+", left: "i64", right: "i64", result: "i32"},
		{name: "wide left", operator: "+", left: "i128", right: "i128", result: "i128"},
		{name: "wide right", operator: ".<<", left: "u64", right: "u128", result: "u128"},
		{name: "static nominal dispatch", operator: "+", left: "i64", right: "i64", result: "i64", staticNominal: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, ok := preparePrimitiveIntegerPlan(
				test.operator, test.left, test.right, test.result, test.staticNominal,
			)
			if ok != test.want {
				t.Fatalf("prepare=%t want %t", ok, test.want)
			}
		})
	}
}

func TestPrimitiveIntegerBinaryPlanMatchesCurrentSmallExecution(t *testing.T) {
	operators := []string{
		"+", "-", "*", "//", "%", "&", ".&", "|", ".|", "^", ".^",
		"<<", ".<<", ">>", ".>>", "<", "<=", ">", ">=", "==", "!=",
	}
	types := []string{"i8", "i16", "i32", "i64", "isize", "ArrayHandle", "u8", "u16", "u32", "u64", "usize"}
	values := []uint64{0, 1, 2, 7, 31, 63, math.MaxUint32, math.MaxUint64, uint64(math.MaxInt64)}
	checked := 0
	for _, operator := range operators {
		for _, leftType := range types {
			for _, rightType := range types {
				leftCarrier, _ := exactSmallPrimitiveIntegerCarrier(leftType)
				rightCarrier, _ := exactSmallPrimitiveIntegerCarrier(rightType)
				resultType := promotedPrimitiveIntegerType(leftCarrier, rightCarrier)
				if primitiveBinaryComparison(operator) {
					resultType = "bool"
				}
				plan, ok := preparePrimitiveIntegerPlan(operator, leftType, rightType, resultType, false)
				if !ok {
					continue
				}
				for _, leftPayload := range values {
					for _, rightPayload := range values {
						if (operator == "//" || operator == "%") &&
							(rightPayload == 0 || signedDivisionOverflow(leftPayload, leftCarrier, rightPayload, rightCarrier)) {
							continue
						}
						left := primitiveIntegerValue{aux: leftCarrier.aux, payload: maskPrimitiveInteger(leftPayload, leftCarrier.bits)}
						right := primitiveIntegerValue{aux: rightCarrier.aux, payload: maskPrimitiveInteger(rightPayload, rightCarrier.bits)}
						want, wantError := currentSmallPrimitiveIntegerBinary(operator, resultType, left, right)
						got, gotError := executePrimitiveIntegerPlan(plan, left, right)
						if gotError != wantError || got != want {
							t.Fatalf("%s %s(%#x) %s(%#x) -> %s: got=%+v/%d want=%+v/%d",
								leftType, operator, left.payload, rightType, right.payload, resultType,
								got, gotError, want, wantError)
						}
						checked++
					}
				}
			}
		}
	}
	if checked < 100_000 {
		t.Fatalf("checked only %d small primitive executions", checked)
	}
	t.Logf("matched current small-integer execution across %d boundary cases", checked)
}

func TestPrimitiveIntegerBinaryPlanRejectsRuntimeCarrierDrift(t *testing.T) {
	plan, ok := preparePrimitiveIntegerPlan("+", "i64", "i64", "i64", false)
	if !ok {
		t.Fatal("expected i64 plan")
	}
	left := primitiveIntegerValue{aux: plan.LeftAux, payload: 1}
	right := primitiveIntegerValue{aux: plan.RightAux, payload: 2}
	if _, result := executePrimitiveIntegerPlan(plan, primitiveIntegerValue{aux: 3, payload: 1}, right); result != primitiveIntegerUnsupported {
		t.Fatalf("left drift result=%d", result)
	}
	if _, result := executePrimitiveIntegerPlan(plan, left, primitiveIntegerValue{aux: 9, payload: 2}); result != primitiveIntegerUnsupported {
		t.Fatalf("right drift result=%d", result)
	}
}

func TestPrimitiveIntegerBinaryPlanEncodingIsDeterministic(t *testing.T) {
	shapes := [][4]string{
		{"+", "i64", "i64", "i64"},
		{"*", "i64", "i64", "i64"},
		{"==", "i64", "i64", "bool"},
		{"<", "i64", "i32", "bool"},
		{".>>", "u64", "u32", "u64"},
	}
	plans := make([]primitiveIntegerPlan, 0, len(shapes))
	for _, shape := range shapes {
		plan, ok := preparePrimitiveIntegerPlan(shape[0], shape[1], shape[2], shape[3], false)
		if !ok {
			t.Fatalf("shape rejected: %v", shape)
		}
		plans = append(plans, plan)
	}
	encoded, err := json.Marshal(plans)
	if err != nil {
		t.Fatal(err)
	}
	for run := 0; run < 3; run++ {
		again, err := json.Marshal(plans)
		if err != nil || string(again) != string(encoded) {
			t.Fatalf("encoding run %d changed: %v", run+1, err)
		}
	}
	digest := sha256.Sum256(encoded)
	t.Logf("plans=%d encoded_bytes=%d sha256=%s", len(plans), len(encoded), hex.EncodeToString(digest[:]))
}

func TestPrimitiveIntegerBinaryFeasibilityAllocations(t *testing.T) {
	work := primitiveIntegerBenchmarkWork(t)
	baseline := testing.AllocsPerRun(10_000, func() {
		primitiveIntegerBenchmarkSink, _ = currentSmallPrimitiveIntegerBinary(
			work[0].operator, work[0].resultType, work[0].left, work[0].right,
		)
	})
	predecoded := testing.AllocsPerRun(10_000, func() {
		primitiveIntegerBenchmarkSink, _ = executePrimitiveIntegerPlan(work[0].plan, work[0].left, work[0].right)
	})
	if baseline != 0 || predecoded != 0 {
		t.Fatalf("allocations baseline=%f predecoded=%f", baseline, predecoded)
	}
	t.Logf("allocations/op baseline=%.0f predecoded=%.0f", baseline, predecoded)
}

func BenchmarkPrimitiveIntegerBinaryFeasibility(b *testing.B) {
	work := primitiveIntegerBenchmarkWork(b)
	b.Run("current-string-and-type-dispatch", func(b *testing.B) {
		var result primitiveIntegerValue
		for index := 0; index < b.N; index++ {
			item := work[index%len(work)]
			result, _ = currentSmallPrimitiveIntegerBinary(item.operator, item.resultType, item.left, item.right)
		}
		primitiveIntegerBenchmarkSink = result
	})
	b.Run("predecoded-plan", func(b *testing.B) {
		var result primitiveIntegerValue
		for index := 0; index < b.N; index++ {
			item := work[index%len(work)]
			result, _ = executePrimitiveIntegerPlan(item.plan, item.left, item.right)
		}
		primitiveIntegerBenchmarkSink = result
	})
}

func primitiveIntegerBenchmarkWork(tb testing.TB) []primitiveIntegerWork {
	tb.Helper()
	shapes := []struct {
		operator, result string
		left, right      uint64
	}{
		{operator: "+", result: "i64", left: 11, right: 19},
		{operator: "*", result: "i64", left: 97, right: 13},
		{operator: "==", result: "bool", left: 144, right: 144},
		{operator: "-", result: "i64", left: 9981, right: 113},
		{operator: ".&", result: "i64", left: 0xff07, right: 0x0ff0},
		{operator: ".<<", result: "i64", left: 7, right: 3},
		{operator: ">", result: "bool", left: 9001, right: 8999},
		{operator: ".>>", result: "i64", left: 0x7000, right: 5},
	}
	work := make([]primitiveIntegerWork, 0, len(shapes))
	for _, shape := range shapes {
		plan, ok := preparePrimitiveIntegerPlan(shape.operator, "i64", "i64", shape.result, false)
		if !ok {
			tb.Fatalf("benchmark plan rejected: %+v", shape)
		}
		work = append(work, primitiveIntegerWork{
			operator: shape.operator, resultType: shape.result,
			left:  primitiveIntegerValue{aux: 4, payload: shape.left},
			right: primitiveIntegerValue{aux: 4, payload: shape.right},
			plan:  plan,
		})
	}
	return work
}

func preparePrimitiveIntegerPlan(operator, leftType, rightType, resultType string, staticNominal bool) (primitiveIntegerPlan, bool) {
	if staticNominal || operator == "/" {
		return primitiveIntegerPlan{}, false
	}
	left, leftOK := exactSmallPrimitiveIntegerCarrier(leftType)
	right, rightOK := exactSmallPrimitiveIntegerCarrier(rightType)
	opcode, operatorOK := primitiveIntegerOpcodeFor(operator)
	if !leftOK || !rightOK || !operatorOK {
		return primitiveIntegerPlan{}, false
	}
	plan := primitiveIntegerPlan{
		Opcode: opcode, LeftAux: left.aux, RightAux: right.aux,
		Left: left, Right: right,
	}
	if primitiveBinaryComparison(operator) {
		if resultType != "bool" {
			return primitiveIntegerPlan{}, false
		}
		plan.ResultBool = true
		return plan, true
	}
	result, resultOK := exactSmallPrimitiveIntegerCarrier(resultType)
	if !resultOK || result.bits < left.bits || result.bits < right.bits {
		return primitiveIntegerPlan{}, false
	}
	plan.ResultAux = result.aux
	plan.Result = result
	return plan, true
}

func exactSmallPrimitiveIntegerCarrier(name string) (primitiveIntegerCarrier, bool) {
	var carrier primitiveIntegerCarrier
	switch name {
	case "i8":
		carrier = primitiveIntegerCarrier{aux: 1, bits: 8, signed: true}
	case "i16":
		carrier = primitiveIntegerCarrier{aux: 2, bits: 16, signed: true}
	case "i32":
		carrier = primitiveIntegerCarrier{aux: 3, bits: 32, signed: true}
	case "i64", "isize", "ArrayHandle":
		carrier = primitiveIntegerCarrier{aux: 4, bits: 64, signed: true}
	case "u8":
		carrier = primitiveIntegerCarrier{aux: 6, bits: 8}
	case "u16":
		carrier = primitiveIntegerCarrier{aux: 7, bits: 16}
	case "u32":
		carrier = primitiveIntegerCarrier{aux: 8, bits: 32}
	case "u64", "usize":
		carrier = primitiveIntegerCarrier{aux: 9, bits: 64}
	default:
		return primitiveIntegerCarrier{}, false
	}
	return carrier, true
}

func runtimePrimitiveIntegerCarrier(aux uint32) primitiveIntegerCarrier {
	aux &^= uint32(1 << 31)
	switch aux {
	case 1:
		return primitiveIntegerCarrier{aux: aux, bits: 8, signed: true}
	case 2:
		return primitiveIntegerCarrier{aux: aux, bits: 16, signed: true}
	case 0, 3:
		return primitiveIntegerCarrier{aux: aux, bits: 32, signed: true}
	case 4:
		return primitiveIntegerCarrier{aux: aux, bits: 64, signed: true}
	case 6:
		return primitiveIntegerCarrier{aux: aux, bits: 8}
	case 7:
		return primitiveIntegerCarrier{aux: aux, bits: 16}
	case 8:
		return primitiveIntegerCarrier{aux: aux, bits: 32}
	case 9:
		return primitiveIntegerCarrier{aux: aux, bits: 64}
	default:
		return primitiveIntegerCarrier{aux: aux, bits: 64, signed: true}
	}
}

func primitiveIntegerOpcodeFor(operator string) (primitiveIntegerOpcode, bool) {
	switch operator {
	case "+":
		return primitiveIntegerAdd, true
	case "-":
		return primitiveIntegerSubtract, true
	case "*":
		return primitiveIntegerMultiply, true
	case "//":
		return primitiveIntegerDivide, true
	case "%":
		return primitiveIntegerRemainder, true
	case "&", ".&":
		return primitiveIntegerAnd, true
	case "|", ".|":
		return primitiveIntegerOr, true
	case "^", ".^":
		return primitiveIntegerXor, true
	case "<<", ".<<":
		return primitiveIntegerShiftLeft, true
	case ">>", ".>>":
		return primitiveIntegerShiftRight, true
	case "<":
		return primitiveIntegerLess, true
	case "<=":
		return primitiveIntegerLessEqual, true
	case ">":
		return primitiveIntegerGreater, true
	case ">=":
		return primitiveIntegerGreaterEqual, true
	case "==":
		return primitiveIntegerEqual, true
	case "!=":
		return primitiveIntegerNotEqual, true
	default:
		return 0, false
	}
}

func executePrimitiveIntegerPlan(plan primitiveIntegerPlan, left, right primitiveIntegerValue) (primitiveIntegerValue, primitiveIntegerError) {
	if left.aux != plan.LeftAux || right.aux != plan.RightAux {
		return primitiveIntegerValue{}, primitiveIntegerUnsupported
	}
	if plan.ResultBool {
		comparison := comparePrimitiveInteger(left.payload, plan.Left, right.payload, plan.Right)
		return primitiveIntegerValue{boolean: comparePrimitiveOrder(plan.Opcode, comparison)}, primitiveIntegerOK
	}
	shift := uint(right.payload)
	var value uint64
	switch plan.Opcode {
	case primitiveIntegerAdd:
		value = left.payload + right.payload
	case primitiveIntegerSubtract:
		value = left.payload - right.payload
	case primitiveIntegerMultiply:
		value = left.payload * right.payload
	case primitiveIntegerDivide:
		if right.payload == 0 {
			return primitiveIntegerValue{}, primitiveIntegerDivisionByZero
		}
		if plan.Result.signed {
			quotient, _ := primitiveIntegerEuclideanDivMod(
				signedPrimitiveInteger(left.payload, plan.Left.bits),
				signedPrimitiveInteger(right.payload, plan.Right.bits),
			)
			value = uint64(quotient)
		} else {
			value = left.payload / right.payload
		}
	case primitiveIntegerRemainder:
		if right.payload == 0 {
			return primitiveIntegerValue{}, primitiveIntegerDivisionByZero
		}
		if plan.Result.signed {
			_, remainder := primitiveIntegerEuclideanDivMod(
				signedPrimitiveInteger(left.payload, plan.Left.bits),
				signedPrimitiveInteger(right.payload, plan.Right.bits),
			)
			value = uint64(remainder)
		} else {
			value = left.payload % right.payload
		}
	case primitiveIntegerAnd:
		value = left.payload & right.payload
	case primitiveIntegerOr:
		value = left.payload | right.payload
	case primitiveIntegerXor:
		value = left.payload ^ right.payload
	case primitiveIntegerShiftLeft:
		value = left.payload << shift
	case primitiveIntegerShiftRight:
		if plan.Result.signed {
			value = uint64(signedPrimitiveInteger(left.payload, plan.Left.bits) >> shift)
		} else {
			value = left.payload >> shift
		}
	default:
		return primitiveIntegerValue{}, primitiveIntegerUnsupported
	}
	return primitiveIntegerValue{aux: plan.ResultAux, payload: maskPrimitiveInteger(value, plan.Result.bits)}, primitiveIntegerOK
}

func currentSmallPrimitiveIntegerBinary(operator, resultType string, left, right primitiveIntegerValue) (primitiveIntegerValue, primitiveIntegerError) {
	leftCarrier := runtimePrimitiveIntegerCarrier(left.aux)
	rightCarrier := runtimePrimitiveIntegerCarrier(right.aux)
	if primitiveBinaryComparison(operator) {
		comparison := comparePrimitiveInteger(left.payload, leftCarrier, right.payload, rightCarrier)
		opcode, ok := primitiveIntegerOpcodeFor(operator)
		if !ok {
			return primitiveIntegerValue{}, primitiveIntegerUnsupported
		}
		return primitiveIntegerValue{boolean: comparePrimitiveOrder(opcode, comparison)}, primitiveIntegerOK
	}
	resultAux := runtimeIntegerAuxForType(resultType, promotedRuntimeIntegerAux(left.aux, right.aux))
	result := runtimePrimitiveIntegerCarrier(resultAux)
	shift := uint(right.payload)
	var value uint64
	switch operator {
	case "+":
		value = left.payload + right.payload
	case "-":
		value = left.payload - right.payload
	case "*":
		value = left.payload * right.payload
	case "//":
		if right.payload == 0 {
			return primitiveIntegerValue{}, primitiveIntegerDivisionByZero
		}
		if result.signed {
			quotient, _ := primitiveIntegerEuclideanDivMod(
				signedPrimitiveInteger(left.payload, leftCarrier.bits),
				signedPrimitiveInteger(right.payload, rightCarrier.bits),
			)
			value = uint64(quotient)
		} else {
			value = left.payload / right.payload
		}
	case "%":
		if right.payload == 0 {
			return primitiveIntegerValue{}, primitiveIntegerDivisionByZero
		}
		if result.signed {
			_, remainder := primitiveIntegerEuclideanDivMod(
				signedPrimitiveInteger(left.payload, leftCarrier.bits),
				signedPrimitiveInteger(right.payload, rightCarrier.bits),
			)
			value = uint64(remainder)
		} else {
			value = left.payload % right.payload
		}
	case "&", ".&":
		value = left.payload & right.payload
	case "|", ".|":
		value = left.payload | right.payload
	case "^", ".^":
		value = left.payload ^ right.payload
	case "<<", ".<<":
		value = left.payload << shift
	case ">>", ".>>":
		if result.signed {
			value = uint64(signedPrimitiveInteger(left.payload, leftCarrier.bits) >> shift)
		} else {
			value = left.payload >> shift
		}
	default:
		return primitiveIntegerValue{}, primitiveIntegerUnsupported
	}
	return primitiveIntegerValue{aux: result.aux, payload: maskPrimitiveInteger(value, result.bits)}, primitiveIntegerOK
}

func primitiveIntegerEuclideanDivMod(dividend, divisor int64) (int64, int64) {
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

func runtimeIntegerAuxForType(name string, fallback uint32) uint32 {
	name = strings.TrimSpace(name)
	if index := strings.IndexByte(name, '<'); index >= 0 {
		name = name[:index]
	}
	if index := strings.LastIndexByte(name, '.'); index >= 0 {
		name = name[index+1:]
	}
	if carrier, ok := exactSmallPrimitiveIntegerCarrier(name); ok {
		return carrier.aux
	}
	return fallback &^ uint32(1<<31)
}

func promotedRuntimeIntegerAux(left, right uint32) uint32 {
	left &^= uint32(1 << 31)
	right &^= uint32(1 << 31)
	if runtimePrimitiveIntegerCarrier(left).bits >= runtimePrimitiveIntegerCarrier(right).bits {
		return left
	}
	return right
}

func promotedPrimitiveIntegerType(left, right primitiveIntegerCarrier) string {
	chosen := left
	if right.bits > left.bits {
		chosen = right
	}
	switch chosen.aux {
	case 1:
		return "i8"
	case 2:
		return "i16"
	case 3:
		return "i32"
	case 4:
		return "i64"
	case 6:
		return "u8"
	case 7:
		return "u16"
	case 8:
		return "u32"
	default:
		return "u64"
	}
}

func comparePrimitiveInteger(operatorLeft uint64, left primitiveIntegerCarrier, operatorRight uint64, right primitiveIntegerCarrier) int {
	if left.signed && right.signed {
		return orderPrimitiveInt(signedPrimitiveInteger(operatorLeft, left.bits), signedPrimitiveInteger(operatorRight, right.bits))
	}
	if !left.signed && !right.signed {
		return orderPrimitiveUint(operatorLeft, operatorRight)
	}
	if left.signed {
		value := signedPrimitiveInteger(operatorLeft, left.bits)
		if value < 0 {
			return -1
		}
		return orderPrimitiveUint(uint64(value), operatorRight)
	}
	value := signedPrimitiveInteger(operatorRight, right.bits)
	if value < 0 {
		return 1
	}
	return orderPrimitiveUint(operatorLeft, uint64(value))
}

func comparePrimitiveOrder(operator primitiveIntegerOpcode, comparison int) bool {
	switch operator {
	case primitiveIntegerLess:
		return comparison < 0
	case primitiveIntegerLessEqual:
		return comparison <= 0
	case primitiveIntegerGreater:
		return comparison > 0
	case primitiveIntegerGreaterEqual:
		return comparison >= 0
	case primitiveIntegerEqual:
		return comparison == 0
	case primitiveIntegerNotEqual:
		return comparison != 0
	default:
		return false
	}
}

func orderPrimitiveInt(left, right int64) int {
	if left < right {
		return -1
	}
	if left > right {
		return 1
	}
	return 0
}

func orderPrimitiveUint(left, right uint64) int {
	if left < right {
		return -1
	}
	if left > right {
		return 1
	}
	return 0
}

func signedPrimitiveInteger(value uint64, width uint8) int64 {
	if width >= 64 {
		return int64(value)
	}
	shift := 64 - width
	return int64(value<<shift) >> shift
}

func maskPrimitiveInteger(value uint64, width uint8) uint64 {
	if width >= 64 {
		return value
	}
	return value & (uint64(1)<<width - 1)
}

func signedDivisionOverflow(left uint64, leftCarrier primitiveIntegerCarrier, right uint64, rightCarrier primitiveIntegerCarrier) bool {
	return leftCarrier.signed && rightCarrier.signed &&
		signedPrimitiveInteger(left, leftCarrier.bits) == math.MinInt64 &&
		signedPrimitiveInteger(right, rightCarrier.bits) == -1
}
