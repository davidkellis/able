package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestDynamicPackageLookupAndDefinitionResults(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	jar := compileJar(t, "package_results.able", `
fn main() {
  dyn.package("missing.package") match {
    case failure: Error => print(failure.message())
    case _ => print("unexpected package")
  }
  pkg := dyn.def_package("package.results")!
  alias := dyn.package("package.results")!
  pkg.def("fn answer()->i64 {41}")!
  print("defined")
  dynimport package.results.{answer}
  print(answer())
  alias.def("fn answer(") match {
    case _: Error => print("definition error")
    case _ => print("unexpected success")
  }
  print(answer())
  print(10_i64 + (alias.def("fn answer()->i64 {42}") match {
    case _: Error => 0_i64
    case _ => 2_i64
  }))
  print(answer())
  print(20_i64 + (dyn.package("another.missing") match {
    case _: Error => 3_i64
    case _ => 0_i64
  }))
}
`)
	want := "dyn.package: package 'missing.package' not found\ndefined\n41\ndefinition error\n41\n12\n42\n23\n"
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("package results: %q, want %q", got, want)
	}
}

func TestDynamicPackageConcurrentLookup(t *testing.T) {
	openJars(t)
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	jar := compileJar(t, "package_registry.able", "struct Empty {}\nfn main() {}")
	java := graalJava(t)
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", classes, "testdata/DynamicPackagesOracle.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile package oracle: %v\n%s", err, output)
	}
	// Dynamic artifact URLs must also work when temporary paths need escaping.
	spaceDir := filepath.Join(t.TempDir(), "dynamic files")
	if err := os.Mkdir(spaceDir, 0700); err != nil {
		t.Fatal(err)
	}
	cmd = exec.CommandContext(ctx, java, "-Djava.io.tmpdir="+spaceDir, "-cp", jar+string(os.PathListSeparator)+classes, "DynamicPackagesOracle")
	if output, err := cmd.CombinedOutput(); err != nil || string(output) != "dynamic package registry passed\n" {
		t.Fatalf("dynamic package registry: %v\n%s", err, output)
	}
}

func TestDynamicPackageModuleImportsAndScopedAliases(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "06_10_dynamic_package_lookup_scopes", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, "123\n126\ndyn.package: package 'lookup.missing' not found\ndefinition error\n126\n14\n84\n13\n33\n35\n42\n43\n129\ndivision by zero\n54\ncustom error\ntrue\n66\n98\n")
}

func TestDynamicBuiltinErrorIdentity(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 pkg:=dyn.def_package("builtin.errors")!
 pkg.def("fn divide(n:i64)->i64 {n // 0}")!
 dynimport builtin.errors.{divide}
 print(20_i64+(divide(1_i64) rescue {case DivisionByZeroError {}=>3_i64}))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "builtin_identity.able", source)); got != "23\n" {
		t.Fatalf("dynamic builtin error identity: %q", got)
	}
}
