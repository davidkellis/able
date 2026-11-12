package graal

import "testing"

func TestGeneratorDirectContinuationLocalsAndEffects(t *testing.T) {
	source := `fn effect(n:i64)->i64 {print(n);n+1_i64}
fn main(){n:=3_i64
 iter:=Iterator i64 {gen=>x:=effect(n);gen.yield(x);gen.yield(effect(x));gen.stop();print("unreachable")}
 print("created");n=7_i64;print(iter.next());n=20_i64;print(iter.next());print(iter.next());iter.close()
 unfinished:=Iterator i64 {gen=>print("must not start");gen.yield(1_i64)};unfinished.close();print(unfinished.next())
 failed:=Iterator i64 {gen=>gen.yield(effect(2_i64));raise "failure"}
 print(failed.next());failed.next() rescue {case err:Error=>print(err.message())};print(failed.next())
}`
	want := "created\n7\n8\n8\n9\n[iterator_end]\n[iterator_end]\n2\n3\nfailure\n[iterator_end]\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generator_direct.able", source)); got != want {
		t.Fatalf("direct generator continuation: %q, want %q", got, want)
	}
}
