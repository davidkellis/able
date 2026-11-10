package interpreter

import (
	"math"
	"math/big"
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func TestBytecodeVM_BinaryFastPathIntegerParity(t *testing.T) {
	module := ast.Mod([]ast.Statement{
		ast.Assign(ast.ID("x"), ast.Int(9)),
		ast.Assign(ast.ID("y"), ast.Int(4)),
		ast.Bin("<=", ast.Bin("-", ast.ID("x"), ast.ID("y")), ast.Bin("+", ast.Int(2), ast.Int(3))),
	}, nil, nil)

	want := mustEvalModule(t, New(), module)
	got := runBytecodeModule(t, module)
	if !valuesEqual(got, want) {
		t.Fatalf("bytecode integer fast-path mismatch: got=%#v want=%#v", got, want)
	}
}

func TestBytecodeVM_DirectIntegerComparisonFastPath(t *testing.T) {
	lessLeft := runtime.NewSmallInt(4, runtime.IntegerI32)
	lessRight := runtime.NewSmallInt(9, runtime.IntegerI32)
	greaterLeft := runtime.NewSmallInt(9, runtime.IntegerI32)
	greaterRight := runtime.NewSmallInt(4, runtime.IntegerI32)
	equalLeft := runtime.NewSmallInt(7, runtime.IntegerI32)
	equalRight := runtime.NewSmallInt(7, runtime.IntegerI32)
	cases := []struct {
		name  string
		op    string
		left  runtime.Value
		right runtime.Value
		want  bool
	}{
		{name: "less", op: "<", left: lessLeft, right: lessRight, want: true},
		{name: "less_equal", op: "<=", left: lessLeft, right: lessRight, want: true},
		{name: "greater", op: ">", left: greaterLeft, right: greaterRight, want: true},
		{name: "greater_equal", op: ">=", left: greaterLeft, right: greaterRight, want: true},
		{name: "equal", op: "==", left: equalLeft, right: equalRight, want: true},
		{name: "not_equal", op: "!=", left: greaterLeft, right: greaterRight, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, handled := execBinaryDirectIntegerComparisonFast(tc.op, tc.left, tc.right)
			if !handled {
				t.Fatalf("expected fast path to handle %s", tc.op)
			}
			boolVal, ok := got.(runtime.BoolValue)
			if !ok {
				t.Fatalf("expected bool result, got %#v", got)
			}
			if boolVal.Val != tc.want {
				t.Fatalf("unexpected comparison result for %s: got=%v want=%v", tc.op, boolVal.Val, tc.want)
			}
		})
	}
}

func TestBytecodeVM_DirectIntegerComparisonRejectsNonIntegerKinds(t *testing.T) {
	values := [][2]runtime.Value{
		{runtime.BoolValue{Val: true}, runtime.BoolValue{Val: false}},
		{runtime.CharValue{Val: 'a'}, runtime.CharValue{Val: 'b'}},
		{runtime.StringValue{Val: "a"}, runtime.StringValue{Val: "b"}},
		{runtime.FloatValue{Val: 1, TypeSuffix: runtime.FloatF64}, runtime.FloatValue{Val: 2, TypeSuffix: runtime.FloatF64}},
		{bytecodeRawF32SlotValue(1), bytecodeRawF32SlotValue(2)},
		{bytecodeRawF64SlotValue(1), bytecodeRawF64SlotValue(2)},
	}
	for _, pair := range values {
		if result, handled := execBinaryDirectIntegerComparisonFast("==", pair[0], pair[1]); handled || result != nil {
			t.Fatalf("non-integer pair %T/%T = (%#v, %v), want unhandled", pair[0], pair[1], result, handled)
		}
	}
}

func TestBytecodeVM_DirectSmallIntegerComparisonFastPath(t *testing.T) {
	leftVal := runtime.NewSmallInt(4, runtime.IntegerI32)
	rightVal := runtime.NewSmallInt(9, runtime.IntegerI32)
	leftPtr := runtime.NewSmallInt(9, runtime.IntegerI32)
	rightPtr := runtime.NewSmallInt(4, runtime.IntegerI32)

	cases := []struct {
		name  string
		op    string
		left  runtime.Value
		right runtime.Value
		want  bool
	}{
		{name: "value_pair", op: "<", left: leftVal, right: rightVal, want: true},
		{name: "pointer_pair", op: ">", left: &leftPtr, right: &rightPtr, want: true},
		{name: "mixed_pair", op: ">=", left: &leftPtr, right: rightVal, want: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := bytecodeDirectIntegerCompare(tc.op, tc.left, tc.right)
			if !ok {
				t.Fatalf("expected direct small-int comparison to handle %s", tc.name)
			}
			if got.Val != tc.want {
				t.Fatalf("unexpected result for %s: got=%v want=%v", tc.name, got.Val, tc.want)
			}
		})
	}
}

