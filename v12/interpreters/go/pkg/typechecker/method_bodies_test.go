package typechecker

import (
	"strings"
	"testing"
)

// Method-set and implementation bodies are checked like function bodies,
// with Self bound to the target type.
func TestMethodAndImplementationBodiesAreChecked(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"struct P { n: i32 }\nimpl Display for P { fn to_string(self: Self) -> String { 3 } }", "body returns i32, expected String"},
		{"struct P { n: i32 }\nmethods P { fn h(self: Self) -> void { nope_undefined() } }", "undefined identifier 'nope_undefined'"},
		{"struct P { n: i32 }\nmethods P { fn h(self: Self) -> i32 { self.missing } }", "has no member 'missing'"},
		{"struct Box T { item: ?T }\nmethods Box T { fn first(self: Self) -> void { x := self.item! } }", "must accept propagated nil"},
	} {
		diags := checkLiteralSource(t, tc.source)
		found := false
		for _, d := range diags {
			found = found || strings.Contains(d.Message, tc.want)
		}
		if !found {
			t.Fatalf("%s: want %q, got %v", tc.source, tc.want, diags)
		}
	}
	for _, source := range []string{
		"struct P { n: i32 }\nmethods P {\n  fn h(self: Self) -> i32 { self.n + 1 }\n  fn make() -> Self { P { n: 0 } }\n}",
		"struct Box T { item: T, n: i32 }\nmethods Box T { fn size(self: Self) -> i32 { self.n } }",
		"struct P { n: i32 }\nimpl Display for P { fn to_string(self: Self) -> String { `${self.n}` } }",
		"struct P { n: i32 }\nmethods P { fn #apply(f: i32 -> i32) -> i32 { f(#n) } }",
	} {
		if diags := checkLiteralSource(t, source); len(diags) != 0 {
			t.Fatalf("%s: unexpected %v", source, diags)
		}
	}
}

// An impl of a derived interface implements its bases (the stdlib's
// `impl SizedIterator u8 for R` with no separate `impl Iterator u8`).
func TestDerivedInterfaceImplementationSatisfiesBases(t *testing.T) {
	base := "interface It T for Self { fn next(self: Self) -> ?T }\ninterface Sized T for Self : It T { fn size(self: Self) -> i32 }\nstruct C { n: i32 }\nimpl Sized i32 for C { fn next(self: Self) -> ?i32 { nil }\n fn size(self: Self) -> i32 { 0 } }\n"
	for _, source := range []string{
		base + "fn f() -> It i32 { C { n: 1 } }",
		base + "fn use<T: It i32>(x: T) -> void {}\nfn g() -> void { use(C { n: 1 }) }",
		base + "struct S {}\nmethods S { fn it(self: Self) -> It i32 { C { n: 1 } } }",
	} {
		if diags := checkLiteralSource(t, source); len(diags) != 0 {
			t.Fatalf("%s: unexpected %v", source, diags)
		}
	}
	if diags := checkLiteralSource(t, base+"fn f() -> It String { C { n: 1 } }"); len(diags) == 0 {
		t.Fatalf("a base with other arguments must not be satisfied")
	}
}

// `!T` is `Error | T`: members are reached after handling the error.
func TestMemberAccessOnResultNeedsHandling(t *testing.T) {
	base := "struct P { n: i32 }\nmethods P { fn get(self: Self) -> i32 { self.n } }\nfn make() -> !P { P { n: 1 } }\n"
	for _, source := range []string{
		base + "fn f() -> i32 { make().get() }",
		base + "fn f() -> i32 { make().n }",
	} {
		diags := checkLiteralSource(t, source)
		if len(diags) == 0 || !strings.Contains(diags[0].Message, "handle the error first") {
			t.Fatalf("%s: want an unhandled-error diagnostic, got %v", source, diags)
		}
	}
	for _, source := range []string{
		base + "fn f() -> i32 { make()!!.get() }",
		base + "fn f() -> !i32 { make()!.n }",
	} {
		if diags := checkLiteralSource(t, source); len(diags) != 0 {
			t.Fatalf("%s: unexpected %v", source, diags)
		}
	}
}
