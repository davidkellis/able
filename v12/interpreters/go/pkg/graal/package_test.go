package graal

import (
	"os"
	"path/filepath"
	"testing"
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

func TestPackageImportMatchesInterpreter(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping interpreter parity in short mode")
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
	refOut := runReferenceEntry(t, entry)
	if graalOut != refOut {
		t.Fatalf("Graal output %q, interpreter output %q", graalOut, refOut)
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