func TestBytecodeVM_DirectIntegerLessEqualImmediateFastPath(t *testing.T) {
	right := runtime.NewSmallInt(9, runtime.IntegerI32)
	leftPtr := runtime.NewSmallInt(11, runtime.IntegerI64)
	bigLeft := runtime.NewBigIntValue(big.NewInt(4), runtime.IntegerI32)

	cases := []struct {
		name    string
		left    runtime.Value
		want    bool
		handled bool
	}{
		{name: "value_true", left: runtime.NewSmallInt(4, runtime.IntegerI32), want: true, handled: true},
		{name: "value_false", left: runtime.NewSmallInt(12, runtime.IntegerI32), want: false, handled: true},
		{name: "pointer_false", left: &leftPtr, want: false, handled: true},
		{name: "big_left_miss", left: bigLeft, handled: false},
		{name: "non_integer_miss", left: runtime.BoolValue{Val: true}, handled: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, handled := bytecodeDirectIntegerLessEqualImmediate(tc.left, right)
			if handled != tc.handled {
				t.Fatalf("handled mismatch: got=%v want=%v", handled, tc.handled)
			}
			if handled && got != tc.want {
				t.Fatalf("result mismatch: got=%v want=%v", got, tc.want)
			}
		})
	}
}

func TestBytecodeVM_DirectIntegerLessEqualImmediateRawFastPath(t *testing.T) {
	if got, handled := bytecodeDirectIntegerLessEqualImmediateRaw(runtime.NewSmallInt(4, runtime.IntegerI32), 9); !handled || !got {
		t.Fatalf("expected raw immediate compare to handle true small int, got=%v handled=%v", got, handled)
	}
	ptr := runtime.NewSmallInt(11, runtime.IntegerI32)
	if got, handled := bytecodeDirectIntegerLessEqualImmediateRaw(&ptr, 9); !handled || got {
		t.Fatalf("expected raw immediate compare to handle false pointer small int, got=%v handled=%v", got, handled)
	}
	if _, handled := bytecodeDirectIntegerLessEqualImmediateRaw(runtime.StringValue{Val: "x"}, 9); handled {
		t.Fatalf("expected raw immediate compare to miss non-integer values")
	}
}

func TestBytecodeVM_DirectSameTypeSmallIntPair(t *testing.T) {
	leftVal := runtime.NewSmallInt(6, runtime.IntegerI32)
	rightVal := runtime.NewSmallInt(3, runtime.IntegerI32)
	rightPtr := runtime.NewSmallInt(2, runtime.IntegerI32)
	otherType := runtime.NewSmallInt(2, runtime.IntegerI64)

	kind, left, right, ok := bytecodeDirectSameTypeSmallIntPair(leftVal, rightVal)
	if !ok {
		t.Fatalf("expected exact same-type small-int value pair to succeed")
	}
	if kind != runtime.IntegerI32 || left != 6 || right != 3 {
		t.Fatalf("unexpected exact same-type small-int pair: kind=%v left=%d right=%d", kind, left, right)
	}

	kind, left, right, ok = bytecodeDirectSameTypeSmallIntPair(leftVal, &rightPtr)
	if !ok {
		t.Fatalf("expected same-type small-int pair to succeed")
	}
	if kind != runtime.IntegerI32 || left != 6 || right != 2 {
		t.Fatalf("unexpected same-type small-int pair: kind=%v left=%d right=%d", kind, left, right)
	}

	if _, _, _, ok := bytecodeDirectSameTypeSmallIntPair(leftVal, otherType); ok {
		t.Fatalf("expected mismatched integer kinds to miss fast pair path")
	}

	rawI32Left := bytecodeRawI32SlotValue(7)
	rawI32Right := &bytecodeRawI32StackCell{Val: 4}
	kind, left, right, ok = bytecodeDirectSameTypeSmallIntPair(rawI32Left, rawI32Right)
	if !ok || kind != runtime.IntegerI32 || left != 7 || right != 4 {
		t.Fatalf("unexpected raw i32 pair: kind=%v left=%d right=%d ok=%v", kind, left, right, ok)
	}
	boxedI32 := runtime.NewSmallInt(3, runtime.IntegerI32)
	kind, left, right, ok = bytecodeDirectSameTypeSmallIntPair(rawI32Left, boxedI32)
	if !ok || kind != runtime.IntegerI32 || left != 7 || right != 3 {
		t.Fatalf("unexpected raw/boxed i32 pair: kind=%v left=%d right=%d ok=%v", kind, left, right, ok)
	}

	rawI64Left := bytecodeRawI64ResultValue(11)
	rawI64Right := &bytecodeRawI64SlotCell{Val: 5}
	kind, left, right, ok = bytecodeDirectSameTypeSmallIntPair(rawI64Left, rawI64Right)
	if !ok || kind != runtime.IntegerI64 || left != 11 || right != 5 {
		t.Fatalf("unexpected raw i64 pair: kind=%v left=%d right=%d ok=%v", kind, left, right, ok)
	}

	boxedU64 := runtime.NewSmallInt(5, runtime.IntegerU64)
	if _, _, _, ok := bytecodeDirectSameTypeSmallIntPair(rawI64Left, boxedU64); ok {
		t.Fatalf("expected raw i64 and boxed u64 pair to miss")
	}
	rawU64Left := bytecodeRawU64ResultValue(13)
	rawU64Right := bytecodeRawU64ResultValue(8)
	kind, left, right, ok = bytecodeDirectSameTypeSmallIntPair(rawU64Left, rawU64Right)
	if !ok || kind != runtime.IntegerU64 || left != 13 || right != 8 {
		t.Fatalf("unexpected fallback raw u64 pair: kind=%v left=%d right=%d ok=%v", kind, left, right, ok)
	}
}

