package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestScopedGenericCancelledColdLinkDoesNotPoisonLaterCalls(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	dir, java := t.TempDir(), graalJava(t)
	path := filepath.Join(dir, "main.able")
	source := `import able.collections.array.{get}
fn install()->!void{
 p:=dyn.def_package("scoped.cancel.provider")!
 p.def("fn make()->Array i64{[7_i64]}")!
 void
}
fn run()->i64{dynimport scoped.cancel.provider.{make};a:=make();a.get(0)or{raise "missing"}}
fn main(){}`
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	body, err := compileFile(path)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(dir, "main.jar")
	if err := os.WriteFile(jar, body, 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	compile := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-d", dir,
		"testdata/ScopedCancellationCheck.java")
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("cancellation oracle compile: %v\n%s", err, out)
	}
	run := exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "ScopedCancellationCheck")
	if out, err := run.CombinedOutput(); err != nil || string(out) != "scoped cancellation retry passed\n" {
		t.Fatalf("cancellation oracle: %v\n%s", err, out)
	}
}
