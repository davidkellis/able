package typechecker

import "testing"

// Spec 5.2.3, 5.2.4, 5.2.7 and 5.2.8: field annotations are typed patterns,
// and a pattern's fields must fit the struct.
func TestStructPatternFields(t *testing.T) {
	prelude := `struct Red
struct Blue
struct Pen { c: Red | Blue, n: i32 }
struct Pair { i32, i32 }
struct Node T { v: T, next: ?Node T }
`
	for name, source := range map[string]string{
		"narrow_in_match":   `fn f(p: Pen) -> bool { p match { case Pen { c: Red } => true, case _ => false } }`,
		"widen_declaration": "fn f(p: Pen) -> i64 { Pen { n: i64 } := p\n n }",
		"applied_subject":   `fn f(l: Node i32) -> i32 { l match { case Node { v } => v } }`,
		"applied_nullable":  `fn f<T>(l: ?Node T) -> i32 { l match { case nil => 0, case Node { next } => 1 + f(next) } }`,
		"applied_unnamed":   "fn f(l: Node String) -> String { { v } := l\n v }",
		"result_subject":    `fn f(r: !Node i32) -> i32 { r match { case Node { v } => v, case _: Error => 0 } }`,
		"positional_names":  "fn f(a: i32, b: i32) -> i32 { p := Pair { a, b }\n Pair { x: i64, y } := p\n y }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+source); len(diags) != 0 {
				t.Fatalf("unexpected: %v", diags)
			}
		})
	}
	for name, tc := range map[string]struct{ source, want string }{
		"narrow_declaration":    {"fn f(p: Pen) -> i32 { Pen { c: Red } := p\n 1 }", "does not match every value"},
		"impossible_match":      {`fn f(p: Pen) -> i32 { p match { case Pen { n: String } => 1, case _ => 2 } }`, "can never match"},
		"impossible_decl":       {"fn f(p: Pen) -> i32 { Pen { n: String } := p\n 1 }", "can never match"},
		"impossible_condition":  {"fn f(p: Pen) -> i32 { if (Pen { n: String } := p) { 1 } else { 2 } }", "can never match"},
		"too_few_positions":     {"fn f(p: Pair) -> i32 { Pair { a } := p\n a }", "field count mismatch"},
		"too_many_unnamed":      {"fn f(p: Pair) -> i32 { { a, b, c } := p\n a }", "field count mismatch"},
		"rename_a_position":     {"fn f(p: Pair) -> i32 { Pair { a::x, b } := p\n b }", "is not a field name"},
		"position_a_name":       {"fn f(p: Pen) -> i32 { Pen { _, n } := p\n n }", "has named fields"},
		"impossible_discard":    {"fn f() -> i32 { _: void := 1\n 1 }", "can never match"},
		"applied_field_type":    {"fn f(l: Node i32) -> String { l match { case Node { v } => v } }", "String"},
		"applied_unknown_field": {"fn f(l: Node i32) -> i32 { l match { case Node { w } => 1 } }", "not found"},
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+tc.source); !diagnosticsContain(diags, tc.want) {
				t.Fatalf("want %q, got %v", tc.want, diags)
			}
		})
	}
}
