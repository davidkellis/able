package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

func checkLiteralSource(t *testing.T, source string) []Diagnostic {
	t.Helper()
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte(source + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	diags, err := New().CheckModule(module)
	if err != nil {
		t.Fatal(err)
	}
	return diags
}

// Spec 6.1.1 rule 3: unsuffixed literals adopt the type of the operand next
// to them, of a literal-only expression's context, and of typed siblings.
func TestUntypedLiteralsAdoptTheirContext(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"operand", `fn f(b: u8) -> u8 { b + 1 }`},
		{"float_operand", `fn f(g: f32) -> f32 { g * 0.5 }`},
		{"float_literal_next_to_integer", `fn f() -> f64 { x: i32 := 3; x * 0.5 }`},
		{"wide_operand", `fn f(n: i64) -> i64 { n + 5_000_000_000 }`},
		{"literal_only_operand", `fn f(n: u8) -> u8 { x := (1 + 2) + n; x }`},
		{"literal_only_expected", `fn f() -> i64 { x: i64 := 3_000_000_000 + 1; x }`},
		{"negative_minimum", `fn f() -> i8 { n: i8 := -128; n }`},
		{"compound", `fn f() -> u8 { b: u8 := 1; b += 1; b }`},
		{"compound_rebinds_inferred_local", `fn f() -> i64 { n := 0; n += 7_i64; n }`},
		{"array_siblings", `fn f(b: u8) -> Array u8 { xs := [b, 0, 255]; xs }`},
		{"if_siblings", `fn f(c: bool, b: u8) -> u8 { x := if c { b } else { 0 }; x }`},
		{"match_siblings", `fn f(b: u8) -> u8 { y := b match { case 7 => 1, case _ => b }; y }`},
		{"comparison", `fn f(b: u8) -> bool { b < 255 }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if diags := checkLiteralSource(t, tc.source); len(diags) != 0 {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
		})
	}
}

func TestUntypedLiteralMisfitsAreReported(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"operand", `fn f(b: u8) -> u8 { b + 300 }`, "literal 300 does not fit in u8"},
		{"comparison", `fn f(b: u8) -> bool { b == 300 }`, "literal 300 does not fit in u8"},
		{"negative", `fn f() -> i8 { n: i8 := -129; n }`, "literal -129 does not fit in i8"},
		{"unsigned_negation", `fn f(b: u8) -> u8 { -b }`, "unary '-' is not defined for unsigned u8"},
		{"compound_result", `fn f() -> void { b: u8 := 1; b += 1.5 }`, "cannot be assigned back to u8"},
		{"compound_misfit", `fn f() -> void { b: u8 := 1; b += 300 }`, "literal 300 does not fit in u8"},
		{"sibling_misfit", `fn f(b: u8) -> Array u8 { xs := [b, 300]; xs }`, "literal 300 does not fit in u8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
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

// Spec 6.3.3: operator implementations between primitive numbers belong to
// the kernel; ones involving another type are ordinary.
func TestPrimitiveOperatorImplementationsAreReserved(t *testing.T) {
	const iface = "interface Mul Rhs Output for T { fn mul(self: Self, rhs: Rhs) -> Output }\nstruct Vec2 { x: f64, y: f64 }\n"
	diags := checkLiteralSource(t, iface+`impl Mul i64 i64 for i32 { fn mul(self: Self, rhs: i64) -> i64 { rhs } }`)
	if len(diags) == 0 || !strings.Contains(diags[0].Message, "reserved for the kernel") {
		t.Fatalf("expected a reserved-implementation diagnostic, got %v", diags)
	}
	diags = checkLiteralSource(t, iface+`impl Mul Vec2 Vec2 for f64 { fn mul(self: Self, v: Vec2) -> Vec2 { v } }`)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
}

// Spec 6.1.1 rule 4: a literal next to a `T: Numeric` value adopts T; each
// instantiation must make it fit, checked at the call.
func TestGenericNumericLiteralsFitEachInstantiation(t *testing.T) {
	const prelude = "interface Add Rhs Output for T { fn add(self: Self, rhs: Rhs) -> Output }\n" +
		"interface Sub Rhs Output for T { fn sub(self: Self, rhs: Rhs) -> Output }\n" +
		"interface Mul Rhs Output for T { fn mul(self: Self, rhs: Rhs) -> Output }\n" +
		"interface Numeric for T : Add T T + Sub T T + Mul T T { fn zero() -> Self; fn one() -> Self }\n" +
		"fn bump<T>(x: T) -> T where T: Numeric { x + 1000 }\n" +
		"fn half<T>(x: T) -> T where T: Numeric { x * 0.5 }\n"
	for _, tc := range []struct{ name, call, want string }{
		{"fits", "fn f() -> void { bump(5_i64) }", ""},
		{"misfit", "fn f() -> void { bump(5_u8) }", "literal 1000 does not fit in u8 (T = u8 in bump)"},
		{"float_fits_float", "fn f() -> void { half(1.0) }", ""},
		{"float_misfit_integer", "fn f() -> void { half(4_i64) }", "literal 0.5 does not fit in i64 (T = i64 in half)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diags := checkLiteralSource(t, prelude+tc.call)
			if tc.want == "" {
				for _, diag := range diags {
					if strings.Contains(diag.Message, "does not fit") {
						t.Fatalf("unexpected misfit: %v", diags)
					}
				}
				return
			}
			for _, diag := range diags {
				if strings.Contains(diag.Message, tc.want) {
					return
				}
			}
			t.Fatalf("expected %q, got %v", tc.want, diags)
		})
	}
}
