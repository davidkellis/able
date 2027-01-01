package graal

import "testing"

func TestNativeReadOutcomeAffineOverlaysIgnoreFailedWrites(t *testing.T) {
	source := `fn changed(index:i64)->i64 {
 values:Array i64:=[10,20,30,40]
 (values[index]=77_i64) or {}
 values[1]=88_i64
 (values[0] or {-1_i64})+(values[1] or {-1_i64})+(values[2] or {-1_i64})+(values[3] or {-1_i64})
}
fn ordered()->i64 {
 values:Array i64:=[10,20,30,40]
 key:=0_i64
 values[key]=77_i64
 key=3_i64
 values[key]=99_i64
 (values[4294967296_i64]=200_i64) or {}
 discarded:=values[99] or {-100_i64}
 discarded+(values[0] or {-1_i64})+(values[3] or {-1_i64})
}
fn raw(index:i64)->!i64 {values:Array i64:=[10,20,30,40];(values[99]=77_i64) or {};values[index]}
fn main(){
 print(changed(0));print(changed(2));print(changed(-1));print(changed(4));print(changed(4294967296_i64))
 print(ordered());print(raw(2));print(raw(99) or {err=>err.message()})
}`
	want := "235\n215\n168\n168\n168\n76\n30\nindex 99 out of bounds for length 4\n"
	jar := compileJar(t, "native_affine_outcome_overlays.able", source)
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("affine Result overlays %q, want %q", got, want)
	}
	assertNativeOutcomeStorage(t, jar, false, false)
}
