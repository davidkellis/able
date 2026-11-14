package typechecker

import "testing"

// Spec 6.3.5 C1 rule 5: a cast narrows a union, nullable or interface source
// to a member; membership is exact, so a non-member numeric width is rejected.
func TestNarrowingCasts(t *testing.T) {
	prelude := "struct Point { x: i32 }\nimpl Display for Point { fn to_string(self: Self) -> String { \"p\" } }\n"
	for name, source := range map[string]string{
		"union_member":       "fn f(v: i32 | String) -> String { v as String }",
		"nullable_inner":     "fn f(v: ?i32) -> i32 { v as i32 }",
		"interface_downcast": "fn f(d: Display) -> Point { d as Point }",
		"union_subset":       "struct A\nstruct B\nstruct C\nfn f(v: A | B | C) -> A | B { v as A | B }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+source); len(diags) != 0 {
				t.Fatalf("unexpected: %v", diags)
			}
		})
	}
	for name, source := range map[string]string{
		"union_non_member_width": "fn f(v: i32 | String) -> i64 { v as i64 }",
		"union_unrelated":        "fn f(v: i32 | String) -> bool { v as bool }",
		"nullable_other_width":   "fn f(v: ?i32) -> i64 { v as i64 }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+source); !diagnosticsContain(diags, "cannot cast") {
				t.Fatalf("want a cast error, got %v", diags)
			}
		})
	}
}

// Spec 6.3.5.1: `as?` follows the rules of `as`, yields ?T, and its target
// may not contain nil.
func TestOptionalCasts(t *testing.T) {
	for name, source := range map[string]string{
		"union_member":  "fn f(v: i32 | String) -> ?String { v as? String }",
		"with_or":       `fn f(v: i32 | String) -> String { v as? String or { "" } }`,
		"numeric_width": "fn f(v: i32) -> ?i64 { v as? i64 }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, source); len(diags) != 0 {
				t.Fatalf("unexpected: %v", diags)
			}
		})
	}
	for name, tc := range map[string]struct{ source, want string }{
		"nullable_target": {"fn f(v: i32 | String) -> ?String { v as? ?String }", "cannot contain nil"},
		"non_member":      {"fn f(v: i32 | String) -> ?i64 { v as? i64 }", "cannot cast"},
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, tc.source); !diagnosticsContain(diags, tc.want) {
				t.Fatalf("want %q, got %v", tc.want, diags)
			}
		})
	}
}
