package graal

import "testing"

func TestIfValueKeepsReachableStackWhenOtherArmRaises(t *testing.T) {
	source := `fn text(ok:bool)->String {if ok {"yes"} else {raise "no"}}
fn result(ok:bool)->!i64 {if ok {3_i64} else {raise "no"}}
fn main() {
  print(text(true))
  print(result(true))
  print(text(false) rescue {case err=>err.message()})
  print((result(false) or {0_i64}) rescue {case err=>9_i64})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "raising_branch.able", source)); got != "yes\n3\nno\n9\n" {
		t.Fatalf("reachable value branch: %q", got)
	}
}
