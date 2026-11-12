package graal

import "testing"

func TestOpenIntegerBoundProfilesObserveRedefinitions(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	jar := compileJar(t, "integer_bound_profiles.able", `
fn up(start:i64)->i64 {
 dynimport boundprofiles.values.{bound}
 n:=bound();i:=start
 while i < n {i+=1_i64}
 i
}
fn main()->void {
 p:=dyn.def_package("boundprofiles.values") or{e=>raise e}
 p.def("fn bound()->i64 {7_i64}") or{e=>raise e}
 calls:=0_i64;sum:=0_i64
 while calls < 160_i64 {sum+=up(0_i64);calls+=1_i64}
 print(sum)
 p.def("fn bound()->i64 {9_i64}") or{e=>raise e}
 print(up(0_i64))
 p.def("fn bound()->i64 {1_i64}") or{e=>raise e}
 print(up(0_i64))
 p.def("fn bound()->i32 {3_i32}") or{e=>raise e}
 print(up(0_i64))
}`)
	if got := runJar(t, graalJava(t), jar); got != "1120\n9\n1\n3\n" {
		t.Fatalf("bound profile retained an obsolete value: %q", got)
	}
}