func TestBytecodeVM_SubtractIntegerImmediateFast(t *testing.T) {
	leftVal := runtime.NewSmallInt(6, runtime.IntegerI32)
	leftPtr := runtime.NewSmallInt(9, runtime.IntegerI32)
	rightVal := runtime.NewSmallInt(2, runtime.IntegerI32)
	otherType := runtime.NewSmallInt(2, runtime.IntegerI64)

	got, handled, err := bytecodeSubtractIntegerImmediateFast(leftVal, rightVal)
	if err != nil {
		t.Fatalf("unexpected value-path error: %v", err)
	}
	if !handled {
		t.Fatalf("expected value-path immediate subtract fast path to handle operands")
	}
	kind, raw, ok := bytecodeRawIntegerValueInfo(got)
	if !ok || kind != runtime.IntegerI32 || raw != 4 {
		t.Fatalf("unexpected value-path immediate subtract raw result: got=%#v", got)
	}

	got, handled, err = bytecodeSubtractIntegerImmediateFast(&leftPtr, rightVal)
	if err != nil {
		t.Fatalf("unexpected pointer-path error: %v", err)
	}
	if !handled {
		t.Fatalf("expected pointer-path immediate subtract fast path to handle operands")
	}
	kind, raw, ok = bytecodeRawIntegerValueInfo(got)
	if !ok || kind != runtime.IntegerI32 || raw != 7 {
		t.Fatalf("unexpected pointer-path immediate subtract raw result: got=%#v", got)
	}

	if _, handled, err := bytecodeSubtractIntegerImmediateFast(leftVal, otherType); err != nil || handled {
		t.Fatalf("expected mismatched integer kinds to miss immediate subtract fast path, handled=%v err=%v", handled, err)
	}
}

func TestBytecodeVM_SelfCallSubtractIntegerImmediateI32Fast(t *testing.T) {
	leftVal := runtime.NewSmallInt(6, runtime.IntegerI32)
	leftPtr := runtime.NewSmallInt(9, runtime.IntegerI32)
	rightVal := runtime.NewSmallInt(2, runtime.IntegerI32)
	otherType := runtime.NewSmallInt(2, runtime.IntegerI64)

	got, handled, err := bytecodeSelfCallSubtractIntegerImmediateI32Fast(leftVal, rightVal)
	if err != nil {
		t.Fatalf("unexpected value-path error: %v", err)
	}
	if !handled {
		t.Fatalf("expected value-path self-call subtract fast path to handle operands")
	}
	kind, raw, ok := bytecodeRawIntegerValueInfo(got)
	if !ok || kind != runtime.IntegerI32 || raw != 4 {
		t.Fatalf("unexpected value-path self-call subtract raw result: got=%#v", got)
	}

	got, handled, err = bytecodeSelfCallSubtractIntegerImmediateI32Fast(&leftPtr, rightVal)
	if err != nil {
		t.Fatalf("unexpected pointer-path error: %v", err)
	}
	if !handled {
		t.Fatalf("expected pointer-path self-call subtract fast path to handle operands")
	}
	kind, raw, ok = bytecodeRawIntegerValueInfo(got)
	if !ok || kind != runtime.IntegerI32 || raw != 7 {
		t.Fatalf("unexpected pointer-path self-call subtract raw result: got=%#v", got)
	}

	if _, handled, err := bytecodeSelfCallSubtractIntegerImmediateI32Fast(leftVal, otherType); err != nil || handled {
		t.Fatalf("expected mismatched integer kinds to miss self-call subtract fast path, handled=%v err=%v", handled, err)
	}

	minI32 := runtime.NewSmallInt(math.MinInt32, runtime.IntegerI32)
	oneI32 := runtime.NewSmallInt(1, runtime.IntegerI32)
	if _, handled, err := bytecodeSelfCallSubtractIntegerImmediateI32Fast(minI32, oneI32); !handled || err == nil {
		t.Fatalf("expected i32 underflow to be handled with an error, handled=%v err=%v", handled, err)
	}
}

func TestBytecodeVM_SelfCallSubtractIntegerImmediateI32RawFast(t *testing.T) {
	leftVal := runtime.NewSmallInt(6, runtime.IntegerI32)
	got, handled, err := bytecodeSelfCallSubtractIntegerImmediateI32RawFast(leftVal, 2)
	if err != nil {
		t.Fatalf("unexpected raw immediate self-call subtract error: %v", err)
	}
	if !handled {
		t.Fatalf("expected raw immediate self-call subtract to handle operands")
	}
	kind, raw, ok := bytecodeRawIntegerValueInfo(got)
	if !ok || kind != runtime.IntegerI32 || raw != 4 {
		t.Fatalf("unexpected raw immediate self-call subtract raw result: got=%#v", got)
	}

	otherType := runtime.NewSmallInt(6, runtime.IntegerI64)
	if _, handled, err := bytecodeSelfCallSubtractIntegerImmediateI32RawFast(otherType, 2); err != nil || handled {
		t.Fatalf("expected mismatched raw immediate integer kind to miss, handled=%v err=%v", handled, err)
	}
}

