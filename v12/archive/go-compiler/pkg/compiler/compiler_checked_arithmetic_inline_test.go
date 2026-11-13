package compiler

import (
	"strings"
	"testing"
)

func TestCompilerInlineCheckedSignedAddAndMultiplyShape(t *testing.T) {
	result := compileNoFallbackSource(t, strings.Join([]string{
		"package demo",
		"",
		"fn add_i64(left: i64, right: i64) -> i64 { left + right }",
		"fn multiply_i64(left: i64, right: i64) -> i64 { left * right }",
		"fn multiply_i32(left: i32, right: i32) -> i32 { left * right }",
		"",
	}, "\n"))

	addBody, ok := findCompiledFunction(result, "__able_compiled_fn_add_i64")
	if !ok {
		t.Fatal("could not find compiled add_i64 function")
	}
	for _, fragment := range []string{
		" := __able_tmp_0 + __able_tmp_1",
		"__able_tmp_1 > 0 && __able_tmp_2 < __able_tmp_0",
		"__able_raise_overflow(",
	} {
		if !strings.Contains(addBody, fragment) {
			t.Fatalf("expected inline checked i64 addition to contain %q:\n%s", fragment, addBody)
		}
	}
	if strings.Contains(addBody, "__able_checked_add_signed(") {
		t.Fatalf("expected inline checked i64 addition to avoid generic helper:\n%s", addBody)
	}

	multiplyI64Body, ok := findCompiledFunction(result, "__able_compiled_fn_multiply_i64")
	if !ok {
		t.Fatal("could not find compiled multiply_i64 function")
	}
	for _, fragment := range []string{
		" := __able_tmp_0 * __able_tmp_1",
		"__able_tmp_0 == -9223372036854775808 && __able_tmp_1 == -1",
		"__able_tmp_2/__able_tmp_1 != __able_tmp_0",
		"__able_raise_overflow(",
	} {
		if !strings.Contains(multiplyI64Body, fragment) {
			t.Fatalf("expected inline checked i64 multiplication to contain %q:\n%s", fragment, multiplyI64Body)
		}
	}
	if strings.Contains(multiplyI64Body, "__able_checked_mul_signed(") {
		t.Fatalf("expected inline checked i64 multiplication to avoid generic helper:\n%s", multiplyI64Body)
	}

	multiplyI32Body, ok := findCompiledFunction(result, "__able_compiled_fn_multiply_i32")
	if !ok {
		t.Fatal("could not find compiled multiply_i32 function")
	}
	for _, fragment := range []string{
		" := int64(__able_tmp_0) * int64(__able_tmp_1)",
		"< -2147483648 ||",
		"> 2147483647",
		"__able_raise_overflow(",
	} {
		if !strings.Contains(multiplyI32Body, fragment) {
			t.Fatalf("expected inline checked i32 multiplication to contain %q:\n%s", fragment, multiplyI32Body)
		}
	}
	if strings.Contains(multiplyI32Body, "__able_checked_mul_signed(") {
		t.Fatalf("expected inline checked i32 multiplication to avoid generic helper:\n%s", multiplyI32Body)
	}
}

func TestCompilerInlineCheckedI64ArithmeticExecutesAndRecovers(t *testing.T) {
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-inline-checked-i64-", strings.Join([]string{
		"package demo",
		"",
		"MAX_I64: i64 := 9_223_372_036_854_775_807_i64",
		"",
		"fn add(left: i64, right: i64) -> i64 { left + right }",
		"fn multiply(left: i64, right: i64) -> i64 { left * right }",
		"",
		"fn main() -> void {",
		"  min_i64 := -9_223_372_036_854_775_807_i64 - 1_i64",
		"  add_overflow := add(MAX_I64, 1_i64) rescue { case _ => 7_i64 }",
		"  multiply_overflow := multiply(MAX_I64, 2_i64) rescue { case _ => 11_i64 }",
		"  minimum_overflow := multiply(min_i64, -1_i64) rescue { case _ => 13_i64 }",
		"  print(`${add_overflow}:${multiply_overflow}:${minimum_overflow}:${add(MAX_I64, -1_i64)}:${multiply(min_i64, 1_i64)}:${multiply(-9_i64, -7_i64)}`)",
		"}",
		"",
	}, "\n"), Options{
		PackageName:        "main",
		EmitMain:           true,
		RequireNoFallbacks: true,
	})

	const expected = "7:11:13:9223372036854775806:-9223372036854775808:63\n"
	if stdout != expected {
		t.Fatalf("checked i64 arithmetic output = %q, want %q", stdout, expected)
	}
}
