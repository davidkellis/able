package graal

import (
	"strings"
	"testing"
)

func TestUnionCompositionAndRecursiveGenericStructBoundary(t *testing.T) {
	source := `union Extended = Base | bool
union Base = String | i64
union Maybe T = nil | T
union Chain T = nil | Link T
struct Link T {value:T,next:Chain T}
fn describe(value:Extended)->String {
 value match {case text:String=>text,case n:i64=>"number",case flag:bool=>"flag"}
}
fn recursive(value:Chain i64)->i64 {
 value match {case nil=>0_i64,case Link {value,next}=>value+recursive(next)}
}
fn nested(value:Maybe Base)->String {
 value match {case nil=>"none",case text:String=>text,case _:i64=>"integer"}
}
fn main() {
 base:Base:=3_i64;print(describe(base));print(describe("hello"));print(describe(false))
 print(nested(base));print(nested(nil));print(nested("nested"))
 tail:Chain i64:=Link i64 {value:3_i64,next:nil}
 head:Chain i64:=Link i64 {value:2_i64,next:tail};print(recursive(head))
}`
	want := "number\nhello\nflag\ninteger\nnone\nnested\n5\n"
	if got := runJar(t, graalJava(t), compileJar(t, "union_composition.able", source)); got != want {
		t.Fatalf("union composition: %q, want %q", got, want)
	}
}

func TestTransparentUnionCyclesReportUnsupported(t *testing.T) {
	for _, source := range []string{
		`union A = B | i64;union B = A | String;fn main() {}`,
		`union Cycle T = T | Cycle T;fn main() {value:Cycle i64:=1_i64}`,
	} {
		if _, err := compileSource("union_cycle.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "needs a struct boundary") {
			t.Fatalf("transparent cycle: %v", err)
		}
	}
}