func TestBytecodeVM_AddSmallI32PairFast(t *testing.T) {
	rightPtr := runtime.NewSmallInt(4, runtime.IntegerI32)
	cases := []struct {
		name  string
		left  runtime.Value
		right runtime.Value
		want  runtime.Value
	}{
		{
			name:  "value_pair",
			left:  runtime.NewSmallInt(6, runtime.IntegerI32),
			right: runtime.NewSmallInt(3, runtime.IntegerI32),
			want:  runtime.NewSmallInt(9, runtime.IntegerI32),
		},
		{
			name:  "mixed_pair",
			left:  runtime.NewSmallInt(5, runtime.IntegerI32),
			right: &rightPtr,
			want:  runtime.NewSmallInt(9, runtime.IntegerI32),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, handled, err := bytecodeAddSmallI32PairFast(tc.left, tc.right)
			if err != nil {
				t.Fatalf("unexpected add fast-path error: %v", err)
			}
			if !handled {
				t.Fatalf("expected i32 pair add fast path to handle operands")
			}
			kind, raw, ok := bytecodeRawIntegerValueInfo(got)
			if !ok || kind != runtime.IntegerI32 || !valuesEqual(bytecodeMaterializeRawValue(got), tc.want) {
				t.Fatalf("unexpected i32 pair add raw result: got=%#v kind=%v raw=%d ok=%v want=%#v", got, kind, raw, ok, tc.want)
			}
		})
	}
}

func TestBytecodeVM_ReturnAddSmallI32ValuePairFast(t *testing.T) {
	got, handled, err := bytecodeReturnAddSmallI32ValuePairFast(
		runtime.NewSmallInt(19, runtime.IntegerI32),
		runtime.NewSmallInt(23, runtime.IntegerI32),
	)
	if err != nil {
		t.Fatalf("unexpected return-add i32 fast-path error: %v", err)
	}
	if !handled {
		t.Fatalf("expected return-add i32 value-pair fast path to handle operands")
	}
	kind, raw, ok := bytecodeRawIntegerValueInfo(got)
	if !ok || kind != runtime.IntegerI32 || raw != 42 {
		t.Fatalf("unexpected return-add i32 raw result: got=%#v kind=%v raw=%d ok=%v", got, kind, raw, ok)
	}

	rightPtr := runtime.NewSmallInt(23, runtime.IntegerI32)
	if _, handled, err := bytecodeReturnAddSmallI32ValuePairFast(runtime.NewSmallInt(19, runtime.IntegerI32), &rightPtr); handled || err != nil {
		t.Fatalf("expected return-add value-pair fast path to miss pointer operand, handled=%v err=%v", handled, err)
	}

	_, handled, err = bytecodeReturnAddSmallI32ValuePairFast(
		runtime.NewSmallInt(math.MaxInt32, runtime.IntegerI32),
		runtime.NewSmallInt(1, runtime.IntegerI32),
	)
	if err == nil || !handled {
		t.Fatalf("expected return-add i32 overflow to be handled with error, handled=%v err=%v", handled, err)
	}
}

func TestBytecodeVM_SubtractSmallI32PairFast(t *testing.T) {
	left := runtime.NewSmallInt(9, runtime.IntegerI32)
	right := runtime.NewSmallInt(2, runtime.IntegerI32)

	got, handled, err := bytecodeSubtractSmallI32PairFast(left, right)
	if err != nil {
		t.Fatalf("unexpected subtract fast-path error: %v", err)
	}
	if !handled {
		t.Fatalf("expected i32 pair subtract fast path to handle operands")
	}
	kind, raw, ok := bytecodeRawIntegerValueInfo(got)
	if !ok || kind != runtime.IntegerI32 || raw != 7 {
		t.Fatalf("unexpected i32 pair subtract raw result: got=%#v", got)
	}
}

func TestBytecodeVM_BinaryFastPathGeneralIntegerComparisonParity(t *testing.T) {
	module := ast.Mod([]ast.Statement{
		ast.Bin("<", ast.Int(4), ast.Int(9)),
		ast.Bin(">=", ast.Int(9), ast.Int(4)),
		ast.Bin(">", ast.Int(9), ast.Int(4)),
	}, nil, nil)

	want := mustEvalModule(t, New(), module)
	got := runBytecodeModule(t, module)
	if !valuesEqual(got, want) {
		t.Fatalf("bytecode general integer comparison fast-path mismatch: got=%#v want=%#v", got, want)
	}
}

