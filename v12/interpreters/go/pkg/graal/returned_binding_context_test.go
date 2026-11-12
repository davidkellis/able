package graal

import "testing"

func TestReturnedLocalsSupplyMissingGenericInitializerContext(t *testing.T) {
	source := `struct Parcel T {items:Array T}
fn empty<T>()->Parcel T {Parcel T {items:[]}}
fn array()->Array u8 {items:=Array.with_capacity(4);items.push(255_u8);items}
fn parcel()->Parcel u8 {value:=empty();alias:=value;return alias}
fn branch(flag:bool)->Array u8 {left:=Array.new();right:=Array.new();if flag {left} else {right}}
fn prefix(n:i64,value:Array u8)->i64 {n+value.len()}
fn main() {print(array()[0]);print(parcel().items.len());print(branch(true).len());print(branch(false).len());print(prefix(7_i64,Array.with_capacity(4)))}`
	if got := runJar(t, graalJava(t), compileJar(t, "returned_local_context.able", source)); got != "255\n0\n0\n0\n7\n" {
		t.Fatalf("returned local context: %q", got)
	}
}

func TestReturnedLocalContextPreservesResolvedTypesAndNestedScope(t *testing.T) {
	for _, source := range []string{
		`fn wrong()->u8 {value:=1_i64;value};fn main() {}`,
		`fn wrong()->u8 {value:=1;value};fn main() {}`,
		`fn empty<T>()->Array T {[]};fn wrong()->Array u8 {value:=empty<i64>();value};fn main() {}`,
		`fn empty<T>()->Array T {[]};fn wrong()->Array u8 {value:=empty();callback:=fn()->Array u8 {value};[]};fn main() {}`,
	} {
		if _, err := compileSource("invalid_returned_local_context.able", []byte(source)); err == nil {
			t.Fatalf("resolved local or nested return was retargeted: %s", source)
		}
	}
}
