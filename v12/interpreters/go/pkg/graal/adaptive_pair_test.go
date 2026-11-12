package graal

import "testing"

func TestAdaptiveLoopVariantsExecuteEveryInvocationOnce(t *testing.T) {
	source := `effects:=0_i64
fn run(n:i64)->i64 {
 effects=effects+1_i64
 i:=effects%4_i64
 sum:=0_i64
 while i < n {sum=sum+i;i=i+1_i64}
 sum
}
fn main(){
 for _ in 0...200 {
  got:=run(8_i64)
  start:=effects%4_i64
  expected:=28_i64-(start*(start-1_i64)//2_i64)
  if got!=expected {raise "wrong effectful result"}
 }
 print(effects)
 print(run(7_i64));print(run(8_i64));print(effects)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "adaptive_effects.able", source)); got != "200\n21\n27\n202\n" {
		t.Fatalf("adaptive invocations: %q", got)
	}
}

func TestAdaptiveLoopVariantsRetainThrows(t *testing.T) {
	source := `effects:=0_i64
fn run(n:i64)->i64 {
 effects=effects+1_i64
 if effects%17_i64==0_i64 {raise "expected"}
 i:=0_i64;sum:=0_i64
 while i < n {sum=sum+i;i=i+1_i64}
 sum
}
fn main(){
 total:=0_i64
 for _ in 0...200 {total=total+(run(8_i64) rescue {case _=>-1_i64})}
 print(effects);print(total)
}`
	// Eleven failed invocations replace 28 with -1: 200*28 - 11*29.
	if got := runJar(t, graalJava(t), compileJar(t, "adaptive_throws.able", source)); got != "200\n5281\n" {
		t.Fatalf("adaptive throws: %q", got)
	}
}
