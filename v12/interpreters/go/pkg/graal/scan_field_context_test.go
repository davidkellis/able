package graal

import "testing"

const fieldReassignmentContextSource = `struct Holder {items:Array u8,apply:i64->u8}
fn main() {
 value:=Holder {items:[1_u8],apply:fn(n:i64)->u8 {1_u8}}
 value.items=Array.new();value.items.push(255_u8)
 value.apply={n=>254};print(value.items[0]);print(value.apply(1_i64))
}`

func TestFieldReassignmentUsesDeclaredContext(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "field_reassignment.able", fieldReassignmentContextSource)); got != "255\n254\n" {
		t.Fatalf("field reassignment context: %q", got)
	}
}

func TestFieldContextDoesNotRetypeConcreteArrays(t *testing.T) {
	source := `struct Holder {items:Array u8};fn main() {value:=Holder {items:[]};value.items=[1_i64]}`
	if _, err := compileSource("field_concrete.able", []byte(source)); err == nil {
		t.Fatal("a concrete i64 array was narrowed by its field context")
	}
}
