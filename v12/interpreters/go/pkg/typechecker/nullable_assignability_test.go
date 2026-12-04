package typechecker

import (
	"strings"
	"testing"
)

// Spec 4.6.2: `?T` is assignable only where both `nil` and `T` are, and an
// operator other than `==`/`!=` and the truthiness operators rejects it.
func TestNullableIsNotAssignableToItsInner(t *testing.T) {
	for name, tc := range map[string]struct{ source, want string }{
		"argument":      {"fn take(x: i32) -> i32 { x }\nfn f(x: ?i32) -> i32 { take(x) }", "argument 1 has type i32?, expected i32"},
		"return":        {"fn f(x: ?i32) -> i32 { x }", "body returns i32?, expected i32"},
		"binding":       {"fn f(x: ?i32) -> i32 { n := 0; n = x; n }", "cannot assign i32? to 'n' of type i32"},
		"condition":     {"fn f(v: ?i32) -> i32 { n := 0; if n = v { n } else { 0 } }", "cannot assign i32? to 'n' of type i32"},
		"union_missing": {"fn f(x: ?i64) -> i32 | i64 { x }", "body returns i64?"},
		"left_operand":  {"fn f(x: ?i32) -> i32 { x + 1 }", "'+' requires a non-nullable operand (got i32?)"},
		"right_operand": {"fn f(x: ?i32) -> i32 { 1 + x }", "'+' requires a non-nullable operand (got i32?)"},
		"comparison":    {"fn f(x: ?i32, y: i32) -> bool { x < y }", "'<' requires a non-nullable operand (got i32?)"},
		"compare_right": {"fn f(x: i32, y: ?i32) -> bool { x >= y }", "'>=' requires a non-nullable operand (got i32?)"},
		"union_operand": {"fn f(x: i32 | nil) -> i32 { x * 2 }", "'*' requires a non-nullable operand"},
		"negate":        {"fn f(x: ?i32) -> i32 { -x }", "'-' requires a non-nullable operand (got i32?)"},
		"bit_not":       {"fn f(x: ?i32) -> i32 { .~x }", "'.~' requires a non-nullable operand (got i32?)"},
		"compound":      {"fn f(x: ?i32) -> void { x += 1 }", "'+' requires a non-nullable operand (got i32?)"},
	} {
		t.Run(name, func(t *testing.T) {
			diags := checkLiteralSource(t, tc.source)
			for _, diag := range diags {
				if strings.Contains(diag.Message, tc.want) {
					return
				}
			}
			t.Fatalf("expected %q, got %v", tc.want, diags)
		})
	}
}

func TestNullableAssignabilityStillAcceptsMemberUses(t *testing.T) {
	for name, source := range map[string]string{
		"widen_into_union": "fn f(x: ?i64) -> i32 | i64 | nil { x }",
		"same_nullable":    "fn f(x: ?i32) -> ?i32 { x }",
		"inner_widening":   "fn f(x: i32) -> ?i32 { x }",
		"nil_into":         "fn f() -> ?i32 { nil }",
		"eq_nil":           "fn f(x: ?i32) -> bool { x == nil }",
		"ne_nil":           "fn f(x: ?i32) -> bool { nil != x }",
		"member_eq":        "fn f(x: ?i32) -> bool { x == 5 }",
		"truthiness":       "fn f(x: ?i32, y: ?i32) -> bool { !x && !(x || y) }",
		"propagate":        "fn f(x: ?i32) -> ?i32 { x! + 1 }",
		"or_default":       "fn f(x: ?i32) -> i32 { (x or { 0 }) + 1 }",
		"cast":             "fn f(x: ?i32) -> i32 { (x as i32) + 1 }",
		"condition":        "fn f(x: ?i32) -> i32 { if v: i32 = x { v + 1 } else { 0 } }",
		"match":            "fn f(x: ?i32) -> i32 { x match { case v: i32 => -v, case nil => 0 } }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, source); len(diags) != 0 {
				t.Fatalf("unexpected: %v", diags)
			}
		})
	}
}