func TestApplyBinaryOperatorFast_StringComparison(t *testing.T) {
	got, handled, err := ApplyBinaryOperatorFast("<", runtime.StringValue{Val: "alpha"}, runtime.StringValue{Val: "beta"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !handled {
		t.Fatalf("expected string comparison fast path to handle operands")
	}
	boolVal, ok := got.(runtime.BoolValue)
	if !ok {
		t.Fatalf("expected bool result, got %#v", got)
	}
	if !boolVal.Val {
		t.Fatalf("expected alpha < beta to be true")
	}
}

func TestBytecodeVM_BinaryFastPathOverflowParity(t *testing.T) {
	i8 := ast.IntegerTypeI8
	module := ast.Mod([]ast.Statement{
		ast.Bin("+", ast.IntTyped(127, &i8), ast.IntTyped(1, &i8)),
	}, nil, nil)

	treeErr := evalModuleError(t, New(), module)
	if treeErr == nil || !strings.Contains(treeErr.Error(), "integer overflow") {
		t.Fatalf("expected tree overflow error, got: %v", treeErr)
	}
	byteErr := runBytecodeModuleError(t, NewBytecode(), module)
	if byteErr == nil || !strings.Contains(byteErr.Error(), "integer overflow") {
		t.Fatalf("expected bytecode overflow error, got: %v", byteErr)
	}
}

func TestBytecodeVM_BinaryFastPathTypeErrorParity(t *testing.T) {
	module := ast.Mod([]ast.Statement{
		ast.Bin("+", ast.Int(1), ast.Bool(true)),
	}, nil, nil)

	treeErr := evalModuleError(t, New(), module)
	if treeErr == nil || !strings.Contains(treeErr.Error(), "Arithmetic requires numeric operands") {
		t.Fatalf("expected tree arithmetic type error, got: %v", treeErr)
	}
	byteErr := runBytecodeModuleError(t, NewBytecode(), module)
	if byteErr == nil || !strings.Contains(byteErr.Error(), "Arithmetic requires numeric operands") {
		t.Fatalf("expected bytecode arithmetic type error, got: %v", byteErr)
	}
}

func TestBytecodeVM_BinaryFastPathFloatFallbackParity(t *testing.T) {
	module := ast.Mod([]ast.Statement{
		ast.Bin("<=", ast.Bin("-", ast.Flt(7.5), ast.Flt(2.0)), ast.Bin("+", ast.Flt(2.25), ast.Flt(3.25))),
	}, nil, nil)

	want := mustEvalModule(t, New(), module)
	got := runBytecodeModule(t, module)
	if !valuesEqual(got, want) {
		t.Fatalf("bytecode float fallback mismatch: got=%#v want=%#v", got, want)
	}
}

func TestBytecodeVM_BinaryIntDivCastFastPathParity(t *testing.T) {
	module := ast.Mod([]ast.Statement{
		ast.NewTypeCastExpression(ast.Bin("/", ast.Int(9), ast.Int(2)), ast.Ty("i32")),
		ast.NewTypeCastExpression(ast.Bin("/", ast.Int(-9), ast.Int(2)), ast.Ty("i32")),
	}, nil, nil)

	want := mustEvalModule(t, New(), module)
	got := runBytecodeModule(t, module)
	if !valuesEqual(got, want) {
		t.Fatalf("bytecode int-div-cast fast path mismatch: got=%#v want=%#v", got, want)
	}
}

func TestBytecodeVM_BinaryIntDivCastFloatFallbackParity(t *testing.T) {
	module := ast.Mod([]ast.Statement{
		ast.NewTypeCastExpression(ast.Bin("/", ast.Flt(9.0), ast.Flt(2.0)), ast.Ty("i32")),
	}, nil, nil)

	want := mustEvalModule(t, New(), module)
	got := runBytecodeModule(t, module)
	if !valuesEqual(got, want) {
		t.Fatalf("bytecode int-div-cast float fallback mismatch: got=%#v want=%#v", got, want)
	}
}

// 9 / 0 is inf (spec §6.3.2), so `(9 / 0) as i32` fails in the cast, the
// same way in both modes.
func TestBytecodeVM_BinaryIntDivCastDivisionByZeroParity(t *testing.T) {
	module := ast.Mod([]ast.Statement{
		ast.NewTypeCastExpression(ast.Bin("/", ast.Int(9), ast.Int(0)), ast.Ty("i32")),
	}, nil, nil)

	treeErr := evalModuleError(t, New(), module)
	if treeErr == nil || !strings.Contains(treeErr.Error(), "non-finite") {
		t.Fatalf("expected tree non-finite cast error, got: %v", treeErr)
	}
	byteErr := runBytecodeModuleError(t, NewBytecode(), module)
	if byteErr == nil || byteErr.Error() != treeErr.Error() {
		t.Fatalf("bytecode error %v, want %v", byteErr, treeErr)
	}
}

func TestBytecodeVM_LoweringEmitsIntegerBinaryHotOpcodes(t *testing.T) {
	module := ast.Mod([]ast.Statement{
		ast.Bin("+", ast.Int(1), ast.Int(2)),
		ast.Bin("-", ast.Int(4), ast.Int(3)),
		ast.Bin("<=", ast.Int(1), ast.Int(2)),
		ast.Nil(),
	}, nil, nil)

	interp := NewBytecode()
	program, err := interp.lowerModuleToBytecode(module)
	if err != nil {
		t.Fatalf("bytecode lowering failed: %v", err)
	}
	sawAdd := bytecodeProgramContainsOpcode(program, bytecodeOpBinaryIntAdd)
	sawSub := bytecodeProgramContainsOpcode(program, bytecodeOpBinaryIntSub)
	sawLE := bytecodeProgramContainsOpcode(program, bytecodeOpBinaryIntLessEqual)
	if !sawAdd || !sawSub || !sawLE {
		t.Fatalf("expected lowering to emit all specialized binary opcodes: add=%v sub=%v le=%v", sawAdd, sawSub, sawLE)
	}
}

func TestBytecodeVM_LoweringEmitsIntegerDivCastOpcode(t *testing.T) {
	module := ast.Mod([]ast.Statement{
		ast.NewTypeCastExpression(ast.Bin("/", ast.Int(9), ast.Int(2)), ast.Ty("i32")),
	}, nil, nil)

	interp := NewBytecode()
	program, err := interp.lowerModuleToBytecode(module)
	if err != nil {
		t.Fatalf("bytecode lowering failed: %v", err)
	}
	if !bytecodeProgramContainsOpcode(program, bytecodeOpBinaryIntDivCast) {
		t.Fatalf("expected lowering to emit integer div-cast opcode")
	}
}

func TestBytecodeVM_LoweringEmitsFusedSelfCallSlotConstOpcode(t *testing.T) {
	def := ast.Fn(
		"fib",
		[]*ast.FunctionParameter{ast.Param("n", ast.Ty("i32"))},
		[]ast.Statement{
			ast.IfExpr(
				ast.Bin("<=", ast.ID("n"), ast.Int(2)),
				ast.Block(ast.Ret(ast.Int(1))),
			),
			ast.Bin(
				"+",
				ast.Call("fib", ast.Bin("-", ast.ID("n"), ast.Int(1))),
				ast.Call("fib", ast.Bin("-", ast.ID("n"), ast.Int(2))),
			),
		},
		nil,
		nil,
		nil,
		false,
		false,
	)

	interp := NewBytecode()
	program, err := interp.lowerFunctionDefinitionBytecode(def)
	if err != nil {
		t.Fatalf("bytecode lowering failed: %v", err)
	}
	if !bytecodeProgramContainsOpcode(program, bytecodeOpCallSelfIntSubSlotConst) {
		t.Fatalf("expected lowering to emit fused self-call slot-const opcode")
	}
	for _, instr := range program.instructions {
		if instr.op == bytecodeOpCallSelfIntSubSlotConst {
			if !instr.hasIntImmediate {
				t.Fatalf("expected fused self-call slot-const opcode to carry typed integer-immediate metadata")
			}
			if !instr.hasIntRaw || instr.intImmediateRaw <= 0 {
				t.Fatalf("expected fused self-call slot-const opcode to carry raw integer-immediate metadata, got raw=%v value=%d", instr.hasIntRaw, instr.intImmediateRaw)
			}
			if got, ok := instr.intImmediate.ToInt64(); !ok || got <= 0 {
				t.Fatalf("expected fused self-call slot-const immediate, got=%v ok=%v", got, ok)
			}
		}
	}
}

func TestBytecodeVM_LoweringEmitsConditionalJumpForIntLessEqualSlotConstIf(t *testing.T) {
	def := ast.Fn(
		"fib",
		[]*ast.FunctionParameter{ast.Param("n", ast.Ty("i32"))},
		[]ast.Statement{
			ast.IfExpr(
				ast.Bin("<=", ast.ID("n"), ast.Int(2)),
				ast.Block(ast.Bin("-", ast.ID("n"), ast.Int(1))),
			),
			ast.Bin("-", ast.ID("n"), ast.Int(1)),
		},
		nil,
		nil,
		nil,
		false,
		false,
	)

	interp := NewBytecode()
	program, err := interp.lowerFunctionDefinitionBytecode(def)
	if err != nil {
		t.Fatalf("bytecode lowering failed: %v", err)
	}
	if !bytecodeProgramContainsOpcode(program, bytecodeOpJumpIfIntLessEqualSlotConstFalse) {
		t.Fatalf("expected lowering to emit conditional slot-const jump opcode")
	}
	if bytecodeProgramContainsOpcode(program, bytecodeOpBinaryIntLessEqualSlotConst) {
		t.Fatalf("expected conditional slot-const compare in if-position to skip standalone bool-producing opcode")
	}
}

func TestBytecodeVM_LoweringSkipsDeadNilForStatementIfWithoutElse(t *testing.T) {
	def := ast.Fn(
		"fib",
		[]*ast.FunctionParameter{ast.Param("n", ast.Ty("Int"))},
		[]ast.Statement{
			ast.IfExpr(
				ast.Bin("<=", ast.ID("n"), ast.Int(1)),
				ast.Block(ast.Ret(ast.ID("n"))),
			),
			ast.Bin(
				"+",
				ast.Call("fib", ast.Bin("-", ast.ID("n"), ast.Int(1))),
				ast.Call("fib", ast.Bin("-", ast.ID("n"), ast.Int(2))),
			),
		},
		ast.Ty("Int"),
		nil,
		nil,
		false,
		false,
	)

	interp := NewBytecode()
	program, err := interp.lowerFunctionDefinitionBytecode(def)
	if err != nil {
		t.Fatalf("bytecode lowering failed: %v", err)
	}
	for _, instr := range program.instructions {
		if instr.op != bytecodeOpConst {
			continue
		}
		if _, ok := instr.value.(runtime.NilValue); ok {
			t.Fatalf("expected statement-position if without else to skip dead nil const lowering")
		}
	}
}

func TestBytecodeVM_LoweringEmitsReturnIfForIntLessEqualSlotConstStatement(t *testing.T) {
	def := ast.Fn(
		"fib",
		[]*ast.FunctionParameter{ast.Param("n", ast.Ty("Int"))},
		[]ast.Statement{
			ast.IfExpr(
				ast.Bin("<=", ast.ID("n"), ast.Int(1)),
				ast.Block(ast.Ret(ast.ID("n"))),
			),
			ast.Bin(
				"+",
				ast.Call("fib", ast.Bin("-", ast.ID("n"), ast.Int(1))),
				ast.Call("fib", ast.Bin("-", ast.ID("n"), ast.Int(2))),
			),
		},
		ast.Ty("Int"),
		nil,
		nil,
		false,
		false,
	)

	interp := NewBytecode()
	program, err := interp.lowerFunctionDefinitionBytecode(def)
	if err != nil {
		t.Fatalf("bytecode lowering failed: %v", err)
	}
	if !bytecodeProgramContainsOpcode(program, bytecodeOpReturnIfIntLessEqualSlotConst) {
		t.Fatalf("expected lowering to emit fused slot-const return-if opcode")
	}
	if bytecodeProgramContainsOpcode(program, bytecodeOpJumpIfIntLessEqualSlotConstFalse) {
		t.Fatalf("expected fused return-if shape to skip standalone conditional jump opcode")
	}
}

func TestBytecodeVM_LoweringEmitsReturnConstIfForIntLessEqualSlotConstStatement(t *testing.T) {
	def := ast.Fn(
		"fib",
		[]*ast.FunctionParameter{ast.Param("n", ast.Ty("i32"))},
		[]ast.Statement{
			ast.IfExpr(
				ast.Bin("<=", ast.ID("n"), ast.Int(2)),
				ast.Block(ast.Ret(ast.Int(1))),
			),
			ast.Bin(
				"+",
				ast.Call("fib", ast.Bin("-", ast.ID("n"), ast.Int(1))),
				ast.Call("fib", ast.Bin("-", ast.ID("n"), ast.Int(2))),
			),
		},
		ast.Ty("i32"),
		nil,
		nil,
		false,
		false,
	)

	interp := NewBytecode()
	program, err := interp.lowerFunctionDefinitionBytecode(def)
	if err != nil {
		t.Fatalf("bytecode lowering failed: %v", err)
	}
	if !bytecodeProgramContainsOpcode(program, bytecodeOpReturnConstIfIntLessEqualSlotConst) {
		t.Fatalf("expected lowering to emit fused slot-const return-const-if opcode")
	}
	foundRaw := false
	for _, instr := range program.instructions {
		if instr.op == bytecodeOpReturnConstIfIntLessEqualSlotConst && instr.hasIntRaw && instr.intImmediateRaw == 2 {
			if got, ok := instr.value.(runtime.IntegerValue); !ok || got.TypeSuffix != runtime.IntegerI32 {
				t.Fatalf("expected fused return-const-if value to be i32, got %#v", instr.value)
			}
			foundRaw = true
			break
		}
	}
	if !foundRaw {
		t.Fatalf("expected fused return-const-if opcode to cache raw condition immediate 2")
	}
	if bytecodeProgramContainsOpcode(program, bytecodeOpJumpIfIntLessEqualSlotConstFalse) {
		t.Fatalf("expected fused return-const-if shape to skip standalone conditional jump opcode")
	}
}

func TestBytecodeVM_ReturnConstIfIntLessEqualSlotConstFastPath(t *testing.T) {
	interp := NewBytecode()
	vm := newBytecodeVM(interp, interp.GlobalEnvironment())
	returnVal := runtime.NewSmallInt(1, runtime.IntegerI32)
	vm.slots = []runtime.Value{runtime.NewSmallInt(2, runtime.IntegerI32)}
	instr := &bytecodeInstruction{
		op:              bytecodeOpReturnConstIfIntLessEqualSlotConst,
		argCount:        0,
		value:           returnVal,
		intImmediate:    runtime.NewSmallInt(2, runtime.IntegerI32),
		hasIntImmediate: true,
	}

	got, returned, err := vm.execReturnConstIfIntLessEqualSlotConst(instr, nil)
	if err != nil {
		t.Fatalf("unexpected return-const-if error: %v", err)
	}
	if !returned {
		t.Fatalf("expected return-const-if fast path to return")
	}
	if !valuesEqual(got, returnVal) {
		t.Fatalf("unexpected return-const-if value: got=%#v want=%#v", got, returnVal)
	}

	vm.ip = 7
	vm.slots[0] = runtime.NewSmallInt(3, runtime.IntegerI32)
	got, returned, err = vm.execReturnConstIfIntLessEqualSlotConst(instr, nil)
	if err != nil {
		t.Fatalf("unexpected false return-const-if error: %v", err)
	}
	if returned || got != nil {
		t.Fatalf("expected false return-const-if fast path not to return, got=%#v returned=%v", got, returned)
	}
	if vm.ip != 8 {
		t.Fatalf("expected false return-const-if to advance ip, got %d", vm.ip)
	}
}

func TestBytecodeVM_ReturnIfIntLessEqualSlotConstSameSlotFastPath(t *testing.T) {
	interp := NewBytecode()
	vm := newBytecodeVM(interp, interp.GlobalEnvironment())
	trueVal := runtime.NewSmallInt(1, runtime.IntegerI32)
	vm.slots = []runtime.Value{trueVal}
	instr := &bytecodeInstruction{
		op:              bytecodeOpReturnIfIntLessEqualSlotConst,
		target:          0,
		argCount:        0,
		intImmediate:    runtime.NewSmallInt(1, runtime.IntegerI32),
		hasIntImmediate: true,
	}

	got, returned, err := vm.execReturnIfIntLessEqualSlotConst(instr, nil)
	if err != nil {
		t.Fatalf("unexpected return-if error: %v", err)
	}
	if !returned {
		t.Fatalf("expected return-if same-slot fast path to return")
	}
	if !valuesEqual(bytecodeMaterializeRawValue(got), trueVal) {
		t.Fatalf("unexpected return-if value: got=%#v want=%#v", got, trueVal)
	}

	vm.ip = 7
	vm.slots[0] = runtime.NewSmallInt(2, runtime.IntegerI32)
	got, returned, err = vm.execReturnIfIntLessEqualSlotConst(instr, nil)
	if err != nil {
		t.Fatalf("unexpected false return-if error: %v", err)
	}
	if returned || got != nil {
		t.Fatalf("expected false return-if same-slot fast path not to return, got=%#v returned=%v", got, returned)
	}
	if vm.ip != 8 {
		t.Fatalf("expected false return-if to advance ip, got %d", vm.ip)
	}
}

func TestBytecodeVM_ReturnIfIntLessEqualSlotConstSameSlotRegisterFastPathKeepsRawI32(t *testing.T) {
	interp := NewBytecode()
	vm := newBytecodeVM(interp, interp.GlobalEnvironment())
	program := &bytecodeProgram{
		frameLayout: &bytecodeFrameLayout{
			slotCount:        1,
			slotKinds:        []bytecodeCellKind{bytecodeCellKindI32},
			i32RegisterFrame: true,
		},
	}
	vm.currentProgram = program
	vm.slots = []runtime.Value{nil}
	vm.activateI32RegisterFrame(program)
	if !vm.setI32RegisterRaw(0, 1) {
		t.Fatalf("expected i32 register frame to accept slot 0")
	}
	instr := &bytecodeInstruction{
		op:              bytecodeOpReturnIfIntLessEqualSlotConst,
		target:          0,
		argCount:        0,
		intImmediate:    runtime.NewSmallInt(1, runtime.IntegerI32),
		hasIntImmediate: true,
	}

	got, returned, err := vm.execReturnIfIntLessEqualSlotConst(instr, nil)
	if err != nil {
		t.Fatalf("unexpected register-fast return-if error: %v", err)
	}
	if !returned {
		t.Fatalf("expected register-fast return-if to return")
	}
	kind, raw, ok := bytecodeRawIntegerValueInfo(got)
	if !ok || kind != runtime.IntegerI32 || raw != 1 {
		t.Fatalf("unexpected register-fast raw result: got=%#v kind=%v raw=%d ok=%v", got, kind, raw, ok)
	}
}

func TestBytecodeVM_StatementIfWithoutElseParity(t *testing.T) {
	module := ast.Mod([]ast.Statement{
		ast.Fn(
			"f",
			[]*ast.FunctionParameter{ast.Param("n", ast.Ty("Int"))},
			[]ast.Statement{
				ast.IfExpr(
					ast.Bin("<=", ast.ID("n"), ast.Int(1)),
					ast.Block(ast.Ret(ast.ID("n"))),
				),
				ast.Bin("-", ast.ID("n"), ast.Int(1)),
			},
			ast.Ty("Int"),
			nil,
			nil,
			false,
			false,
		),
		ast.Call("f", ast.Int(7)),
	}, nil, nil)

	want := mustEvalModule(t, New(), module)
	got := runBytecodeModule(t, module)
	if !valuesEqual(got, want) {
		t.Fatalf("statement-position if without else mismatch: got=%#v want=%#v", got, want)
	}
}

func TestBytecodeVM_BinarySlotConstTypeErrorParity(t *testing.T) {
	module := ast.Mod([]ast.Statement{
		ast.Fn(
			"f",
			[]*ast.FunctionParameter{ast.Param("x", nil)},
			[]ast.Statement{
				ast.Bin("-", ast.ID("x"), ast.Int(1)),
			},
			nil,
			nil,
			nil,
			false,
			false,
		),
		ast.Call("f", ast.Bool(true)),
	}, nil, nil)

	treeErr := evalModuleError(t, New(), module)
	if treeErr == nil || !strings.Contains(treeErr.Error(), "Arithmetic requires numeric operands") {
		t.Fatalf("expected tree arithmetic type error, got: %v", treeErr)
	}
	byteErr := runBytecodeModuleError(t, NewBytecode(), module)
	if byteErr == nil || !strings.Contains(byteErr.Error(), "Arithmetic requires numeric operands") {
		t.Fatalf("expected bytecode arithmetic type error, got: %v", byteErr)
	}
}

func TestBytecodeVM_BinaryAddSlotConstParity(t *testing.T) {
	module := ast.Mod([]ast.Statement{
		ast.Assign(ast.ID("x"), ast.Int(9)),
		ast.Bin("+", ast.ID("x"), ast.Int(1)),
	}, nil, nil)

	want := mustEvalModule(t, New(), module)
	got := runBytecodeModule(t, module)
	if !valuesEqual(got, want) {
		t.Fatalf("bytecode add slot-const mismatch: got=%#v want=%#v", got, want)
	}
}

func TestBytecodeVM_BinaryModSlotConstRawI32Parity(t *testing.T) {
	i32 := ast.IntegerTypeI32
	module := ast.Mod([]ast.Statement{
		ast.Fn(
			"even",
			[]*ast.FunctionParameter{ast.Param("x", ast.Ty("i32"))},
			[]ast.Statement{
				ast.Bin("==", ast.Bin("%", ast.ID("x"), ast.Int(2)), ast.Int(0)),
			},
			ast.Ty("bool"),
			nil,
			nil,
			false,
			false,
		),
		ast.Call("even", ast.IntTyped(4, &i32)),
	}, nil, nil)

	want := mustEvalModule(t, New(), module)
	got := runBytecodeModule(t, module)
	if !valuesEqual(got, want) {
		t.Fatalf("bytecode mod slot-const raw i32 mismatch: got=%#v want=%#v", got, want)
	}
}

func bytecodeProgramContainsOpcode(program *bytecodeProgram, target bytecodeOp) bool {
	if program == nil {
		return false
	}
	for _, instr := range program.instructions {
		if instr.op == target {
			return true
		}
		if instr.program != nil && bytecodeProgramContainsOpcode(instr.program, target) {
			return true
		}
	}
	return false
}
