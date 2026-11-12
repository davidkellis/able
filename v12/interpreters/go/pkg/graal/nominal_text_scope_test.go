package graal

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestNominalFormattingPrivateFieldDictionaries(t *testing.T) {
	files := map[string]string{
		"contracts.able": `package contracts
interface Display for T {fn to_string(self:Self)->String}
struct Box T {value:T}
fn render<T:Display>(box:Box T)->void {print(box)}`,
		"values.able": `package values
struct Key {value:i64}`,
		"main.able": `package main
import collisions.a.{show::show_a}
import collisions.b.{show::show_b}
fn main()->void {show_a();show_b();show_a();show_b()}`,
	}
	for _, name := range []string{"a", "b"} {
		files[name+".able"] = "package " + name + "\n" + `import collisions.contracts.{Display,Box,render}
import collisions.values.{Key}
private impl Display for Key {fn to_string(self:Self)->String {"` + name + `"}}
fn show()->void {render(Box{value:Key{value:7_i64}})}`
	}
	entry := writeReexportPackage(t, files)
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "nominal_private_fields.jar")
	if err := os.WriteFile(jar, body, 0o600); err != nil {
		t.Fatal(err)
	}
	want := "Box { value: a }\nBox { value: b }\nBox { value: a }\nBox { value: b }\n"
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("private formatting dictionaries: got %q, want %q", got, want)
	}
}

func TestNominalFormattingRuntimeCompiledSource(t *testing.T) {
	producer := "struct Node {z:i64,next:?Node};fn render()->String{n:=Node{z:7_i64,next:nil};`value ${n}`}"
	source := fmt.Sprintf(`fn main()->void {
 p:=dyn.def_package("format.runtime.nominal") or {err=>raise err}
 p.def(%s) or {err=>raise err}
 dynimport format.runtime.nominal.{render}
 print(render())
 print(p.eval(%s))
}`, strconv.Quote(producer), strconv.Quote("n:=Node{z:9_i64,next:nil};`${n}`"))
	runScopedSource(t, source, "value Node { next: nil, z: 7 }\nNode { next: nil, z: 9 }\n", true)
}
