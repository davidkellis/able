package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const overloadImportsDefinitions = `package definitions
private fn suffix()->String {"definition"}
fn choose(value:i32)->String {suffix()}
fn choose(value:String)->String {value}
private fn choose(value:bool)->String {"private"}
fn wrap<T>(value:T,tag:?String)->String {tag or {suffix()}}
fn wrap(value:i32,tag:?String)->String {"concrete"}
fn local()->String {choose(true)}
callback:i32->String:=fn(value:i32)->String {"module-function"}
`

const overloadImportsMain = `package main
import overload_imports.definitions::scope
import overload_imports.definitions.{choose::pick,wrap}
fn get_function()->i32->String {scope.choose}
fn main(){
 print(scope.choose(1));print(scope.choose("qualified"));print(pick(1));print("renamed".pick())
 print(wrap("s"));print(scope.wrap(1));print(scope.local())
 callback:i32->String:=scope.choose;print(callback(1));print(get_function()(1))
 handle:Future String:=spawn scope.choose("spawn-qualified");print(handle.value() or {"failed"})
 print(scope.callback(1))
}`

func TestOverloadImportsKeepGroupsPrivacyAndDefinitionContext(t *testing.T) {
	root := t.TempDir()
	for name, source := range map[string]string{"package.yml": "name: overload_imports\n", "definitions.able": overloadImportsDefinitions, "main.able": overloadImportsMain} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	entry := filepath.Join(root, "main.able")
	data, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "imports.jar")
	if err := os.WriteFile(jar, data, 0600); err != nil {
		t.Fatal(err)
	}
	want := "definition\nqualified\ndefinition\nrenamed\ndefinition\nconcrete\nprivate\ndefinition\ndefinition\nspawn-qualified\nmodule-function\n"
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("imported overloads: %q, want %q", got, want)
	}
	for _, test := range []struct{ expression, message string }{{`scope.choose(true)`, "no overloads match"}, {`pick(true)`, "no overloads match"}, {`scope.choose`, "needs a complete callable context"}} {
		source := "package main\nimport overload_imports.definitions::scope\nimport overload_imports.definitions.{choose::pick}\nfn main(){print(" + test.expression + ")}"
		if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), test.message) {
			t.Fatalf("%s: expected %q, got %v", test.expression, test.message, err)
		}
	}
}
