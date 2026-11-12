package graal

import "testing"

func TestWhileCounterBoundsPreserveOverflowAndCaptureSemantics(t *testing.T) {
	source := `fn main(){
  max:=9223372036854775807_i64
  i:=max-1;while i < max {i=i+1};print(i)
  do {while i <= max {i=i+1}} rescue {case _:Error=>print("inclusive overflow")}
  j:=0_i64
  set:=fn()->void {j=max}
  do {while j < max {set();j=j+1}} rescue {case _:Error=>print("captured overflow")}
  k:=0_i64
  do {while k < max {k=max;k=k+1}} rescue {case _:Error=>print("written overflow")}
  small:=127_i8;limit:=128_i16
  do {while small < limit {small=small+1_i8}} rescue {case _:Error=>print("width overflow")}
  x:=0_i64;y:=0_i64;end:=2_i64
  while x < end {while y < end {y=y+1};x=x+1};print(x+y)
  do {i=i+1} rescue {case _:Error=>print("later overflow")}
}`
	want := "9223372036854775807\ninclusive overflow\ncaptured overflow\nwritten overflow\nwidth overflow\n4\nlater overflow\n"
	if got := runJar(t, graalJava(t), compileJar(t, "while_increment.able", source)); got != want {
		t.Fatalf("while increment: %q, want %q", got, want)
	}
}
