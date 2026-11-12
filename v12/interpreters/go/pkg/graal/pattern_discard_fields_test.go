package graal

import (
	"strings"
	"testing"
)

func TestRepeatedStructFieldDiscardsDoNotBindNames(t *testing.T) {
	source := `struct Pair {left:i32,right:i32}
fn main() {
 value:=Pair {left:1,right:2}
 print(value match {case Pair {left::_,right::_}=>true,case _=>false})
 print(value match {case Pair {left::_:i32,right::_:i32}=>true,case _=>false})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "repeated_field_discards.able", source)); got != "true\ntrue\n" {
		t.Fatalf("field discards: %q", got)
	}
}

func TestRepeatedStructFieldBindingsRemainRejected(t *testing.T) {
	source := `struct Pair {left:i32,right:i32}
fn main(){value:=Pair {left:1,right:2};print(value match {case Pair {left::same,right::same}=>same})}`
	if _, err := compileSource("repeated_field_bindings.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "bound twice") {
		t.Fatalf("duplicate names accepted: %v", err)
	}
}
