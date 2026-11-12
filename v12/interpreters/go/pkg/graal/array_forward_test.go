package graal

import "testing"

func TestArrayForwardingSemantics(t *testing.T) {
	source := `
fn event(n:i64)->i64 { print(n);n }
fn direct(n:i64)->i64 { xs:=[n,n+1,n+2];xs[n%3]=event(7);(xs[n%3] or {err=>raise err}) }
fn mutated(n:i64)->i64 { xs:=[10,20,30];xs[n%3]=7;n=n+1;(xs[n%3] or {err=>raise err}) }
fn pattern_mutated(n:i64)->i64 { xs:=[10,20,30];xs[n%3]=7;[n]=[n+1];(xs[n%3] or {err=>raise err}) }
fn overwritten(n:i64)->i64 { xs:=[10,20,30];xs[n%3]=7;xs[(n+3)%3]=9;(xs[n%3] or {err=>raise err}) }
fn captured(n:i64)->i64 { xs:=[10,20,30];xs[n%3]=7;f:=fn()->i64{n=n+1;n};f();(xs[n%3] or {err=>raise err}) }
fn invalid(n:i64)->i64 { xs:=[10,20,30];xs[n]=7;(xs[n] or {err=>raise err}) }
fn main() {
  print(direct(1))
  print(mutated(0))
  print(pattern_mutated(0))
  print(overwritten(0))
  print(captured(0))
  print(invalid(-1) rescue {case IndexError {} => -1_i64})
  print(invalid(4294967296_i64) rescue {case IndexError {} => -2_i64})
}
`
	want := "7\n7\n20\n20\n9\n20\n-1\n-2\n"
	if got := runJar(t, graalJava(t), compileJar(t, "array_forward.able", source)); got != want {
		t.Fatalf("forwarding output %q, want %q", got, want)
	}
}
