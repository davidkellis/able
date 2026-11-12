package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPartialImportsPreserveDefinitionScopeAndMethodRenames(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"package.yml": "name: partial_imports\n",
		"definitions.able": `package definitions
private fn secret()->String {"definition"}
fn pair<T>(left:T,right:T)->String {secret()}
fn choose(left:i32,right:i32)->String {secret()}
private fn choose(left:bool,right:bool)->String {"private"}
struct Cell
methods Cell {fn join(self:Self,left:i32,right:i32)->String {secret()}}
`,
		"main.able": `package main
import partial_imports.definitions::scope
import partial_imports.definitions.{pair::combine,Cell,join::append}
fn secret()->String {"caller"}
fn main(){qualified:=scope.choose(1);print(qualified(2))
 renamed:=combine("left");print(renamed("right"))
 cell:=Cell;member:=cell.append(3);print(member(4))
 exported:=append(cell,5);print(exported(6))}
`,
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	entry := filepath.Join(root, "main.able")
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(root, "partial-imports.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "definition\ndefinition\ndefinition\ndefinition\n" {
		t.Fatalf("partial import scope: %q", got)
	}
	if err := os.WriteFile(entry, []byte("package main\nimport partial_imports.definitions::scope\nfn main(){value:=scope.choose(true)}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := compileFile(entry); err == nil {
		t.Fatal("private overload became a public partial target")
	}
}
