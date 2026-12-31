package typechecker

import (
	"strings"
	"testing"
)

const openValueDeclarations = `struct Box T { v: ?T }
fn none<T>() -> ?T { nil }
fn id<T>(x: T) -> T { x }
fn same<T>(a: T, b: T) -> bool { true }
fn held<T, E>(x: T) -> E where T: Holder E { x.held() }
interface Holder E for T { fn held(self: Self) -> E }
fn each<T, U>(x: T, f: T -> U) -> Array U { [f(x)] }
fn strings(xs: Array String) -> void {}
`

// Spec 4.1.6, 6.1.7-6.1.9: a value is reported where nothing says what its
// type arguments are, once and at the value.
func TestOpenValuesAreReported(t *testing.T) {
	for source, want := range map[string]string{
		"fn f() -> void { for x in [] { } }":                         "element type of []",
		"fn f() -> void { print(none()) }":                           "type argument T of this call to none",
		"fn f() -> void { print(Box { v: nil }) }":                   "type arguments of Box",
		"fn f() -> void { print(id(id([]))) }":                       "element type of []",
		"fn f() -> void { same([], []) }":                            "element type of []",
		"fn f(b: bool) -> void { print(if b { [[]] } else { [] }) }": "element type of []",
		"fn f() -> void { x := loop { break [] } }":                  "the type of x from its later uses",
		"fn f() { [] }":                     "element type of []",
		"fn f() -> void { g := { => [] } }": "the type of g from its later uses",
		"fn f() -> void { print(1 match { case 1 => [], case _ => [] }) }": "element type of []",
	} {
		diags := checkLiteralSource(t, openValueDeclarations+source)
		if len(diags) == 0 || !strings.Contains(diags[0].Message, "cannot infer "+want) && !strings.Contains(diags[0].Message, "cannot infer the "+want) {
			t.Errorf("%s: got %v, want a report about the %s", source, diags, want)
		}
	}
}

func TestDeterminedValuesAreNotReported(t *testing.T) {
	for _, source := range []string{
		"fn f() -> void { print(nil) }",
		"fn f() -> Array i32 { [] }",
		"fn f() -> ?(Array i32) { if true { return [] }\n nil }",
		"fn f() -> void { strings([])\n strings(id([])) }",
		"fn f() -> void { same([], [1])\n same([1], []) }",
		"fn f() -> void { x := [[]]\n y: Array (Array i32) := x }",
		"fn f() -> void { x := id([])\n strings(x) }",
		"fn f() -> void { b := Box { v: nil }\n c: Box String := b }",
		"fn f(b: bool) -> void { x := if b { [] } else { [1] } }",
		"fn f() -> void { x := loop { if true { break [] }\n break [1] } }",
		"fn f() -> void { g := { => [] }\n h: () -> Array i32 := g }",
		"fn f() -> void { each(1, { x => void }) }",
		"fn f<T>(x: T) -> i64 where T: Holder i64 { held(x) }",
		"fn f() -> void { x: Array String := loop { break [] } }",
	} {
		if diags := checkLiteralSource(t, openValueDeclarations+source); len(diags) != 0 {
			t.Errorf("%s: %v", source, diags)
		}
	}
}

// A value with errors of its own is not reported again for its open type.
func TestErroneousValueLeavesNoOpenDeclaration(t *testing.T) {
	diags := checkLiteralSource(t, openValueDeclarations+"fn f() -> void { b := Box { } }")
	if len(diags) != 1 || strings.Contains(diags[0].Message, "later uses") {
		t.Fatalf("got %v, want the missing field alone", diags)
	}
}
