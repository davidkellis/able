package graal

import "testing"

func TestUnitLiteralValueBoundaries(t *testing.T) {
	source := `struct Holder {value:void}
fn unit()->void {void}
fn pass(value:void)->void {value}
fn choose(flag:bool)->i32|void {if flag {7} else {void}}
fn main(){print(void);print(unit());print(pass(void));print(void==void);print(void==nil)
 print(void match {case void=>"unit",case _=>"wrong"})
 print(nil match {case void=>"wrong",case nil=>"nil",case _=>"wrong"})
 print(choose(true));print(choose(false))
 print(Holder {value:void}.value)
 values:Array void:=[void,void];values.push(void);print(values[1]);print(values.len())
 iter:=Iterator void {gen=>gen.yield(void)};print(iter.next());print(iter.next())
}`
	want := "void\nvoid\nvoid\ntrue\nfalse\nunit\nnil\n7\nvoid\nvoid\nvoid\n3\nvoid\n[iterator_end]\n"
	if got := runJar(t, graalJava(t), compileJar(t, "unit_literal_values.able", source)); got != want {
		t.Fatalf("unit literal values: %q, want %q", got, want)
	}
}
