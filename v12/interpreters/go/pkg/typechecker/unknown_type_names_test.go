package typechecker

import "testing"

// A name in a body annotation must name a type; a free name in a signature is
// an inferred type parameter (spec 7.1.5).
func TestUnknownTypeNamesInBodies(t *testing.T) {
	prelude := "struct P { x: i32 }\n"
	for name, source := range map[string]string{
		"binding":          "fn f() -> void { y: Nosuch := 1 }",
		"struct_field":     "fn f(v: P) -> i32 { v match { case P { x: Nosuch } => 1, case _ => 2 } }",
		"cast":             "fn f(v: i32) -> i32 { v as Nosuch\n 0 }",
		"generic_argument": "fn f() -> void { xs: Array Nosuch := [] }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+source); !diagnosticsContain(diags, "unknown type 'Nosuch'") {
				t.Fatalf("want an unknown type, got %v", diags)
			}
		})
	}
	for name, source := range map[string]string{
		"inferred_parameter": "fn f(a: T) -> T { b: T := a\n b }",
		"declared_struct":    "fn f() -> i32 { p: P := P { x: 1 }\n p.x }",
		"builtin_generic":    "fn f() -> i32 { xs: Array i32 := [1]\n xs.len() }",
		"nullable_builtin":   "fn f() -> void { s: ?String := nil }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+source); diagnosticsContain(diags, "unknown type") {
				t.Fatalf("unexpected: %v", diags)
			}
		})
	}
}
