package graal

import "testing"

// Spec 8.1.1 item 7: without the checker, too, a condition that excludes nil
// gives a read of the variable its type without nil, and an assignment or a
// closure that assigns ends that.
func TestConditionsExcludeNil(t *testing.T) {
	source := `fn pick(a: i32) -> String { "inner" }
fn pick(a: ?i32) -> String { "nullable" }
fn chosen(x: ?i32) -> String { if x != nil { pick(x) } else { pick(x) } }
fn after_return(x: ?i32) -> String { if x == nil { return "none" }; pick(x) }
fn after_match(x: ?i32) -> String { x match { case nil => "none", case _ => pick(x) } }
fn assigned(x: ?i32) -> String { if x { x = nil; pick(x) } else { "none" } }
fn shared(x: ?i32) -> String { forget := fn() -> void { x = nil }; if x { forget(); pick(x) } else { "none" } }
fn looped(x: ?i32) -> String { if x { out := ""; for i in 0..1 { out = pick(x); x = nil }; out } else { "none" } }
fn own_condition(x: ?i32) -> String { out := ""; while x { out = pick(x); x = nil }; out }
fn main() -> void {
  print(chosen(5)); print(chosen(nil)); print(after_return(5)); print(after_match(5))
  print(assigned(5)); print(shared(5)); print(looped(5)); print(own_condition(5))
}`
	want := "inner\nnullable\ninner\nnullable\nnullable\nnullable\nnullable\ninner\n"
	if got := runJar(t, graalJava(t), compileJar(t, "nil_checks.able", source)); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// An operand that no condition checked, or whose check did not last, stays
// nullable for operators.
func TestUncheckedNullableOperandsAreRefused(t *testing.T) {
	for name, source := range map[string]string{
		"unchecked":  `fn invalid(value:?i32)->i32 {value+1}`,
		"wrong_side": `fn invalid(value:?i32)->i32 {if value {0} else {value+1}}`,
		"stays":      `fn invalid(value:?i32)->i32 {if value==nil {print("nil")};value+1}`,
		"loop_break": `fn invalid(value:?i32)->i32 {loop {if value==nil {break};break};value+1_i32}`,
		"assigned":   `fn invalid(value:?i32)->i32 {if value {value=nil;value+1} else {0}}`,
		"shared":     `fn invalid(value:?i32)->i32 {read:=fn()->void {value=nil};if value!=nil {read();value+1} else {0}}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := compileSource("nil_checks.able", []byte(source+"\nfn main() {}")); err == nil {
				t.Fatalf("nullable operand accepted: %s", source)
			}
		})
	}
}
