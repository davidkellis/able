package typechecker

import "testing"

// Spec 5.2 (refutable positions), 8.1.1/8.2.1 (condition scoping), 8.1.2
// (exhaustive match).
func TestRefutablePatternsExhaustiveMatchAndConditionScope(t *testing.T) {
	prelude := "struct Red\nstruct Green\nunion Color = Red | Green\nstruct Point { x: i32, y: i32 }\n"
	for name, tc := range map[string]struct{ source, want string }{
		"typed_declaration":   {"fn f(v: i32 | String) -> i32 { s: String := v; 1 }", "does not match every value of type i32 | String"},
		"array_declaration":   {"fn f(xs: Array i32) -> i32 { [a, b] := xs; a }", "does not match every value of type Array i32"},
		"array_literal_count": {"fn f() -> i32 { [a, b] := [1, 2, 3]; a }", "does not match every value"},
		"struct_on_union":     {"union Thing = Point | Red\nfn f(t: Thing) -> i32 { Point { x, y } := t; x }", "does not match every value"},
		"for_pattern":         {"fn f(xs: Array (?i32)) -> void { for n: i32 in xs { print(n) } }", "for-loop pattern"},
		"missing_member":      {"fn f(c: Color) -> i32 { c match { case Red => 1 } }", "non-exhaustive match"},
		"missing_nil":         {"fn f(v: ?i32) -> i32 { v match { case n: i32 => n } }", "non-exhaustive match"},
		"guarded_only":        {"fn f(n: i32) -> i32 { n match { case x if x > 0 => 1 } }", "non-exhaustive match"},
		"interface_subject":   {"fn f(d: Display) -> i32 { d match { case p: Point => 1 } }", "non-exhaustive match"},
		"condition_scope":     {"fn f(v: i32 | String) -> String { if s: String := v { print(s) }; s }", "undefined identifier 's'"},
		"elsif_scope":         {"fn f(v: i32 | String) -> i32 { if s: String := v { 0 } elsif n: i32 := v { s; n } else { 2 } }", "undefined identifier 's'"},
		"while_scope":         {"fn f(xs: Array i32) -> i32 { while x := xs.pop() { print(x) }; x }", "undefined identifier 'x'"},
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+tc.source); !diagnosticsContain(diags, tc.want) {
				t.Fatalf("want %q, got %v", tc.want, diags)
			}
		})
	}
	for name, source := range map[string]string{
		"widening":           "fn f() -> ?i32 { n: ?i32 := 5; n }",
		"type_parameter":     "fn f<V>(v: V) -> ?V { m: ?V := v; m }",
		"struct_exact":       "fn f(p: Point) -> i32 { Point { x, y } := p; x + y }",
		"array_literal":      "fn f() -> i32 { [a, b] := [1, 2]; a + b }",
		"array_rest":         "fn f(xs: Array i32) -> i32 { [...rest] := xs; 0 }",
		"swap":               "fn f() -> i32 { a := 1; b := 2; [a, b] = [b, a]; a }",
		"condition":          "fn f(v: i32 | String) -> i32 { if s: String := v { 1 } else { 0 } }",
		"declaration_else":   "fn f(xs: Array i32) -> i32 { [a, b] := xs else { return 0 }; a + b }",
		"members_covered":    "fn f(c: Color) -> i32 { c match { case Red => 1, case Green => 2 } }",
		"nullable_covered":   "fn f(v: ?i32) -> i32 { v match { case nil => 0, case n: i32 => n } }",
		"catch_all":          "fn f(n: i32) -> i32 { n match { case 0 => 0, case _ => 1 } }",
		"optional_match":     "fn f(c: Color) -> ?i32 { c match? { case Red => 1 } }",
		"interface_covered":  "fn f(d: Display) -> i32 { d match { case p: Point => 1, case _: Display => 0 } }",
		"dynamic_subject":    "fn f() -> i32 { v := dyn.eval(\"1\"); v match { case n: i32 => n, case _ => 0 } }",
		"existing_name_cond": "fn f(v: ?i32) -> i32 { n := 0; if n: i32 = v { n } else { 0 } }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+source); len(diags) != 0 {
				t.Fatalf("unexpected: %v", diags)
			}
		})
	}
}

// Spec 5.2.8: a typed declaration no value of the static type can match.
func TestImpossibleTypedDeclarations(t *testing.T) {
	for name, tc := range map[string]struct{ source, want string }{
		"literal":      {`fn f() -> void { y: String := 4 }`, "can never have type String"},
		"variable":     {`fn f(n: i32) -> void { s: String := n }`, "can never have type String"},
		"void":         {`fn f() -> void { x: i32 := void }`, "can never have type i32"},
		"array":        {`fn f() -> void { xs: Array String := [1] }`, "can never have type Array String"},
		"void_binding": {`fn f() -> void { v := void; s: String := v }`, "can never have type String"},
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, tc.source); !diagnosticsContain(diags, tc.want) {
				t.Fatalf("want %q, got %v", tc.want, diags)
			}
		})
	}
	for name, source := range map[string]string{
		"interface":   "fn f() -> void { v: Display := 5 }",
		"adopted":     "fn f() -> void { xs: Array u8 := [1, 2] }",
		"widening":    "fn f(n: i32) -> void { m: ?i32 := n }",
		"empty_block": "fn f() -> void { u: void := void }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, source); len(diags) != 0 {
				t.Fatalf("unexpected: %v", diags)
			}
		})
	}
}
