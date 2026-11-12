package graal

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func jarFailure(t *testing.T, jar string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, graalJava(t), "-jar", jar)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
		t.Fatalf("expected exit 1: %v\nstdout: %s\nstderr: %s", err, &stdout, &stderr)
	}
	return stderr.String()
}

func TestAbleSourceDiagnostics(t *testing.T) {
	source := "fn overflow(n:i32)->i32 { n + 1 }\nfn call(n:i32)->i32 { overflow(n) }\nfn main() { print(call(2147483647)) }\n"
	got := jarFailure(t, compileJar(t, "source.able", source))
	want := "runtime: source.able:1:27 integer overflow\nnote: source.able:2:23 called from here\nnote: source.able:3:19 called from here\n"
	if got != want {
		t.Fatalf("source diagnostic %q, want %q", got, want)
	}
}

func TestDynamicSourceDiagnostics(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
  pkg := dyn.def_package("diagnostics.dynamic")!
  pkg.def("fn fail(n:i64)->i64 { n // 0 }")!
  dynimport diagnostics.dynamic.{fail}
  print(fail(1))
}`
	got := jarFailure(t, compileJar(t, "dynamic_source.able", source))
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "runtime: ") || !strings.Contains(lines[0], "dyn.able:1:23 division by zero") || lines[1] != "note: dynamic_source.able:5:9 called from here" {
		t.Fatalf("dynamic source diagnostic: %q", got)
	}
}

func TestSpecializedLoopSourceDiagnostics(t *testing.T) {
	source := `enabled:=false
fn run(n:i64)->i64 {
  i:=0_i64
  while i < n {i=i+1}
  if enabled {10_i64 // 0_i64} else {i}
}
fn main(){
  i:=0_i64
  while i < 40_i64 {run(5_i64);i=i+1}
  enabled=true
  print(run(5_i64))
}`
	got := jarFailure(t, compileJar(t, "specialized_source.able", source))
	if !strings.HasPrefix(got, "runtime: specialized_source.able:5:") ||
		!strings.Contains(got, "division by zero\n") || !strings.Contains(got, "note: specialized_source.able:11:") {
		t.Fatalf("specialized source diagnostic: %q", got)
	}
}
