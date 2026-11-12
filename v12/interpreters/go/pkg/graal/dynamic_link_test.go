package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const dynamicLinkedSource = `
fn value(n: i64) -> i64 { print(n); n }
fn invoke(n: i64) -> i64 {
  dynimport linked.demo.{twice}
  twice(n)
}
fn main() {
  pkg := dyn.def_package("linked.demo")!
  pkg.def("fn inc(n: i64) -> i64 { n + 1 }
    fn twice(n: i64) -> i64 { dynimport linked.demo.{inc}; inc(n) * 2 }
    fn digits(a: i64, b: i64, c: i64, d: i64) -> i64 { a*1000 + b*100 + c*10 + d }")!
  print(invoke(20))
  pkg.def("fn inc(n: i64) -> i64 { n + 2 }")!
  print(invoke(20))
  dynimport linked.demo.{digits::pack}
  print(pack(value(1), value(2), value(3), value(4)))
}
`

func TestDynamicLinkedCalls(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	jar := compileJar(t, "linked.able", dynamicLinkedSource)
	if got := runJar(t, graalJava(t), jar); got != "42\n44\n1\n2\n3\n4\n1234\n" {
		t.Fatalf("dynamic calls/redefinition: %q", got)
	}
	// Check the artifact, not just source spelling: the dynamic call has a
	// primitive signature, with no array carrier or reflective call helper.
	javap := filepath.Join(filepath.Dir(graalJava(t)), "javap")
	dump, err := exec.Command(javap, "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil {
		t.Fatalf("javap: %v\n%s", err, dump)
	}
	text := string(dump)
	if !strings.Contains(text, "invokedynamic") || !strings.Contains(text, "(JJJJ)") || !strings.Contains(text, "(J)J") {
		t.Fatalf("missing typed dynamic invocation:\n%s", dump)
	}
	if strings.Contains(text, "callLong") || strings.Contains(text, "newarray") {
		t.Fatalf("dynamic calls still use argument arrays or the old helper:\n%s", dump)
	}
}

func TestDynamicLinkInvalidation(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	jar := compileJar(t, "runtime.able", `
fn through(a: i64, b: i64) -> i64 {
  dynimport link.check.{combine}
  combine(a, b)
}
fn main() {}
`)
	source, err := os.ReadFile("testdata/DynamicLinkCheck.java")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "DynamicLinkCheck.java")
	if err := os.WriteFile(path, source, 0o600); err != nil {
		t.Fatal(err)
	}
	javac := filepath.Join(filepath.Dir(graalJava(t)), "javac")
	if output, err := exec.Command(javac, "-cp", jar, "-d", dir, path).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, graalJava(t), "-cp", jar+string(os.PathListSeparator)+dir, "DynamicLinkCheck")
	output, err := cmd.CombinedOutput()
	if err != nil || string(output) != "dynamic link checks passed\n" {
		t.Fatalf("dynamic invalidation: %v\n%s", err, output)
	}
}
