package interpreter

import (
	"math"
	"math/big"
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func TestBitshiftRangeDiagnostics(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	cases := []struct {
		name string
		expr ast.Expression
		msg  string
	}{
		{
			name: "NegativeShift",
			expr: ast.Bin(".<<", ast.Int(1), ast.Int(-1)),
			msg:  "shift out of range",
		},
		{
			name: "LargeShift",
			expr: ast.Bin(".>>", ast.Int(1), ast.Int(32)),
			msg:  "shift out of range",
		},
	}
	for _, tc := range cases {
		_, err := interp.evaluateExpression(tc.expr, env)
		if err == nil {
			t.Fatalf("%s: expected error", tc.name)
		}
		if err.Error() != tc.msg {
			t.Fatalf("%s: expected %q, got %q", tc.name, tc.msg, err.Error())
		}
	}
}

func TestBitwiseRequiresIntegerOperands(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	cases := []ast.Expression{
		ast.Bin(".&", ast.Int(1), ast.Flt(1.0)),
		ast.Bin(".|", ast.Flt(1.0), ast.Int(1)),
		ast.Bin(".^", ast.Flt(1.0), ast.Flt(1.0)),
	}
	for idx, expr := range cases {
		_, err := interp.evaluateExpression(expr, env)
		if err == nil {
			t.Fatalf("case %d: expected error", idx)
		}
		if err.Error() != "Bitwise requires integer operands" {
			t.Fatalf("case %d: expected 'Bitwise requires integer operands', got %q", idx, err.Error())
		}
	}
}

func TestDivisionByZeroDiagnostics(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	cases := []ast.Expression{
		ast.Bin("//", ast.Int(4), ast.Int(0)),
		ast.Bin("%", ast.Int(4), ast.Int(0)),
		ast.Bin("/%", ast.Int(4), ast.Int(0)),
	}
	for idx, expr := range cases {
		_, err := interp.evaluateExpression(expr, env)
		if err == nil {
			t.Fatalf("case %d: expected error", idx)
		}
		if err.Error() != "division by zero" {
			t.Fatalf("case %d: expected 'division by zero', got %q", idx, err.Error())
		}
	}
}

// `/` divides as f64 under IEEE-754 (spec §6.3.2): no error for a zero divisor.
func TestDivisionIsIEEE(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	cases := []struct {
		expr ast.Expression
		want string
	}{
		{ast.Bin("/", ast.Int(4), ast.Int(0)), "inf"},
		{ast.Bin("/", ast.Int(-4), ast.Int(0)), "-inf"},
		{ast.Bin("/", ast.Flt(0), ast.Flt(0)), "NaN"},
	}
	for idx, tc := range cases {
		got, err := interp.evaluateExpression(tc.expr, env)
		if err != nil {
			t.Fatalf("case %d: %v", idx, err)
		}
		if text := valueToString(got); text != tc.want {
			t.Fatalf("case %d: got %s, want %s", idx, text, tc.want)
		}
	}
}

func TestArithmeticMixedNumericTypes(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	cases := []struct {
		name   string
		expr   ast.Expression
		expect float64
	}{
		{"DivIntsPromoteToFloat", ast.Bin("/", ast.Int(5), ast.Int(2)), 2.5},
		{"AddMixed", ast.Bin("+", ast.Int(1), ast.Flt(1.5)), 2.5},
		{"SubMixed", ast.Bin("-", ast.Flt(2.5), ast.Int(1)), 1.5},
		{"MulMixed", ast.Bin("*", ast.Int(2), ast.Flt(3.5)), 7},
		{"DivMixed", ast.Bin("/", ast.Flt(7), ast.Int(2)), 3.5},
	}
	for _, tc := range cases {
		val, err := interp.evaluateExpression(tc.expr, env)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", tc.name, err)
		}
		fv, ok := val.(runtime.FloatValue)
		if !ok {
			t.Fatalf("%s: expected float result, got %#v", tc.name, val)
		}
		if math.Abs(fv.Val-tc.expect) > 1e-9 {
			t.Fatalf("%s: expected %v, got %v", tc.name, tc.expect, fv.Val)
		}
	}
}

