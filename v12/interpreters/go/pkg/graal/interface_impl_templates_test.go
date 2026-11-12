package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const composedInterfaceSource = `
interface Read A for Self {fn read(self:Self)->A}
interface View A for Self {
  fn item(self:Self)->A
  fn same(self:Self)->Self {self}
  fn twice(self:Self)->A {self.item()}
  fn pass<U>(self:Self,value:U)->U {value}
  fn select<U>(self:Self,value:U)->A
}
struct Box T {value:T}
impl Read T for Box T {fn read(self:Self)->T {self.value}}
impl View X for Read X {fn item(self:Self)->X {self.read()};fn select<U>(self:Self,value:U)->X {self.read()}}
fn erase<T>(value:Box T)->Read T {value}
fn compose<T>(value:Read T)->View T {value}
fn main() {
  read:=erase(Box i32 {value:42})
  print(read.item())
  value:=compose(read)
  print(value.twice());print(value.same().item())
  print(value match {case box:Box i32=>box.value,case _=>0})
  text:=compose(erase(Box String {value:"text"}))
  print(text.item());print(text.same().twice())
  print(read.same().read());print(value.pass(true));print(read.pass("generic"));print(text.select(false))
  print((read as (View i32)).same().item())
}
`

func TestInterfaceTargetComposesGenericDictionaries(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "composed_interfaces.able", composedInterfaceSource)); got != "42\n42\n42\n42\ntext\ntext\n42\ntrue\ngeneric\ntext\n42\n" {
		t.Fatalf("composed dictionary output: %q", got)
	}
}

func TestImplicitImplementationParameters(t *testing.T) {
	source := `interface Extract T for Self {fn extract(self:Self)->T}
struct Item T {value:T}
impl Extract T for Item T {fn extract(self:Self)->T {self.value}}
fn main() {a:=Item i128 {value:170141183460469231731687303715884105727};print(a.extract());b:Extract String:=Item String {value:"hello"};print(b.extract())}`
	if got := runJar(t, graalJava(t), compileJar(t, "implicit_impl.able", source)); got != "170141183460469231731687303715884105727\nhello\n" {
		t.Fatalf("implicit impl: %q", got)
	}
}

func TestComposedInterfaceRetainsPrivateDeclarationDictionaries(t *testing.T) {
	files := map[string]string{
		"package.yml": "name: composed\n",
		"defs.able": `package defs
interface Source T for Self {fn read(self:Self)->T}
interface View T for Self {fn item(self:Self)->T;fn tag(self:Self)->String;fn same(self:Self)->Self {self};fn via(self:Self)->String {self.tag()}}
struct Box T {value:T}
impl Source T for Box T {fn read(self:Self)->T {self.value}}`,
		"main.able": `package main
import composed.a.{make::a}
import composed.b.{make::b}
fn main() {left:=a();right:=b();print(left.item());print(right.item());print(left.same().via());print(right.same().via())}`,
	}
	for _, name := range []string{"a", "b"} {
		files[name+".able"] = "package " + name + "\n" + `import composed.defs.{Source,View,Box}
private fn local()->String {"` + name + `"}
private impl View T for Source T {fn item(self:Self)->T {self.read()};fn tag(self:Self)->String {local()}}
fn make()->View String {source:Source String:=Box String {value:"` + name + ` value"};source}`
	}
	root := t.TempDir()
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	jar, err := compileFile(filepath.Join(root, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "composed.jar")
	if err := os.WriteFile(path, jar, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "a value\nb value\na\nb\n" {
		t.Fatalf("private composed dictionaries: %q", got)
	}
	files["main.able"] = `package main
import composed.a.{make}
import composed.defs.{Source,View,Box}
fn consume(value:View String)->String {value.item()}
fn main() {source:Source String:=Box String {value:"hidden"};print(consume(source))}`
	if err := os.WriteFile(filepath.Join(root, "main.able"), []byte(files["main.able"]), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := compileFile(filepath.Join(root, "main.able")); err == nil {
		t.Fatal("private composed implementation escaped its package")
	}
}

func TestInterfaceTargetConstraintsDoNotProveThemselves(t *testing.T) {
	source := `interface Source T for Self {fn item(self:Self)->T}
interface View for Self {fn text(self:Self)->String}
struct Item {}
impl Source i32 for Item {fn item(self:Self)->i32 {1}}
impl View for Source T where Self:View {fn text(self:Self)->String {"cyclic"}}
fn consume(view:View)->String {view.text()}
fn main() {source:Source i32:=Item {};print(consume(source))}`
	if _, err := compileSource("cyclic_interface_impl.able", []byte(source)); err == nil {
		t.Fatal("accepted unanchored implementation cycle")
	} else if !strings.Contains(err.Error(), "does not match") {
		t.Log(err)
	}
}

func TestInterfaceTargetChecksConcreteArgumentConstraints(t *testing.T) {
	source := `interface Read T for Self {fn read(self:Self)->T}
interface Name for Self {fn name(self:Self)->String}
interface View for Self {fn text(self:Self)->String}
struct Box T {value:T}
struct Named {text:String}
impl Name for Named {fn name(self:Self)->String {self.text}}
impl Read T for Box T {fn read(self:Self)->T {self.value}}
impl View for Read T where T:Name {fn text(self:Self)->String {self.read().name()}}
fn require_view(value:View)->String {value.text()}
fn main() {plain:Read i32:=Box i32 {value:7};print(plain.read());source:Read Named:=Box Named {value:Named {text:"named"}};view:View:=source;print(view.text())}`
	if got := runJar(t, graalJava(t), compileJar(t, "constrained_composition.able", source)); got != "7\nnamed\n" {
		t.Fatalf("conditional composition: %q", got)
	}
	source = strings.Replace(source, "print(plain.read())", "print(require_view(plain))", 1)
	if _, err := compileSource("missing_composition_constraint.able", []byte(source)); err == nil {
		t.Fatal("ignored missing concrete argument constraint")
	}
}
