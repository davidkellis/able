package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestImportedDeclarationContexts(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"package.yml": "name: demo\n",
		"types.able": `package types
private type Local = i16
type Count = Local
type Container T = Box T
struct Box T { value:T, stamp:Local }
struct Item { value:Count }
interface Read { fn read(self:Self)->Count }
fn identity<T>(value:T)->T { value }
fn inferred() { 7_i16 }
fn wrap<T>(value:T)->Box T { Box T {value:value, stamp:2_i16} }
`,
		"main.able": `package main
import demo.types
import demo.types.{Count, Container, Box, Item, identity, inferred, wrap}
type Local = bool
struct Wrapper { item:Item }
fn local(value:Count)->Count { value }
fn boxed(value:Box String)->String { value.value }
fn main() {
  print(local(inferred()))
  print(identity(3_i8)); print(types.identity(4_u16))
  value:Container String := wrap("hello")
  print(boxed(value)); print(value.stamp)
  print(types.inferred())
  print(Wrapper {item:Item {value:5_i16}}.item.value)
}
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
	path := filepath.Join(t.TempDir(), "declarations.jar")
	if err := os.WriteFile(path, jar, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "7\n3\n4\nhello\n2\n7\n5\n" {
		t.Fatalf("output %q", got)
	}
}

func TestForwardAndRecursiveNominalDeclarations(t *testing.T) {
	source := `
struct First { second:Second }
struct Second { value:i32 }
struct Node { value:i32, next:?Node }
struct Box { choice:Choice }
union Choice = First | i32
fn main() {
  print(First {second:Second {value:7}}.second.value)
  node := Node {value:8, next:nil}
  print(node.value); print(!node.next)
  box := Box {choice:9}
  print(box.choice match {case n:i32=>n,case _=>0})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "forward_nominals.able", source)); got != "7\n8\ntrue\n9\n" {
		t.Fatalf("output %q", got)
	}
}
