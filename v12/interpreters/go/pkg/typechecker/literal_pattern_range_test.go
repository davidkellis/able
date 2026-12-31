package typechecker

import "testing"

// Spec 5.2.8: a literal is impossible when no member of the subject's type can
// hold it.
func TestLiteralPatternRange(t *testing.T) {
	for _, tc := range []struct {
		subject, literal string
		possible         bool
	}{
		{"u8", "255", true}, {"u8", "256", false}, {"u8", "-1", false}, {"u8", "1.0", false}, {"u8", "300_i32", false}, {"u8", "5_i32", true},
		{"i8", "-128", true}, {"i8", "-129", false}, {"i8", "128", false},
		{"u64", "18446744073709551615", true}, {"i64", "9223372036854775808", false}, {"u128", "-1", false},
		{"f64", "300", true}, {"f32", "-1", true}, {"f32", "1e39", false}, {"f64", "1e39", true},
		{"?u8", "300", false}, {"?u8", "3", true}, {"u8 | i64", "300", true}, {"u8 | i8", "256", false}, {"u8 | f64", "1.5", true},
		{"T", "300", true}, {"Display", "300", true},
	} {
		source := "fn f<T>(x: " + tc.subject + ", y: T) -> i32 { x match { case " + tc.literal + " => 1, case _ => 0 } }"
		diags := checkLiteralSource(t, source)
		if tc.possible && len(diags) != 0 || !tc.possible && !diagnosticsContain(diags, "can never match a value of type") {
			t.Errorf("%s against %s: %v", tc.literal, tc.subject, diags)
		}
	}
}
