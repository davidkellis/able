package graal

import (
	"strings"
	"testing"
)

func TestImplicitMemberUsesFirstParameter(t *testing.T) {
	source := `struct Box {value:i32}
methods Box {fn #read()->i32 {#value};fn add(box:Self,n:i32)->i32 {#value+n}}
fn inspect(box:Box)->i32 {#value}
fn update(box:Box,n:i32)->i32 {#value=n;#value+=2;#read()}
fn choose(box:Box, self:Box)->i32 {#value}
fn bound(box:Box)->i32->i32 {#add}
fn main(){box:=Box {value:3};other:=Box {value:100}
 print(inspect(box));print(update(box,5));print(choose(box,other));print(bound(box)(4))
 read_value:=fn(item:Box)->i32 {#value};print(read_value(box))
 change:(Box,i32)->i32:={item,n=>#value+=n;#read()};print(change(box,3))
}`
	want := "3\n7\n7\n11\n7\n10\n"
	if got := runJar(t, graalJava(t), compileJar(t, "implicit_first.able", source)); got != want {
		t.Fatalf("implicit first parameter: %q, want %q", got, want)
	}
}

func TestImplicitMemberNestedCallableScope(t *testing.T) {
	source := `struct Box {value:i32}
fn nested(outer:Box)->i32 {other:=Box {value:20}
 callback:=fn(inner:Box)->i32 {#value+outer.value}
 print(callback(other));#value
}
fn main(){print(nested(Box {value:3}))}`
	if got := runJar(t, graalJava(t), compileJar(t, "implicit_nested.able", source)); got != "23\n3\n" {
		t.Fatalf("nested implicit receiver: %q", got)
	}
	for _, source := range []string{
		`fn main(){print(#value)}`,
		`struct Box {value:i32};fn read(self:Box)->i32 {f:=fn()->i32 {#value};f()};fn main(){}`,
	} {
		if _, err := compileSource("implicit_missing.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "requires a first parameter") {
			t.Fatalf("expected missing first parameter diagnostic, got %v", err)
		}
	}
}
