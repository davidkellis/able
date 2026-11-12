package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPipeImportsKeepDefiningScopeAndRenames(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"package.yml": "name: pipe_imports\n",
		"definitions.able": `package definitions
private fn secret()->String {"definition"}
fn combine<T>(left:T,right:T)->String {secret()}
struct Box {value:i32}
fn inspect(box:Box)->i32 {#value}
`,
		"main.able": `package main
import pipe_imports.definitions::scope
import pipe_imports.definitions.{combine::append,Box,inspect}
fn secret()->String {"caller"}
fn main(){print(1 |> scope.combine(2));print("a" |> append("b"));print(Box {value:9} |> inspect)}`,
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	body, err := compileFile(filepath.Join(root, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(root, "pipes.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "definition\ndefinition\n9\n" {
		t.Fatalf("pipe import scope: %q", got)
	}
}
