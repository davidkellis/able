package graal

import (
	"os"
	"path/filepath"
	"testing"
)

var iteratorScopeSources = map[string]string{
	"package.yml": "name: iterator_scope\n",
	"contracts.able": `package contracts
struct IteratorEnd {}
interface Iterator T {fn next(self:Self)->T|IteratorEnd;fn close(self:Self)->void}
interface Iterable T {fn iterator(self:Self)->Iterator T}`,
	"collection.able": `package collection
import iterator_scope.contracts.{Iterator,Iterable,IteratorEnd}
struct Cursor {next_value:i32,closes:Array i32}
impl Iterator i32 for Cursor {
 fn next(self:Self)->i32|IteratorEnd {
  if self.next_value>=3 {return IteratorEnd}
  value:=self.next_value;self.next_value=self.next_value+1;value
 }
 fn close(self:Self)->void {self.closes[0]=(self.closes[0] or {err=>raise err})+1}
}
struct Sequence {closes:Array i32}
impl Iterable i32 for Sequence {fn iterator(self:Self)->Iterator i32 {Cursor {next_value:0,closes:self.closes}}}`,
	"main.able": `package main
import iterator_scope.collection.{Sequence,Cursor}
struct IteratorEnd {unrelated:bool}
fn main() {
 closes:=[0];sum:=0;for value in Sequence {closes} {sum=sum+value}
 print(sum);print((closes[0] or {err=>raise err}));for value in Cursor {next_value:0,closes} {print(value);break}
 print((closes[0] or {err=>raise err}))
}`,
}

func TestProtocolForUsesIteratorDeclarationSentinel(t *testing.T) {
	root := t.TempDir()
	for name, source := range iteratorScopeSources {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	body, err := compileFile(filepath.Join(root, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "iterator.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "3\n1\n0\n2\n" {
		t.Fatalf("iterator sentinel/cleanup: %q", got)
	}
}
