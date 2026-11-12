package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestImportedDependentInterfaceBaseIdentity(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"package.yml": "name: demo\n",
		"contracts.able": `package contracts
interface Compare R for S {fn same(self:Self,other:R)->bool}
interface Complete for T : Compare T {fn label(self:Self)->String}
`,
		"values.able": `package values
import demo.contracts.{Complete}
struct Item {n:i32}
impl Complete for Item {
 fn same(self:Self,other:Self)->bool {self.n==other.n}
 fn label(self:Self)->String {"item"}
}

`,
		"main.able": `package main
import demo.values.{Item}
import demo.contracts.{Compare, Complete}
fn check(a:Compare Item,b:Item)->bool {a.same(b)}
fn describe(a:Complete)->String {a.label()}
fn main(){a:=Item {n:4};print(check(a,Item {n:4}));print(check(a,Item {n:5}));print(describe(a))}
`,
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	jar, err := compileFile(filepath.Join(root, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "test.jar")
	if err := os.WriteFile(path, jar, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "true\nfalse\nitem\n" {
		t.Fatalf("imported base: %q", got)
	}
}
