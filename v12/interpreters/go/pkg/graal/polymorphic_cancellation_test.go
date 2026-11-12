package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestPolymorphicValueCancelledColdLinkDoesNotPoisonLaterCalls(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	dir, java := t.TempDir(), graalJava(t)
	path := filepath.Join(dir, "main.able")
	source := `fn install()->!void {
 p:=dyn.def_package("poly.cancel.provider")!
 p.def("struct Holder F{call:F};fn identity<T>(value:T)->T{value};fn make(){Holder{call:identity}}")!
 void
}
fn run()->i64{dynimport poly.cancel.provider.{make};box:=make();box.call<i64>(7) as i64}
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
		"testdata/PolymorphicCancellationCheck.java")
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("cancellation oracle compile: %v\n%s", err, out)
	}
	run := exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "PolymorphicCancellationCheck")
	if out, err := run.CombinedOutput(); err != nil || string(out) != "polymorphic cancellation retry passed\n" {
		t.Fatalf("cancellation oracle: %v\n%s", err, out)
	}
}
