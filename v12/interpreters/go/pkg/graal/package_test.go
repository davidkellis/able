package graal

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"able/interpreter-go/pkg/compiler"
	"able/interpreter-go/pkg/driver"
)

const packageMainSource = `package main

import demo.greet
import demo.greet.{hello::hi, Point}

fn main() {
  print(greet.hello())
  print(hi())
  print(greet.label(Point { name: "Ada" }))
}
`

const packageGreetSource = `package greet

struct Point {
  name: String,
}

fn hello() -> String { "hi" }

fn label(p: Point) -> String { p.name }

private fn hidden() -> String { "no" }
`

func TestPackageImport(t *testing.T) {
	java := graalJava(t)
	root := writePackage(t)
	jar, err := compileFile(filepath.Join(root, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "program.jar")
	if err := os.WriteFile(path, jar, 0o644); err != nil {
		t.Fatal(err)
	}
	got := runJar(t, java, path)
	const want = "hi\nhi\nAda\n"
	if got != want {
		t.Fatalf("output %q, want %q", got, want)
	}
}

func TestPackageImportMatchesGoCompiler(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping Go compiler parity in short mode")
	}
	java := graalJava(t)
	root := writePackage(t)
	entry := filepath.Join(root, "main.able")
	jar, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "program.jar")
	if err := os.WriteFile(path, jar, 0o644); err != nil {
		t.Fatal(err)
	}
	graalOut := runJar(t, java, path)
	goOut := runGoEntry(t, entry)
	if graalOut != goOut {
		t.Fatalf("Graal output %q, Go compiler output %q", graalOut, goOut)
	}
}

func writePackage(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "package.yml"), []byte("name: demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "main.able"), []byte(packageMainSource), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "greet.able"), []byte(packageGreetSource), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func runGoEntry(t *testing.T, entry string) string {
	t.Helper()
	moduleRoot, err := filepath.Abs(filepath.Join(".", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	workDir := filepath.Join(moduleRoot, "tmp", "ablegraal-parity-"+t.Name())
	if err := os.RemoveAll(workDir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(workDir) })
	loader, err := driver.NewLoader(nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { loader.Close() })
	program, err := loader.Load(entry)
	if err != nil {
		t.Fatal(err)
	}
	comp := compiler.New(compiler.Options{
		PackageName: "main",
		EmitMain:    true,
		EntryPath:   entry,
	})
	result, err := comp.Compile(program)
	if err != nil {
		t.Fatal(err)
	}
	outputDir := filepath.Join(workDir, "out")
	if err := result.Write(outputDir); err != nil {
		t.Fatal(err)
	}
	binPath := filepath.Join(workDir, "compiled-bin")
	build := exec.Command("go", "build", "-o", binPath, ".")
	build.Dir = outputDir
	cache := os.Getenv("GOCACHE")
	if cache == "" {
		cache = filepath.Join(moduleRoot, ".gocache")
	}
	build.Env = append(os.Environ(), "GOCACHE="+cache)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, output)
	}
	run := exec.Command(binPath)
	var stdout, stderr bytes.Buffer
	run.Stdout = &stdout
	run.Stderr = &stderr
	if err := run.Run(); err != nil {
		t.Fatalf("compiled program failed: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}
	return stdout.String()
}
