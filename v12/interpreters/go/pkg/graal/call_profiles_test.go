package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestGuardedCallProfilesPreserveEffectsAndRedefinition(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	jar := compileJar(t, "call_profiles.able", `
struct Box {value:i64}
calls:i64:=0
fn touch(n:i64)->i64 {i:=0_i64;while i < 1_i64 {i=i+1};calls=calls+1;n+calls}
fn count()->i64 {i:=0_i64;while i < 1_i64 {i=i+1};calls}
fn unit(n:i64)->void {i:=0_i64;while i < 1_i64 {i=i+1};calls=calls+1}
fn fresh(n:i64)->Box {i:=0_i64;while i < 1_i64 {i=i+1};Box {value:n}}
fn optional(n:i64)->?i64 {i:=0_i64;while i < 1_i64 {i=i+1};n}
fn boolean(n:i64)->bool {i:=0_i64;while i < 1_i64 {i=i+1};n!=0}
fn single(n:i64)->f32 {i:=0_i64;while i < 1_i64 {i=i+1};n as f32}
fn double(n:i64)->f64 {i:=0_i64;while i < 1_i64 {i=i+1};n as f64}
fn echo(n:i64)->i64 {i:=0_i64;while i < 1_i64 {i=i+1};n}
fn overflow(n:i64)->i64 {i:=0_i64;while i < 1_i64 {i=i+1};n+1}
fn recursive(n:i64)->i64 {i:=0_i64;while i < 1_i64 {i=i+1};if n > 0 {1+recursive(n-1)} else {0}}
fn switch_value(n:i64)->i64 {
  i:=0_i64;while i < 1_i64 {i=i+1}
  n match {case 0=>10,case 1=>11,case 2=>12,case 3=>13,case 4=>14,case 5=>15,case 6=>16,case 7=>17,case _=>99}
}
fn protected(n:i64)->i64 {
  i:=0_i64;while i < 1_i64 {i=i+1}
  (n+1) rescue {case OverflowError {}=> -3_i64}
}
fn closure(n:i64)->i64 {
  i:=0_i64;while i < 1_i64 {i=i+1}
  f:=fn()->i64 {n};f()
}
fn paired(n:i64)->i64 {sum:=0_i64;i:=0_i64;while i < n {sum=sum.wrapping_add(i);i+=1_i64};sum}
fn main(){}`)
	java := graalJava(t)
	dir := t.TempDir()
	source, err := os.ReadFile("testdata/CallProfileCheck.java")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "CallProfileCheck.java")
	if err := os.WriteFile(path, source, 0o600); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command(filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, "-d", dir, path).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "CallProfileCheck").CombinedOutput()
	if err != nil || string(output) != "call profile checks passed\n" {
		t.Fatalf("profiles: %v\n%s", err, output)
	}
}
