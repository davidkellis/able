package graal

import (
	"strconv"
	"strings"
	"testing"
)

func TestWhileAdditionGuardsObserveMidLoopRedefinition(t *testing.T) {
	useCanonicalOSLibrary(t)
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	next := "fn value(i:i64)->i64 {print(i);9223372036854775807_i64}"
	initial := strings.ReplaceAll(`fn value(i:i64)->i64 {
 print(i)
 if i==0 {
  p:=dyn.package("reduce.values") or {err=>raise err}
  p.def(NEXT) or {err=>raise err}
 }
 1_i64
}`, "NEXT", strconv.Quote(next))
	source := strings.ReplaceAll(`import able.core.errors.{OverflowError}
watch:bool:=false
fn reduce(n:i64)->i64 {
 dynimport reduce.values.{value}
 sum:i64:=0;i:i64:=0
 while i < n {sum=sum+value(i);if watch {print("stored")};i=i+1}
 sum
}
fn main() {
 p:=dyn.def_package("reduce.values")!
 p.def("fn value(i:i64)->i64 {1_i64}")!
 iteration:i64:=0
 while iteration < 20000_i64 {reduce(3);iteration=iteration+1}
 p.def(INITIAL)!
 watch=true
 print(reduce(3) rescue {case _:OverflowError=>99_i64})
 p.def("fn value(i:i64)->i64 {7_i64}")!
 print(reduce(3))
}`, "INITIAL", strconv.Quote(initial))
	want := "0\nstored\n1\n99\nstored\nstored\nstored\n21\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("dynamic reduction effects: got %q, want %q", got, want)
	}
}
