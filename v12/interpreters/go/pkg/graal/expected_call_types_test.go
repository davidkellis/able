package graal

import "testing"

const expectedCallPrelude = `interface Matcher T for M {fn matches(self:Self,actual:T)->bool}
struct Expectation T {actual:T}
fn expect<T>(value:T)->Expectation T {Expectation T {actual:value}}
methods Expectation T {fn to(self:Self,matcher:Matcher T)->void {print(matcher.matches(self.actual))}}
struct EqMatcher T {expected:T}
fn eq<T>(expected:T)->EqMatcher T {EqMatcher T {expected}}
impl Matcher T for EqMatcher T {fn matches(self:Self,actual:T)->bool {actual==self.expected}}
fn identity<T>(x:T)->T {x}
fn wrap<T>(x:T)->Array T {[x]}
fn optional(m:Matcher ?i32)->void {print(m.matches(nil))}
`

// Expected types for generic calls (§7.1.4): method arguments receive their
// parameter type, expected interfaces are solved through the single
// implementation, and a result that does not fit is widened to the expected
// type when every argument converts.
func TestExpectedTypesReachGenericCalls(t *testing.T) {
	for name, tc := range map[string]struct{ body, want string }{
		"method_argument_literal":  {`x:?i32:=5;expect(x).to(eq(5))`, "true\n"},
		"method_argument_nil":      {`s:?String:=nil;expect(s).to(eq(nil))`, "true\n"},
		"method_argument_widened":  {`s:?String:="a";expect(s).to(eq("a"));expect(s).to(eq(nil))`, "true\nfalse\n"},
		"method_argument_variable": {`y:i32:=3;n:?i32:=3;expect(n).to(eq(y))`, "true\n"},
		"interface_literal":        {`optional(eq(5))`, "false\n"},
		"interface_nil":            {`optional(eq(nil))`, "true\n"},
		"assignment_interface":     {`m:Matcher ?String:=eq("a");print(m.matches("a"));print(m.matches(nil))`, "true\nfalse\n"},
		"container_widened":        {`xs:Array ?String:=wrap("a");xs.push(nil);print(xs.len())`, "2\n"},
		"fitting_result_unchanged": {`y:?String:=identity("a");print(y)`, "a\n"},
		"concrete_context":         {`xs:Array i32:=wrap(5);print(xs.len())`, "1\n"},
		"explicit_type_argument":   {`optional(eq<?i32>(5))`, "false\n"},
	} {
		t.Run(name, func(t *testing.T) {
			source := expectedCallPrelude + "fn main() -> void {" + tc.body + "}"
			if got := runJar(t, graalJava(t), compileJar(t, "expected_call_types.able", source)); got != tc.want {
				t.Fatalf("output %q, want %q", got, tc.want)
			}
		})
	}
}

func TestExpectedTypeWideningSharedFixture(t *testing.T) {
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	runImplementationEntry(t, "../../../../fixtures/exec/07_01_04_expected_type_widening/main.able", "true\nfalse\ntrue\nfalse\ntrue\ntrue\n2\nb\n")
}
