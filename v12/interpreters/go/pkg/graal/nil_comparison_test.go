package graal

import "testing"

func TestNilComparisonTraversesNestedOutcomes(t *testing.T) {
	source := `extern java fn nested(which:i32)->!(?i32) {if(which<0)throw host_error("failed");return which==0?null:which;}
fn other(which:i32)->?(!i32) {nested(which)}
union Choice = ?i32 | String
fn choice(value:Choice)->bool {nil==value}
fn main() {
 print(nested(0)==nil);print(nil==nested(0));print(nested(1)==nil);print(nested(-1)==nil)
 print(other(0)!=nil);print(nil!=other(1));print(other(-1)==nil)
 print(choice(nil));print(choice(2));print(choice("text"))
 print(100+(if nested(0)==nil {7} else {9}))
}`
	want := "true\ntrue\nfalse\nfalse\nfalse\ntrue\nfalse\ntrue\nfalse\nfalse\n107\n"
	if got := runJar(t, graalJava(t), compileJar(t, "nil_nested.able", source)); got != want {
		t.Fatalf("nil: %q, want %q", got, want)
	}
}
