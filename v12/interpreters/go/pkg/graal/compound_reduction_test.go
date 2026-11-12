package graal

import "testing"

func TestCompoundReductionGuardsPreserveFailures(t *testing.T) {
	source := `fn term(i:i64)->i64 {print(i);if i==0 {1_i64}else{9223372036854775807_i64}}
fn run()->i64 {i:=0_i64;sum:=0_i64;while i < 2_i64 {sum+=term(i);print("stored");i+=1_i64};sum}
fn reassigned_step(){i:=9223372036854775806_i64;while i < 9223372036854775807_i64 {
 do {rhs:=1_i64;rhs=2_i64;old:=i;next:=old+rhs;i=next;next};print("wrong");break
}}
fn backwards_step(){i:=0_i64;sum:=4611686018427387903_i64;while i < 1_i64 {
 sum+=4611686018427387904_i64
 do {rhs:=1_i64;rhs=-1_i64;old:=i;next:=old+rhs;i=next;next}
 if i==(-2_i64) {break}
}}
fn main(){do {print(run())} rescue {case _:Error=>print("overflow")};do {reassigned_step()} rescue {case _:Error=>print("step")};do {backwards_step();print("wrong")} rescue {case _:Error=>print("prefix")}}`
	if got := runJar(t, graalJava(t), compileJar(t, "compound_reduction.able", source)); got != "0\nstored\n1\noverflow\nstep\nprefix\n" {
		t.Fatalf("compound reduction: %q", got)
	}
}
