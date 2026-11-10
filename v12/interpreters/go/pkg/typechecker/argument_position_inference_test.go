package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

// Argument-position and interface-expected generic inference (§7.1.4).
const argumentInferencePrelude = `
interface Matcher T for M {
  fn matches(self: Self, actual: T) -> bool
}
struct Expectation T { actual: T }
fn expect<T>(value: T) -> Expectation T { Expectation T { actual: value } }
methods Expectation T {
  fn to(self: Self, matcher: Matcher T) -> void {}
}
struct EqMatcher T { expected: T }
fn eq<T>(expected: T) -> EqMatcher T { EqMatcher T { expected } }
impl Matcher T for EqMatcher T {
  fn matches(self: Self, actual: T) -> bool { true }
}
struct Box T { value: T }
fn boxed<T>(value: T) -> Box T { Box T { value } }
fn take_box(b: Box i64) -> void {}
fn take_pair<T>(a: T, b: Box T) -> void {}
fn over(x: Box i64) -> void {}
fn over(x: Box String) -> void {}
`

func TestArgumentPositionInference(t *testing.T) {
	for _, tc := range []struct {
		name, body, want string
	}{
		{name: "nullable_receiver_type", body: `fn f(x: ?i32) -> void { expect(x).to(eq(5)) }`},
		{name: "literal_adopts_expected_width", body: `fn f(n: i64) -> void { expect(n).to(eq(5)) }`},
		{name: "return_position_interface", body: `fn f() -> Matcher i64 { eq(5) }`},
		{name: "explicit_type_argument", body: `fn f(x: ?i32, y: i32) -> void { expect(x).to(eq<?i32>(y)) }`},
		{name: "argument_binds_first", body: `fn f(x: ?i32, y: i32) -> void { expect(x).to(eq(y)) }`, want: "EqMatcher i32"},
		{name: "plain_parameter", body: `fn f() -> void { take_box(boxed(5)) }`},
		{name: "earlier_argument_binds", body: `fn f(n: i64) -> void { take_pair(n, boxed(5)) }`},
		{name: "overloads_disagree", body: `fn f() -> void { over(boxed(5)) }`, want: "no overloads of over match"},
		{name: "return_position_nullable_interface", body: `fn f() -> Matcher ?i32 { eq(5) }`},
		{name: "ambiguous_implementations_bind_nothing", body: `struct Pair A B { a: A, b: B }
fn pair<A, B>(a: A, b: B) -> Pair A B { Pair A B { a, b } }
impl Matcher A for Pair A B { fn matches(self: Self, actual: A) -> bool { true } }
impl Matcher B for Pair A B { fn matches(self: Self, actual: B) -> bool { true } }
fn f(x: ?i32) -> void { expect(x).to(pair(5, 6)) }`, want: "argument 1 has type Pair i32 i32, expected Matcher i32?"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte(argumentInferencePrelude + tc.body + "\n"))
			if err != nil {
				t.Fatal(err)
			}
			diags, err := New().CheckModule(module)
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" {
				if len(diags) != 0 {
					t.Fatalf("unexpected diagnostics: %v", diags)
				}
				return
			}
			for _, diag := range diags {
				if strings.Contains(diag.Message, tc.want) {
					return
				}
			}
			t.Fatalf("expected diagnostic containing %q, got %v", tc.want, diags)
		})
	}
}
