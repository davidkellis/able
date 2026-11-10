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
	// Cases from "argument_widens_to_expected" on follow §7.1.4 "Widening to
	// the expected type".
	for _, tc := range []struct {
		name, body, want string
	}{
		{name: "nullable_receiver_type", body: `fn f(x: ?i32) -> void { expect(x).to(eq(5)) }`},
		{name: "literal_adopts_expected_width", body: `fn f(n: i64) -> void { expect(n).to(eq(5)) }`},
		{name: "return_position_interface", body: `fn f() -> Matcher i64 { eq(5) }`},
		{name: "explicit_type_argument", body: `fn f(x: ?i32, y: i32) -> void { expect(x).to(eq<?i32>(y)) }`},
		{name: "argument_widens_to_expected", body: `fn f(x: ?i32, y: i32) -> void { expect(x).to(eq(y)) }`},
		{name: "nil_widens_to_expected", body: `fn f(x: ?String) -> void { expect(x).to(eq(nil)) }`},
		{name: "string_widens_to_expected", body: `fn f(x: ?String) -> void { expect(x).to(eq("a")) }`},
		{name: "union_member_widens", body: `struct Less {}
struct More {}
union Order = Less | More
fn f(o: Order) -> void { expect(o).to(eq(Less {})) }`},
		{name: "container_result_widens", body: `fn wrap<T>(x: T) -> Array T { [x] }
fn f() -> Array ?String { wrap("a") }`},
		{name: "fitting_result_keeps_argument_binding", body: `fn identity<T>(x: T) -> T { x }
fn f() -> ?String { identity("a") }`},
		{name: "argument_that_does_not_fit_stays_an_error", body: `fn f(x: ?String) -> void { expect(x).to(eq(5_i32)) }`, want: "expected Matcher String?"},
		{name: "unannotated_binding_has_no_expected_type", body: `fn f(x: ?String) -> void {
  m := eq("a")
  expect(x).to(m)
}`, want: "expected Matcher String?"},
		{name: "explicit_type_argument_is_not_widened", body: `fn f(x: ?String) -> void { expect(x).to(eq<String>("a")) }`, want: "expected Matcher String?"},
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
