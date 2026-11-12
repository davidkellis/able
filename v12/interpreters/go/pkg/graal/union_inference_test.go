package graal

import "testing"

func TestInferredUnionExcludesUnrelatedAlternatives(t *testing.T) {
	source := `
union Wider = i32 | String | bool
union Exact = i32 | String
fn pick(flag:bool) {if flag {7} else {"text"}}
fn main() {
  unused:Wider:=false
  value:Exact:=pick(true)
  selected:Exact:=if false {8} else {"selected"}
  print(value match {case n:i32=>n,case _:String=>0})
  print(selected match {case _:i32=>"wrong",case s:String=>s})
}`
	// Distinct compilations get distinct Go map iteration orders. Every one
	// must compile the exact branch domain even when larger unions are present.
	for attempt := 0; attempt < 20; attempt++ {
		if _, err := compileSource("union_domain.able", []byte(source)); err != nil {
			t.Fatalf("compilation %d: %v", attempt, err)
		}
	}
	if got := runJar(t, graalJava(t), compileJar(t, "union_domain.able", source)); got != "7\nselected\n" {
		t.Fatalf("inferred union domain: %q", got)
	}
}
