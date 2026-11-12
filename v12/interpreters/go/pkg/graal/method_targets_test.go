package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGeneralMethodTargetsPreserveAliasAndKernelRepresentations(t *testing.T) {
	source := `type Numbers = Array i32
type Rows T = Array (Array T)
type Count = u128
methods Numbers {fn total(self:Self)->i32 {sum:i32:=0;i:=0;while i < self.len() {sum=sum+self.read_slot(i);i=i+1};sum}}
methods Rows T {fn inner(self:Self)->Array T {self.read_slot(0)}}
methods Array T {
  fn head(self:Self)->T {self.read_slot(0)}
  fn apply<U>(self:Self,visit:T->U)->Array U {
    out:Array U:=[];i:=0
    while i < self.len() {out.push(visit(self.read_slot(i)));i=i+1}
    out
  }
}
methods Count {fn successor(self:Self)->Self {self+1}}
struct Item T {value:T}
type Cell T = Item T
methods Cell T {fn extract(self:Self)->T {self.value}}
fn main() {
  xs:Numbers:=[1,2,3];print(xs.total());print(xs.head())
  nested:Rows i32:=[xs];print(nested.inner().total())
  transformed:=xs.apply<String>(fn(value:i32)->String {"mapped"})
  print(transformed.head())
  print(Item String {value:"nominal"}.extract())
  print(18446744073709551616_u128.successor())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "general_method_targets.able", source)); got != "6\n1\n6\nmapped\nnominal\n18446744073709551617\n" {
		t.Fatalf("general method targets: %q", got)
	}
}

func TestNestedAliasArgumentsInferWithoutCapture(t *testing.T) {
	source := `type Values T = Array T
fn first<T>(xs:Values (Values T))->T {xs.read_slot(0).read_slot(0)}
fn main() {xs:Array (Array String):=[["nested"]];print(first(xs))}`
	if got := runJar(t, graalJava(t), compileJar(t, "nested_alias_inference.able", source)); got != "nested\n" {
		t.Fatalf("nested alias inference: %q", got)
	}
}

func TestArrayConstructorsKeepDeclarationIdentity(t *testing.T) {
	for name, source := range map[string]string{
		"nominal": `struct Array {value:i32}
methods Array {fn new()->Self {Array {value:7}}}
fn main() {print(Array.new().value)}`,
		"alias": `type Numbers = Array i32
fn main() {xs:=Numbers.new();xs.push(7);n:i32:=xs.len();s:u64:=xs.size();print(n);print(s)}`,
		"explicit": `fn main() {xs:=Array.new<i32>();xs.push(7);print(xs[0])}`,
		"definition": `struct Item {value:i32}
methods Item {fn make(value:i32)->Self {Item {value:value}}}
fn main() {Factory:=Item;copy:=Factory;print(copy.make(7).value)}`,
		"other_nominal": `struct Channel T {value:T}
struct Grapheme {value:i32}
fn main() {channel:Channel i32:=Channel i32 {value:7};print(channel.value);g:Grapheme:=Grapheme {value:8};print(g.value)}`,
	} {
		t.Run(name, func(t *testing.T) {
			want := "7\n"
			if name == "alias" {
				want = "1\n1\n"
			}
			if name == "other_nominal" {
				want = "7\n8\n"
			}
			if got := runJar(t, graalJava(t), compileJar(t, name+"_array_constructor.able", source)); got != want {
				t.Fatalf("constructor identity: %q", got)
			}
		})
	}
}

func TestGenericImplementationsUseNativeArrayAndAliasTargets(t *testing.T) {
	source := `interface Head T for Self {fn head(self:Self)->T;fn same(self:Self)->Self {self}}
type Items T = Array T
impl Head T for Items T {fn head(self:Self)->T {self.read_slot(0)}}
fn main() {words:Head String:=["kept"];print(words.head());print(words.same().head());numbers:Head i128:=[170141183460469231731687303715884105727_i128];print(numbers.head())}`
	if got := runJar(t, graalJava(t), compileJar(t, "native_array_implementation.able", source)); got != "kept\nkept\n170141183460469231731687303715884105727\n" {
		t.Fatalf("native array dictionaries: %q", got)
	}
}

func TestMethodFunctionsExportRenamesAndKeepDeclarationScope(t *testing.T) {
	files := map[string]string{
		"package.yml": "name: method_scope\n",
		"defs.able": `package defs
private type Hidden = Array i32
private fn suffix()->String {"definition"}
methods Hidden {
 fn total(self:Self)->i32 {self.read_slot(0)+self.read_slot(1)}
 fn label(self:Self)->String {suffix()}
 private fn hidden(self:Self)->i32 {0}
}`,
		"main.able": `package main
import method_scope.defs::scope
import method_scope.defs.{total::sum,label}
fn main() {xs:Array i32:=[2,3];print(sum(xs));print(xs.sum());print(scope.total(xs));print(xs.label())}`,
	}
	root := t.TempDir()
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	entry := filepath.Join(root, "main.able")
	jar, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "methods.jar")
	if err := os.WriteFile(path, jar, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "5\n5\n5\ndefinition\n" {
		t.Fatalf("exported methods: %q", got)
	}
	if err := os.WriteFile(entry, []byte(`package main
import method_scope.defs::scope
fn main() {xs:Array i32:=[2,3];print(scope.hidden(xs))}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := compileFile(entry); err == nil {
		t.Fatal("private method function escaped its package")
	}
}
