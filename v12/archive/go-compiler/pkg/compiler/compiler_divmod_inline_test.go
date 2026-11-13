package compiler

import (
	"strings"
	"testing"
)

func TestCompilerInlineCheckedSignedDivModShape(t *testing.T) {
	result := compileNoFallbackExecSource(t, "ablec-inline-checked-divmod-shape", strings.Join([]string{
		"package demo",
		"",
		"fn quotient(left: i64, right: i64) -> i64 { left // right }",
		"fn remainder(left: i32, right: i32) -> i32 { left % right }",
		"fn pair(left: isize, right: isize) -> DivMod isize { left /% right }",
		"",
		"fn main() -> i64 { quotient(-7_i64, 3_i64) }",
		"",
	}, "\n"))

	for _, name := range []string{
		"__able_compiled_fn_quotient",
		"__able_compiled_fn_remainder",
		"__able_compiled_fn_pair",
	} {
		body, ok := findCompiledFunction(result, name)
		if !ok {
			t.Fatalf("could not find %s", name)
		}
		for _, fragment := range []string{
			"__able_raise_division_by_zero(",
			"__able_raise_overflow(",
			" == -1 && ",
			" != 0 && -",
			" / ",
			" % ",
			" < 0 {",
		} {
			if !strings.Contains(body, fragment) {
				t.Fatalf("expected inline signed divmod in %s to contain %q:\n%s", name, fragment, body)
			}
		}
		if strings.Contains(body, "__able_divmod_signed(") {
			t.Fatalf("expected %s to avoid generic signed divmod helper:\n%s", name, body)
		}
	}

	pairBody, ok := findCompiledFunction(result, "__able_compiled_fn_pair")
	if !ok {
		t.Fatal("could not find pair function")
	}
	if !strings.Contains(pairBody, "&DivMod_isize{Quotient:") {
		t.Fatalf("expected pair to retain native DivMod carrier:\n%s", pairBody)
	}
}

func TestCompilerInlineCheckedSignedDivModExecutesAndRecovers(t *testing.T) {
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-inline-checked-divmod-", strings.Join([]string{
		"package demo",
		"",
		"fn marked_left() -> i64 { print(\"left\"); -7_i64 }",
		"fn marked_right() -> i64 { print(\"right\"); -3_i64 }",
		"",
		"fn main() -> void {",
		"  first := -7_i8 /% 3_i8",
		"  second := 7_i16 /% -3_i16",
		"  third := -7_i32 /% -3_i32",
		"  fourth := 7_i64 /% 3_i64",
		"  once := marked_left() % marked_right()",
		"  zero := 7_i64 % 0_i64 rescue { case _ => 41_i64 }",
		"  min_i64 := -9_223_372_036_854_775_807_i64 - 1_i64",
		"  overflow := min_i64 // -1_i64 rescue { case _ => 43_i64 }",
		"  remainder_overflow := min_i64 % -1_i64 rescue { case _ => 47_i64 }",
		"  print(`${first.quotient}:${first.remainder}|${second.quotient}:${second.remainder}|${third.quotient}:${third.remainder}|${fourth.quotient}:${fourth.remainder}|${once}|${zero}:${overflow}:${remainder_overflow}`)",
		"}",
		"",
	}, "\n"), Options{
		PackageName:        "main",
		EmitMain:           true,
		RequireNoFallbacks: true,
	})

	const expected = "left\nright\n-3:2|-2:1|3:2|2:1|2|41:43:47\n"
	if stdout != expected {
		t.Fatalf("signed divmod output = %q, want %q", stdout, expected)
	}
}
