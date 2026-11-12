package graal

import "testing"

const ensureTransferSource = `struct Problem {message:String}
impl Error for Problem {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}
fn normal()->i64 {(do {print("try");7_i64}) ensure {print("normal")}}
fn optional(value:?i32)->?i32 {(do {value!}) ensure {print("optional-cleanup")}}
fn failure(value:!i32)->!i32 {(do {value!}) ensure {print("error-cleanup")}}
fn chosen()->i64 {n:=7_i64;(do {return n}) ensure {n=9_i64;print(n)}}
fn nested()->String {(do {(do {return "saved"}) ensure {print("inner")}}) ensure {print("outer")}}
fn wide(value:?i128)->?i128 {10_i128 + ((do {value!}) ensure {print("wide-cleanup")})}
fn changed()->i32 {((do {return 3}) ensure {print("raising");raise Problem {message:"cleanup"}}) rescue {case error:Error=>{print(error.message());9}}}
fn through_rescue()->i32 {(do {return 5}) rescue {case _:Error=>6}}
fn through_or()->i32 {(do {return 6}) or {error=>7}}
fn main() {
 print(normal());print(optional(nil));print(optional(4));print(failure(Problem {message:"failure"}) or {error=>error.message();99})
 print(chosen());print(nested());print(wide(nil));print(wide(18446744073709551616_i128));print(changed())
 print(through_rescue());print(through_or());print("caller-continues")
}`

func TestEnsureRunsOnReturnAndPropagation(t *testing.T) {
	want := "try\nnormal\n7\noptional-cleanup\nnil\noptional-cleanup\n4\nerror-cleanup\n99\n9\n7\ninner\nouter\nsaved\nwide-cleanup\nnil\nwide-cleanup\n18446744073709551626\nraising\ncleanup\n9\n5\n6\ncaller-continues\n"
	if got := runJar(t, graalJava(t), compileJar(t, "ensure_transfers.able", ensureTransferSource)); got != want {
		t.Fatalf("ensure transfers: %q, want %q", got, want)
	}
}

const ensureJumpSource = `fn main() {
 i:=0
 while i < 3 {
  i=i+1
  (do {if i==1 {continue};if i==2 {break}}) ensure {print(i)}
 }
 print("loop-done")
 value:=10_i64 + breakpoint 'out {(do {break 'out 7_i64}) ensure {print("breakpoint-cleanup")}}
 print(value)
 count:=0
 (do {loop {count=count+1;if count==2 {break}};print(count)}) ensure {print("loop-inside")}
 total:=0
 for n in [1,2,3] {(do {if n==1 {continue};total=total+n;if n==2 {break}}) ensure {print(n)}}
 print(total)
}`

func TestEnsureRunsOnlyForExitedJumpScopes(t *testing.T) {
	want := "1\n2\nloop-done\nbreakpoint-cleanup\n17\n2\nloop-inside\n1\n2\n2\n"
	if got := runJar(t, graalJava(t), compileJar(t, "ensure_jumps.able", ensureJumpSource)); got != want {
		t.Fatalf("ensure jumps: %q, want %q", got, want)
	}
}
