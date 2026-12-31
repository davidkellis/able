package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNamedImplementationImportedDefaultsFixture(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "10_05_interface_named_impl_defaults", "main.able")
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "named.jar")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "desc:fancy-7\ndesc:plain-7\nfancy-7\nplain-7\n" {
		t.Fatalf("named defaults: %q", got)
	}
}

func TestNamedImplementationCallsFixture(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "10_24_named_implementation_calls", "main.able")
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "named_calls.jar")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	want := "desc:a\ndesc:b\na\n7\na\nb\nb\na\ndesc:a\ndesc:hidden\n42\n0\n1\n7\n10\n7\n13\n30\n"
	if got := runJar(t, graalJava(t), path); got != want {
		t.Fatalf("named calls fixture: %q", got)
	}
}

func TestNamedImplementationStaticsSelfAndPartialValues(t *testing.T) {
	source := `interface Monoid for T {
 fn id()->Self
 fn op(self:Self,other:Self)->Self
 fn copy(self:Self)->Self {self}
}
impl Monoid for i32 {
 fn id()->Self {0}
 fn op(self:Self,other:Self)->Self {42}
}
Sum = impl Monoid for i32 {
 fn id()->Self {0}
 fn op(self:Self,other:Self)->Self {self+other}
}
Product = impl Monoid for i32 {
 fn id()->Self {1}
 fn op(self:Self,other:Self)->Self {self*other}
}
fn main() {
 print(5.op(2));print(Sum.id());print(Product.id())
 print(Sum.op(5,2));print(Product.op(5,2));print(Sum.copy(9))
 combine:=Sum.op;print(combine(3,4))
 add5:=Sum.op(5);print(add5(8));print(5 |> Product.op(6))
}`
	want := "42\n0\n1\n7\n10\n9\n7\n13\n30\n"
	if got := runJar(t, graalJava(t), compileJar(t, "named_static.able", source)); got != want {
		t.Fatalf("named statics/values: %q", got)
	}
}

func TestNamedImplementationGenericTargetsAndMethods(t *testing.T) {
	source := `struct Box T {value:T}
interface Label for T {
 fn name(self:Self)->String
 fn label<U>(self:Self,value:U)->String {self.name()}
}

First = impl<T> Label for Box T {fn name(self:Self)->String {"first"}}
Second = impl<T> Label for Box T {fn name(self:Self)->String {"second"}}
fn main() {
 one:=Box {value:1};two:=Box {value:"two"}
 print(First.name(one));print(Second.name(two))
 print(First.label(one,false));print(Second.label<i32>(one,2))
 label:(Box i32,bool)->String:=Second.label
 print(label(one,true));partial:bool->String:=First.label(one);print(partial(false))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "named_generic.able", source)); got != "first\nsecond\nfirst\nsecond\nsecond\nfirst\n" {
		t.Fatalf("named generics: %q", got)
	}
}

func TestNamedImplementationIsNeverImplicit(t *testing.T) {
	for _, call := range []string{"Item {}.name()", "consume(Item {})"} {
		source := `interface Label for T {fn name(self:Self)->String}
struct Item {}
Named = impl Label for Item {fn name(self:Self)->String {"named"}}
fn consume(value:Label)->String {value.name()}
fn main() {print(` + call + `)}`
		if _, err := compileSource("named_implicit.able", []byte(source)); err == nil {
			t.Fatalf("named implementation selected implicitly: %s", call)
		}
	}
	_, err := compileSource("named_duplicate.able", []byte(`interface Label for T {fn name(self:Self)->String}
struct Item {}
Named = impl Label for Item {fn name(self:Self)->String {"first"}}
Named = impl Label for Item {fn name(self:Self)->String {"second"}}
fn main() {}`))
	if err == nil || !strings.Contains(err.Error(), "conflicts") {
		t.Fatalf("duplicate implementation namespace: %v", err)
	}
}

func namedImportProgram(t *testing.T, main string) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"package.yml": "name: named_imports\n",
		"defs.able": `package defs
interface Label for T {fn name(self:Self)->String;fn describe(self:Self)->String {"desc:"+self.name()}}
struct Item {}
`,
		"main.able":      "package main\n" + main,
		"collision.able": "package collision\nstruct Fancy {}\n",
	}
	for _, name := range []string{"a", "b"} {
		files[name+".able"] = "package " + name + `
import named_imports.defs.{Label,Item}
Fancy = impl Label for Item {fn name(self:Self)->String {"` + name + `"}}
Hidden = private impl Label for Item {fn name(self:Self)->String {"hidden"}}
fn own()->String {Hidden.describe(Item {})}
`
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(root, "main.able")
}

func TestNamedImplementationImportAliasesWildcardAndPrivacy(t *testing.T) {
	entry := namedImportProgram(t, `import named_imports.a::left
import named_imports.a.{Fancy::A,own::private_a}
import named_imports.b.*
import named_imports.defs.{Item}
fn main() {
 item:=Item {};print(left.Fancy.describe(item));print(A.describe(item))
 print(Fancy.describe(item));describe:=left.Fancy.describe;print(describe(item))
 print(private_a())
}`)
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "imports.jar")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "desc:a\ndesc:a\ndesc:b\ndesc:a\ndesc:hidden\n" {
		t.Fatalf("named import paths: %q", got)
	}
	for _, imports := range []string{
		"import named_imports.a.{Fancy}\nimport named_imports.b.{Fancy}",
		"import named_imports.a.*\nimport named_imports.b.*",
		"import named_imports.a.{Fancy}\nimport named_imports.collision.*",
		"import named_imports.collision.*\nimport named_imports.a.{Fancy}",
		"import named_imports.a.{Hidden}",
		"import named_imports.a::scope\nfn invalid() {scope.Hidden.name(1)}",
		"import named_imports.a.*\nfn invalid() {Hidden.name(1)}",
	} {
		bad := namedImportProgram(t, imports+"\nfn main() {}")
		if _, err := compileFile(bad); err == nil {
			t.Fatalf("invalid named import accepted: %s", imports)
		}
	}
}

func TestNamedImplementationConcreteGenericSelfAndUnionResults(t *testing.T) {
	source := `struct Left {n:i32}
struct Right {n:i32}
interface Choice for T {
 fn flip(self:Self)->Self
 fn keep(self:Self)->Self {self}
 fn choose<U>(self:Self,other:Self,value:U)->Self
}
Named = impl Choice for Left | Right {
 fn flip(self:Self)->Self {self match {case Left {n}=>Right {n},case Right {n}=>Left {n}}}
 fn choose<U>(self:Self,other:Self,value:U)->Self {other}
}
fn main() {
 left:=Left {n:7};right:=Right {n:9}
 print(Named.flip(left) match {case Right {n}=>n,case _=>0})
 print(Named.keep(left) match {case Left {n}=>n,case _=>0})
 print(Named.choose(left,right,false) match {case Right {n}=>n,case _=>0})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "named_generic_self.able", source)); got != "7\n7\n9\n" {
		t.Fatalf("named generic Self/union carrier: %q", got)
	}
}
