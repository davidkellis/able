package typechecker

import (
	"strings"
	"testing"
)

// Spec 6.1.1: a suffixed literal must fit its suffix type.
func TestSuffixedLiteralsMustFit(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"i8_over", `fn f() -> i8 { 129_i8 }`, "literal 129 does not fit in i8"},
		{"i8_under", `fn f() -> i8 { -129_i8 }`, "literal -129 does not fit in i8"},
		{"u8_over", `fn f() -> u8 { 256_u8 }`, "literal 256 does not fit in u8"},
		{"u128_over", `fn f() -> u128 { 340282366920938463463374607431768211456_u128 }`, "literal 340282366920938463463374607431768211456 does not fit in u128"},
		{"i8_positive_min", `fn f() -> i8 { 128_i8 }`, "literal 128 does not fit in i8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diags := checkLiteralSource(t, tc.source)
			if len(diags) != 1 || !strings.Contains(diags[0].Message, tc.want) {
				t.Fatalf("expected one %q diagnostic, got %v", tc.want, diags)
			}
		})
	}
	for _, tc := range []struct{ name, source string }{
		{"i8_min", `fn f() -> i8 { -128_i8 }`},
		{"i8_max", `fn f() -> i8 { 127_i8 }`},
		{"u8_max", `fn f() -> u8 { 255_u8 }`},
		{"u128_max", `fn f() -> u128 { 340282366920938463463374607431768211455_u128 }`},
		{"i64_min", `fn f() -> i64 { -9223372036854775808_i64 }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if diags := checkLiteralSource(t, tc.source); len(diags) != 0 {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
		})
	}
}

// Spec 9.3: the first parameter's type, not its name, makes a method.
func TestMethodReceiverIsChosenByType(t *testing.T) {
	const decls = `
struct Options { name: String }
struct Box T { value: T }
type Opts = Options
methods Options {
  fn a(self: Self) -> String { self.name }
  fn b(opts: Options) -> String { opts.name }
  fn c(o: Opts) -> String { o.name }
  fn #d() -> String { #name }
  fn tag(self: String) -> String { self }
}
methods Box T {
  fn get(b: Box T) -> T { b.value }
  fn wrap(b: Box i32) -> i32 { b.value }
}
`
	ok := decls + `
fn f(o: Options, bx: Box String) -> String {
  o.a() + o.b() + o.c() + o.d() + Options.tag("x") + Options.b(o) + bx.get()
}
Named := Options
fn g() -> String { Named.tag("y") }
`
	if diags := checkLiteralSource(t, ok); len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	for _, tc := range []struct{ name, body, want string }{
		{"literal_receiver", `fn f() -> String { Options { name: "a" }.tag() }`, "tag is a type-qualified function; call Options.tag(...)"},
		{"parameter_receiver", `fn f(o: Options) -> String { o.tag() }`, "tag is a type-qualified function; call Options.tag(...)"},
		{"local_receiver", `fn f() -> void { o := Options { name: "a" }; x := o.tag() }`, "tag is a type-qualified function; call Options.tag(...)"},
		{"alias_receiver", `fn f(o: Opts) -> String { o.tag() }`, "tag is a type-qualified function; call Options.tag(...)"},
		{"capitalized_value", `fn f() -> String { Big := Options { name: "a" }; Big.tag() }`, "tag is a type-qualified function; call Options.tag(...)"},
		{"value_shadows_type", `fn f() -> String { Options := Options { name: "a" }; Options.tag() }`, "tag is a type-qualified function; call Options.tag(...)"},
		{"other_type_arguments", `fn f(bx: Box String) -> i32 { bx.wrap() }`, "wrap"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diags := checkLiteralSource(t, decls+tc.body)
			if len(diags) == 0 || !strings.Contains(diags[0].Message, tc.want) {
				t.Fatalf("expected a %q diagnostic, got %v", tc.want, diags)
			}
		})
	}
}
