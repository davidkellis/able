package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPackageTypeScopesAndUnionImports(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"package.yml": "name: demo\n",
		"main.able": `package main
import demo.left.{Val::LeftVal, Choice::LeftChoice, make_left, choice_left}
import demo.right.{Val::RightVal, Choice::RightChoice, make_right, choice_right}
fn main() {
  left:LeftVal := make_left()
  right:RightVal := make_right()
  print(left); print(right)
  a:LeftChoice i32 := choice_left()
  b:RightChoice bool := choice_right()
  print(a); print(b)
}`,
		"left.able": `package left
type Local = i32
union Val = i32 | String
union Choice<T> = T | String
fn make_left()->Val { item:Local := 5; item }
fn choice_left()->Choice i32 { 8 }
fn main() -> void { print("dependency main must not run") }
private union Hidden = i32 | bool
`,
		"right.able": `package right
type Local = bool
union Val = bool | String
union Choice<T> = T | String
fn make_right()->Val { item:Local := true; item }
fn choice_right()->Choice bool { false }
`,
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	jar, err := compileFile(filepath.Join(root, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "types.jar")
	if err := os.WriteFile(path, jar, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "5\ntrue\n8\nfalse\n" {
		t.Fatalf("package types: %q", got)
	}
}
