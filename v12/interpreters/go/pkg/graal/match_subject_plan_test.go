package graal

import "testing"

func TestMatchPlansNestedSubjectConstructionOnce(t *testing.T) {
	source := `struct Box {value:i64}
calls:=0_i64
fn value()->i64 {calls=calls+1_i64;7_i64}
fn read(box:Box)->?i64 {box.value}
fn main() {
 read(Box {value:value()}) match {case n:i64=>print(n),case nil=>print("missing")}
 print(calls)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "match_subject_plan.able", source)); got != "7\n1\n" {
		t.Fatalf("match subject construction: %q", got)
	}
}
