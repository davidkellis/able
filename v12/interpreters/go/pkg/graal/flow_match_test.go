package graal

import "testing"

const residualMatchFlowSource = `
fn residual(value:?i32)->i32 {
 value match {case nil=>-1,case _=>value+4}
}
fn statement_match(value:?i32)->i32 {
 result:=0
 value match {case nil=>result=-2,case _=>result=value+5}
 result
}
fn guarded(value:?i32)->i32 {
 value match {case nil=>-3,case _ if value>0=>value+6,case _=>value+7}
}
fn main() {
 print(residual(10));print(residual(nil))
 print(statement_match(10));print(statement_match(nil))
 print(guarded(10));print(guarded(-10));print(guarded(nil))
}`

func TestResidualMatchRefinesTheOriginalOptionalLocal(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "residual_optional_match.able", residualMatchFlowSource)); got != "14\n-1\n15\n-2\n16\n-3\n-3\n" {
		t.Fatalf("residual match refinement: %q", got)
	}
}