func TestDivModRequiresIntegerOperands(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	cases := []struct {
		name string
		expr ast.Expression
	}{
		{"QuotientWithFloat", ast.Bin("//", ast.Int(5), ast.Flt(2))},
		{"RemainderWithFloat", ast.Bin("%", ast.Flt(5), ast.Int(2))},
		{"DivModStructWithFloat", ast.Bin("/%", ast.Flt(5), ast.Int(2))},
	}
	for _, tc := range cases {
		val, err := interp.evaluateExpression(tc.expr, env)
		if val != nil {
			t.Fatalf("%s: expected no value", tc.name)
		}
		if err == nil {
			t.Fatalf("%s: expected error", tc.name)
		}
		if !strings.Contains(err.Error(), "requires integer operands") {
			t.Fatalf("%s: expected integer operand diagnostic, got %q", tc.name, err.Error())
		}
	}
}

func TestDivModEuclidean(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()

	quot, err := interp.evaluateExpression(ast.Bin("//", ast.Int(-5), ast.Int(3)), env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	qVal, ok := quot.(runtime.IntegerValue)
	if !ok {
		t.Fatalf("expected integer quotient, got %#v", quot)
	}
	if qVal.BigInt().Cmp(big.NewInt(-2)) != 0 {
		t.Fatalf("expected quotient -2, got %v", qVal.Val)
	}

	rem, err := interp.evaluateExpression(ast.Bin("%", ast.Int(-5), ast.Int(3)), env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	rVal, ok := rem.(runtime.IntegerValue)
	if !ok {
		t.Fatalf("expected integer remainder, got %#v", rem)
	}
	if rVal.BigInt().Cmp(big.NewInt(1)) != 0 {
		t.Fatalf("expected remainder 1, got %v", rVal.Val)
	}
}

func TestDivModStructResult(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	val, err := interp.evaluateExpression(ast.Bin("/%", ast.Int(7), ast.Int(3)), env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	inst, ok := val.(*runtime.StructInstanceValue)
	if !ok {
		t.Fatalf("expected struct instance, got %#v", val)
	}
	if inst.Definition == nil || inst.Definition.Node == nil || inst.Definition.Node.ID == nil {
		t.Fatalf("expected DivMod struct definition")
	}
	if inst.Definition.Node.ID.Name != "DivMod" {
		t.Fatalf("expected DivMod struct, got %s", inst.Definition.Node.ID.Name)
	}
	if len(inst.TypeArguments) != 1 {
		t.Fatalf("expected one type argument, got %d", len(inst.TypeArguments))
	}
	if simple, ok := inst.TypeArguments[0].(*ast.SimpleTypeExpression); !ok || simple.Name.Name != "i32" {
		t.Fatalf("expected type argument i32, got %#v", inst.TypeArguments[0])
	}
	quotVal, ok := inst.Fields["quotient"].(runtime.IntegerValue)
	if !ok {
		t.Fatalf("expected integer quotient field, got %#v", inst.Fields["quotient"])
	}
	if quotVal.BigInt().Cmp(big.NewInt(2)) != 0 {
		t.Fatalf("expected quotient 2, got %v", quotVal.Val)
	}
	remVal, ok := inst.Fields["remainder"].(runtime.IntegerValue)
	if !ok {
		t.Fatalf("expected integer remainder field, got %#v", inst.Fields["remainder"])
	}
	if remVal.BigInt().Cmp(big.NewInt(1)) != 0 {
		t.Fatalf("expected remainder 1, got %v", remVal.Val)
	}
}

func TestRatioArithmetic(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	half := ast.Call("__able_ratio_from_float", ast.Flt(0.5))
	quarter := ast.Call("__able_ratio_from_float", ast.Flt(0.25))
	sum := ast.Bin("+", half, quarter)

	val, err := interp.evaluateExpression(sum, env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	inst, ok := val.(*runtime.StructInstanceValue)
	if !ok {
		t.Fatalf("expected Ratio struct instance, got %#v", val)
	}
	if inst.Definition == nil || inst.Definition.Node == nil || inst.Definition.Node.ID == nil || inst.Definition.Node.ID.Name != "Ratio" {
		t.Fatalf("expected Ratio struct definition")
	}
	numVal, ok := inst.Fields["num"].(runtime.IntegerValue)
	if !ok || numVal.BigInt().Cmp(big.NewInt(3)) != 0 {
		t.Fatalf("expected numerator 3, got %#v", inst.Fields["num"])
	}
	denVal, ok := inst.Fields["den"].(runtime.IntegerValue)
	if !ok || denVal.BigInt().Cmp(big.NewInt(4)) != 0 {
		t.Fatalf("expected denominator 4, got %#v", inst.Fields["den"])
	}
}

func TestRatioArithmeticAcceptsRawIntegerFields(t *testing.T) {
	interp := NewBytecode()
	def, err := interp.ensureRatioStruct()
	if err != nil {
		t.Fatalf("ensure Ratio struct: %v", err)
	}
	half := &runtime.StructInstanceValue{
		Definition: def,
		Fields: map[string]runtime.Value{
			"num": runtime.NewSmallInt(1, runtime.IntegerI64),
			"den": runtime.NewSmallInt(2, runtime.IntegerI64),
		},
	}
	quarter := &runtime.StructInstanceValue{
		Definition: def,
		Fields: map[string]runtime.Value{
			"num": bytecodeRawI64ResultValue(1),
			"den": bytecodeRawI64ResultValue(4),
		},
	}

	got, err := applyBinaryOperator(interp, "+", half, quarter)
	if err != nil {
		t.Fatalf("raw-field Ratio add failed: %v", err)
	}
	parts, ok := ratioPartsFromStruct(got)
	if !ok {
		t.Fatalf("raw-field Ratio add result = %#v, want Ratio", got)
	}
	if parts.num.Cmp(big.NewInt(3)) != 0 || parts.den.Cmp(big.NewInt(4)) != 0 {
		t.Fatalf("raw-field Ratio add = %s/%s, want 3/4", parts.num, parts.den)
	}
}

func TestRatioMixesWithIntegers(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	half := ast.Call("__able_ratio_from_float", ast.Flt(0.5))
	expr := ast.Bin("-", half, ast.Int(1))

	val, err := interp.evaluateExpression(expr, env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	inst, ok := val.(*runtime.StructInstanceValue)
	if !ok {
		t.Fatalf("expected Ratio struct instance, got %#v", val)
	}
	numVal, ok := inst.Fields["num"].(runtime.IntegerValue)
	if !ok || numVal.BigInt().Cmp(big.NewInt(-1)) != 0 {
		t.Fatalf("expected numerator -1, got %#v", inst.Fields["num"])
	}
	denVal, ok := inst.Fields["den"].(runtime.IntegerValue)
	if !ok || denVal.BigInt().Cmp(big.NewInt(2)) != 0 {
		t.Fatalf("expected denominator 2, got %#v", inst.Fields["den"])
	}
}

func TestRatioDivisionByZero(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	half := ast.Call("__able_ratio_from_float", ast.Flt(0.5))
	zero := ast.Call("__able_ratio_from_float", ast.Flt(0.0))
	_, err := interp.evaluateExpression(ast.Bin("/", half, zero), env)
	if err == nil {
		t.Fatalf("expected division by zero error")
	}
	if err.Error() != "division by zero" {
		t.Fatalf("expected division by zero message, got %q", err.Error())
	}
}

func TestHashHelperBuiltins(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	f32Type := ast.FloatTypeF32
	f64Type := ast.FloatTypeF64
	u64Type := ast.IntegerTypeU64

	f32Bits, err := interp.evaluateExpression(ast.Call("__able_f32_bits", ast.FltTyped(1.5, &f32Type)), env)
	if err != nil {
		t.Fatalf("f32 bits failed: %v", err)
	}
	f32Val, ok := f32Bits.(runtime.IntegerValue)
	if !ok || f32Val.TypeSuffix != runtime.IntegerU32 {
		t.Fatalf("expected u32 from __able_f32_bits, got %#v", f32Bits)
	}
	if f32Val.BigInt().Cmp(big.NewInt(0x3fc00000)) != 0 {
		t.Fatalf("unexpected f32 bits %v", f32Val.Val)
	}

	f64Bits, err := interp.evaluateExpression(ast.Call("__able_f64_bits", ast.FltTyped(1.5, &f64Type)), env)
	if err != nil {
		t.Fatalf("f64 bits failed: %v", err)
	}
	f64Val, ok := f64Bits.(runtime.IntegerValue)
	if !ok || f64Val.TypeSuffix != runtime.IntegerU64 {
		t.Fatalf("expected u64 from __able_f64_bits, got %#v", f64Bits)
	}
	if f64Val.BigInt().Cmp(big.NewInt(0x3ff8000000000000)) != 0 {
		t.Fatalf("unexpected f64 bits %v", f64Val.Val)
	}

	f64Root, err := interp.evaluateExpression(ast.Call("__able_f64_sqrt", ast.FltTyped(6.25, &f64Type)), env)
	if err != nil {
		t.Fatalf("f64 sqrt failed: %v", err)
	}
	rootVal, ok := f64Root.(runtime.FloatValue)
	if !ok || rootVal.TypeSuffix != runtime.FloatF64 || math.Abs(rootVal.Val-2.5) > 1e-15 {
		t.Fatalf("expected f64 2.5 from __able_f64_sqrt, got %#v", f64Root)
	}

	max := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))
	u64Mul, err := interp.evaluateExpression(
		ast.Call("__able_u64_mul", ast.IntBig(max, &u64Type), ast.IntTyped(2, &u64Type)),
		env,
	)
	if err != nil {
		t.Fatalf("u64 mul failed: %v", err)
	}
	mulVal, ok := u64Mul.(runtime.IntegerValue)
	if !ok || mulVal.TypeSuffix != runtime.IntegerU64 {
		t.Fatalf("expected u64 from __able_u64_mul, got %#v", u64Mul)
	}
	expected := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(2))
	if mulVal.BigInt().Cmp(expected) != 0 {
		t.Fatalf("unexpected u64 mul %v", mulVal.Val)
	}
}

func TestMixedNumericComparisons(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	cases := []struct {
		name   string
		expr   ast.Expression
		expect bool
	}{
		{"LessMixed", ast.Bin("<", ast.Int(2), ast.Flt(3.5)), true},
		{"GreaterMixed", ast.Bin(">", ast.Flt(3.5), ast.Int(2)), true},
		{"EqualMixed", ast.Bin("==", ast.Int(3), ast.Flt(3)), true},
		{"NotEqualMixed", ast.Bin("!=", ast.Int(3), ast.Flt(4)), true},
		{"LessMixedFalse", ast.Bin("<", ast.Flt(5), ast.Int(4)), false},
	}
	for _, tc := range cases {
		val, err := interp.evaluateExpression(tc.expr, env)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", tc.name, err)
		}
		bv, ok := val.(runtime.BoolValue)
		if !ok {
			t.Fatalf("%s: expected bool, got %#v", tc.name, val)
		}
		if bv.Val != tc.expect {
			t.Fatalf("%s: expected %v, got %v", tc.name, tc.expect, bv.Val)
		}
	}
}

func TestIntegerLiteralSuffixPreserved(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	i64 := ast.IntegerTypeI64
	literal := ast.IntBig(big.NewInt(9_007_199_254_740_993), &i64)
	val, err := interp.evaluateExpression(literal, env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	intVal, ok := val.(runtime.IntegerValue)
	if !ok {
		t.Fatalf("expected integer value, got %#v", val)
	}
	if intVal.TypeSuffix != runtime.IntegerI64 {
		t.Fatalf("expected type suffix i64, got %s", intVal.TypeSuffix)
	}
	expected := big.NewInt(0).SetInt64(0)
	expected.SetString("9007199254740993", 10)
	if intVal.BigInt().Cmp(expected) != 0 {
		t.Fatalf("expected %v, got %v", expected, intVal.Val)
	}
}

func TestIntegerArithmeticPromotion(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	i16 := ast.IntegerTypeI16
	u16 := ast.IntegerTypeU16
	expr := ast.Bin("+", ast.IntTyped(1, &i16), ast.IntTyped(2, &u16))
	val, err := interp.evaluateExpression(expr, env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	intVal, ok := val.(runtime.IntegerValue)
	if !ok {
		t.Fatalf("expected integer result, got %#v", val)
	}
	if intVal.TypeSuffix != runtime.IntegerI32 {
		t.Fatalf("expected promotion to i32, got %s", intVal.TypeSuffix)
	}
	if intVal.BigInt().Cmp(big.NewInt(3)) != 0 {
		t.Fatalf("expected value 3, got %v", intVal.Val)
	}
}

func TestUnsupportedBinaryOperatorError(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	cases := []struct {
		name string
		expr ast.Expression
		msg  string
	}{
		{"StringTimes", ast.Bin("*", ast.Str("hi"), ast.Str("there")), "Arithmetic requires numeric operands"},
		{"BoolPlus", ast.Bin("+", ast.Bool(true), ast.Bool(false)), "Arithmetic requires numeric operands"},
	}
	for _, tc := range cases {
		_, err := interp.evaluateExpression(tc.expr, env)
		if err == nil {
			t.Fatalf("%s: expected error", tc.name)
		}
		if err.Error() != tc.msg {
			t.Fatalf("%s: expected %q, got %q", tc.name, tc.msg, err.Error())
		}
	}
}

func TestStringConcatRequiresStrings(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	_, err := interp.evaluateExpression(ast.Bin("+", ast.Str("hi"), ast.Int(2)), env)
	if err == nil {
		t.Fatalf("expected concat error")
	}
	if err.Error() != "Arithmetic requires numeric operands" {
		t.Fatalf("expected string concat error, got %q", err.Error())
	}
}

func TestComparisonTypeErrors(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	cases := []ast.Expression{
		ast.Bin("<", ast.Str("a"), ast.Int(1)),
		ast.Bin("<", ast.Bool(true), ast.Int(1)),
	}
	for idx, expr := range cases {
		_, err := interp.evaluateExpression(expr, env)
		if err == nil {
			t.Fatalf("case %d: expected error", idx)
		}
		if err.Error() != "Arithmetic requires numeric operands" {
			t.Fatalf("case %d: unexpected error %v", idx, err)
		}
	}
}

func TestLogicalOperandsTruthiness(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	cases := []struct {
		name     string
		expr     ast.Expression
		kind     string
		intValue int64
		boolVal  bool
	}{
		{"LogicalAndTruthy", ast.Bin("&&", ast.Int(1), ast.Int(2)), "int", 2, false},
		{"LogicalAndNil", ast.Bin("&&", ast.Nil(), ast.Int(2)), "nil", 0, false},
		{"LogicalOrTruthy", ast.Bin("||", ast.Int(0), ast.Int(2)), "int", 0, false},
		{"LogicalOrFalse", ast.Bin("||", ast.Bool(false), ast.Int(2)), "int", 2, false},
	}
	for _, tc := range cases {
		val, err := interp.evaluateExpression(tc.expr, env)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", tc.name, err)
		}
		switch tc.kind {
		case "int":
			intVal, ok := val.(runtime.IntegerValue)
			if !ok || intVal.BigInt().Cmp(bigInt(tc.intValue)) != 0 {
				t.Fatalf("%s: expected int %d, got %#v", tc.name, tc.intValue, val)
			}
		case "bool":
			boolVal, ok := val.(runtime.BoolValue)
			if !ok || boolVal.Val != tc.boolVal {
				t.Fatalf("%s: expected bool %v, got %#v", tc.name, tc.boolVal, val)
			}
		case "nil":
			if _, ok := val.(runtime.NilValue); !ok {
				t.Fatalf("%s: expected nil, got %#v", tc.name, val)
			}
		default:
			t.Fatalf("%s: unknown expectation %q", tc.name, tc.kind)
		}
	}
}

func TestRangeBoundariesMustBeNumeric(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	_, err := interp.evaluateExpression(ast.Range(ast.Bool(true), ast.Int(5), true), env)
	if err == nil {
		t.Fatalf("expected range error")
	}
	if err.Error() != "Range boundaries must be numeric" {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = interp.evaluateExpression(ast.Range(ast.Int(1), ast.Bool(false), false), env)
	if err == nil {
		t.Fatalf("expected range error for end")
	}
	if err.Error() != "Range boundaries must be numeric" {
		t.Fatalf("unexpected error for end: %v", err)
	}
}

func TestBitshiftRangeChecks(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()
	cases := []struct {
		name string
		expr ast.Expression
	}{
		{"ShiftLeftOutOfRange", ast.Bin(".<<", ast.Int(1), ast.Int(32))},
		{"ShiftRightOutOfRange", ast.Bin(".>>", ast.Int(1), ast.Int(33))},
	}
	for _, tc := range cases {
		if _, err := interp.evaluateExpression(tc.expr, env); err == nil {
			t.Fatalf("%s: expected shift out of range error", tc.name)
		} else if err.Error() != "shift out of range" {
			t.Fatalf("%s: unexpected error %v", tc.name, err)
		}
	}

	errModule := ast.Mod([]ast.Statement{
		ast.Assign(ast.ID("x"), ast.Int(1)),
		ast.AssignOp(ast.AssignmentShiftL, ast.ID("x"), ast.Int(32)),
	}, nil, nil)
	if _, _, err := interp.EvaluateModule(errModule); err == nil {
		t.Fatalf("expected compound shift to fail")
	} else if err.Error() != "shift out of range" {
		t.Fatalf("unexpected error from compound shift: %v", err)
	}

	okModule := ast.Mod([]ast.Statement{
		ast.Assign(ast.ID("x"), ast.Int(1)),
		ast.AssignOp(ast.AssignmentShiftL, ast.ID("x"), ast.Int(3)),
		ast.ID("x"),
	}, nil, nil)
	// Run on a fresh interpreter to avoid clashing with previous declarations.
	interp = New()
	result, _, err := interp.EvaluateModule(okModule)
	if err != nil {
		t.Fatalf("compound shift module failed: %v", err)
	}
	intVal, ok := result.(runtime.IntegerValue)
	if !ok || intVal.BigInt().Cmp(bigInt(8)) != 0 {
		t.Fatalf("expected 8 after shift, got %#v", result)
	}
}

func TestBitwiseTypedIntegerSmallFastPathSemantics(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()

	u8 := ast.IntegerTypeU8
	unsignedVal, err := interp.evaluateExpression(
		ast.Bin(".|", ast.IntTyped(0x40, &u8), ast.IntTyped(0x02, &u8)),
		env,
	)
	if err != nil {
		t.Fatalf("unsigned bitwise or failed: %v", err)
	}
	unsignedInt, ok := unsignedVal.(runtime.IntegerValue)
	if !ok {
		t.Fatalf("expected unsigned integer result, got %#v", unsignedVal)
	}
	if unsignedInt.TypeSuffix != runtime.IntegerU8 || unsignedInt.BigInt().Cmp(big.NewInt(0x42)) != 0 {
		t.Fatalf("unsigned bitwise or = %#v, want u8 0x42", unsignedVal)
	}

	i8 := ast.IntegerTypeI8
	signedVal, err := interp.evaluateExpression(
		ast.Bin(".^", ast.IntTyped(-1, &i8), ast.IntTyped(1, &i8)),
		env,
	)
	if err != nil {
		t.Fatalf("signed bitwise xor failed: %v", err)
	}
	signedInt, ok := signedVal.(runtime.IntegerValue)
	if !ok {
		t.Fatalf("expected signed integer result, got %#v", signedVal)
	}
	if signedInt.TypeSuffix != runtime.IntegerI8 || signedInt.BigInt().Cmp(big.NewInt(-2)) != 0 {
		t.Fatalf("signed bitwise xor = %#v, want i8 -2", signedVal)
	}
}

func TestBitshiftTypedIntegerSmallFastPathSemantics(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()

	u32 := ast.IntegerTypeU32
	unsignedShift, err := interp.evaluateExpression(
		ast.Bin(">>", ast.IntTyped(8, &u32), ast.IntTyped(1, &u32)),
		env,
	)
	if err != nil {
		t.Fatalf("unsigned shift failed: %v", err)
	}
	unsignedInt, ok := unsignedShift.(runtime.IntegerValue)
	if !ok {
		t.Fatalf("expected unsigned integer result, got %#v", unsignedShift)
	}
	if unsignedInt.TypeSuffix != runtime.IntegerU32 || unsignedInt.BigInt().Cmp(big.NewInt(4)) != 0 {
		t.Fatalf("unsigned shift = %#v, want u32 4", unsignedShift)
	}

	i8 := ast.IntegerTypeI8
	signedRightShift, err := interp.evaluateExpression(
		ast.Bin(">>", ast.IntTyped(-4, &i8), ast.IntTyped(1, &i8)),
		env,
	)
	if err != nil {
		t.Fatalf("signed right shift failed: %v", err)
	}
	signedRightInt, ok := signedRightShift.(runtime.IntegerValue)
	if !ok {
		t.Fatalf("expected signed integer result, got %#v", signedRightShift)
	}
	if signedRightInt.TypeSuffix != runtime.IntegerI8 || signedRightInt.BigInt().Cmp(big.NewInt(-2)) != 0 {
		t.Fatalf("signed right shift = %#v, want i8 -2", signedRightShift)
	}

	signedLeftShift, err := interp.evaluateExpression(
		ast.Bin("<<", ast.IntTyped(-1, &i8), ast.IntTyped(1, &i8)),
		env,
	)
	if err != nil {
		t.Fatalf("signed left shift failed: %v", err)
	}
	signedLeftInt, ok := signedLeftShift.(runtime.IntegerValue)
	if !ok {
		t.Fatalf("expected signed integer result, got %#v", signedLeftShift)
	}
	if signedLeftInt.TypeSuffix != runtime.IntegerI8 || signedLeftInt.BigInt().Cmp(big.NewInt(-2)) != 0 {
		t.Fatalf("signed left shift = %#v, want i8 -2", signedLeftShift)
	}

	// Left shift discards the bits shifted out of the width.
	u8 := ast.IntegerTypeU8
	wrapped, err := interp.evaluateExpression(
		ast.Bin("<<", ast.IntTyped(192, &u8), ast.IntTyped(1, &u8)),
		env,
	)
	if err != nil {
		t.Fatalf("unsigned left shift failed: %v", err)
	}
	wrappedInt, ok := wrapped.(runtime.IntegerValue)
	if !ok || wrappedInt.TypeSuffix != runtime.IntegerU8 || wrappedInt.BigInt().Cmp(big.NewInt(128)) != 0 {
		t.Fatalf("unsigned left shift = %#v, want u8 128", wrapped)
	}
}

func TestBitwiseTypedIntegerPromotionSemantics(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()

	i16 := ast.IntegerTypeI16
	u16 := ast.IntegerTypeU16
	val, err := interp.evaluateExpression(
		ast.Bin(".&", ast.IntTyped(-1, &i16), ast.IntTyped(255, &u16)),
		env,
	)
	if err != nil {
		t.Fatalf("mixed bitwise and failed: %v", err)
	}
	intVal, ok := val.(runtime.IntegerValue)
	if !ok {
		t.Fatalf("expected integer result, got %#v", val)
	}
	if intVal.TypeSuffix != runtime.IntegerI32 || intVal.BigInt().Cmp(big.NewInt(255)) != 0 {
		t.Fatalf("mixed bitwise and = %#v, want i32 255", val)
	}
}

func TestMixedNumericOperations(t *testing.T) {
	interp := New()
	env := interp.GlobalEnvironment()

	sum := ast.Bin("+", ast.Int(2), ast.Flt(1.5))
	val, err := interp.evaluateExpression(sum, env)
	if err != nil {
		t.Fatalf("mixed arithmetic failed: %v", err)
	}
	flt, ok := val.(runtime.FloatValue)
	if !ok {
		t.Fatalf("expected float result, got %#v", val)
	}
	if math.Abs(flt.Val-3.5) > 1e-9 {
		t.Fatalf("expected 3.5, got %v", flt.Val)
	}

	eq := ast.Bin("==", ast.Int(3), ast.Flt(3.0))
	eqVal, err := interp.evaluateExpression(eq, env)
	if err != nil {
		t.Fatalf("mixed equality failed: %v", err)
	}
	if b, ok := eqVal.(runtime.BoolValue); !ok || !b.Val {
		t.Fatalf("expected equality to hold, got %#v", eqVal)
	}

	lt := ast.Bin("<", ast.Int(2), ast.Flt(3.5))
	ltVal, err := interp.evaluateExpression(lt, env)
	if err != nil {
		t.Fatalf("mixed comparison failed: %v", err)
	}
	if b, ok := ltVal.(runtime.BoolValue); !ok || !b.Val {
		t.Fatalf("expected comparison to be true, got %#v", ltVal)
	}
}
