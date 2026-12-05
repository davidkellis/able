package graal

import "testing"

// Spec 4.6.2: Able has no flow narrowing. A `?i32` binding keeps its declared
// type after `x != nil`, a `nil` match arm or an early return, so overloads,
// array element inference and copies see `?i32`.
func TestNilTestsDoNotNarrowStaticTypes(t *testing.T) {
	source := `fn pick(a: i32) -> String { "inner" }
fn pick(a: ?i32) -> String { "nullable" }
fn chosen(x: ?i32) -> String { if x != nil { pick(x) } else { "none" } }
fn after_return(x: ?i32) -> String {
  if x == nil { return "none" }
  pick(x)
}
fn after_match(x: ?i32) -> String { x match { case nil => "none", case _ => pick(x) } }
fn widened(x: ?i32) -> i64 {
  if x != nil { xs := [x]; xs.push(nil); xs.len() } else { 0 }
}
fn copied(x: ?i32) -> String {
  if x != nil { y := x; y = nil; if y == nil { "copy nil" } else { "copy set" } } else { "none" }
}
fn main() -> void {
  print(chosen(5)); print(after_return(5)); print(after_match(5)); print(widened(5)); print(copied(5))
}`
	want := "nullable\nnullable\nnullable\n2\ncopy nil\n"
	if got := runJar(t, graalJava(t), compileJar(t, "no_flow_narrowing.able", source)); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// Static code cannot apply an operator to a `?i32` operand after a nil test:
// the guard proves nothing about the binding's type.
func TestNilTestsDoNotEnableNullableOperators(t *testing.T) {
	for name, source := range map[string]string{
		"guard":         `fn invalid(value:?i32)->i32 {if value!=nil {value+1} else {0}}`,
		"reversed":      `fn invalid(value:?i32)->i32 {if nil==value {0} else {value+2}}`,
		"negated":       `fn invalid(value:?i32)->i32 {if !(value==nil) {value+4} else {0}}`,
		"elsif":         `fn invalid(value:?i32)->i32 {if value == nil {0} elsif value < 0 {-1} else {value+3}}`,
		"early_return":  `fn invalid(value:?i32)->i32 {if value==nil {return -1_i32};value+1_i32}`,
		"loop_break":    `fn invalid(value:?i32)->i32 {loop {if value==nil {break};break};value+1_i32}`,
		"residual":      `fn invalid(value:?i32)->i32 {value match {case nil=>-1,case _=>value+4}}`,
		"while_guard":   `fn invalid(value:?i32)->i32 {total:=0;while value!=nil {total=value+1;value=nil};total}`,
		"truthy":        `fn invalid(value:?i32)->i32 {if value {value+1} else {0}}`,
		"truthy_not":    `fn invalid(value:?i32)->i32 {if !value {0} else {value+2}}`,
		"truthy_false":  `fn invalid(value:?i32)->i32 {if value {0} else {value+1}}`,
		"stable_lambda": `fn invalid(value:?i32)->i32 {read:=fn()->?i32 {value};if value!=nil {print(read());value+1} else {0}}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := compileSource("no_flow_narrowing.able", []byte(source+"\nfn main() {}")); err == nil {
				t.Fatalf("nullable operand accepted after a nil test: %s", source)
			}
		})
	}
}
