package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompositeDictionariesKeepPrivateGenericChoices(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"package.yml": "name: composite_calls\n",
		"defs.able": `package defs
struct Item {n:i32}
interface Name {
 fn name(self:Self)->String
 fn copy(self:Self)->Self {self}
 fn label<T>(self:Self,value:T)->String {self.name()}
}
interface Tag {fn tag(self:Self)->String}
interface Both = Name + Tag
`,
		"main.able": `package main
import composite_calls.a.{make::make_a}
import composite_calls.b.{make::make_b}
import composite_calls.defs.{Item,Name,Tag,Both}
impl Name for Item {fn name(self:Self)->String {"consumer"}}
impl Tag for Item {fn tag(self:Self)->String {"consumer"}}
fn main() {
 a:=make_a();b:=make_b()
 print(a.name());print(b.name());print(a.tag());print(b.tag())
 print(a.copy().name());print(b.copy().tag())
 print(a.label(false));print(b.label(1));print(Both.label(a,1));print(Name.name(a))
}`,
	}
	for _, name := range []string{"a", "b"} {
		files[name+".able"] = "package " + name + `
import composite_calls.defs.{Item,Name,Tag,Both}
private fn secret()->String {"` + name + `"}
private impl Name for Item {
 fn name(self:Self)->String {secret()}
 fn label<T>(self:Self,value:T)->String {secret()}
}
private impl Tag for Item {fn tag(self:Self)->String {secret()+":tag"}}
fn make()->Both {Item {n:7}}
`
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
	path := filepath.Join(root, "composite.jar")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "a\nb\na:tag\nb:tag\na\nb:tag\na\nb\na\na\n" {
		t.Fatalf("private composite dictionary: %q", got)
	}
}

func TestCompositeProofDoesNotChooseConflictingSlots(t *testing.T) {
	source := `interface Left {fn name(self:Self)->String}
interface Right {fn name(self:Self)->String}
interface Both = Left + Right
struct Item {}
impl Left for Item {fn name(self:Self)->String {"left"}}
impl Right for Item {fn name(self:Self)->String {"right"}}
fn consume(value:Both) {}
fn main() {consume(Item {})}`
	_, err := compileSource("ambiguous_composite.able", []byte(source))
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("ambiguous composite slots: %v", err)
	}
}
