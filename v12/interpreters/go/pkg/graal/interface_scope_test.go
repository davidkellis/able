package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func interfaceScopeProgram(t *testing.T, private bool, main string) string {
	t.Helper()
	visibility := ""
	if private {
		visibility = "private "
	}
	files := map[string]string{
		"package.yml": "name: views\n",
		"main.able":   "package main\n" + main,
		"defs.able": `package defs
interface Lens for T {
  fn copy(self:Self)->Self {self}
  fn render(self:Self)->String
  fn label<U>(self:Self,value:U)->String {self.render()}
}
struct Item {text:String}
interface Relay for T {fn relay<U:Lens>(self:Self,value:U)->String {value.render()}}
impl Relay for i64 {}`,
		"helpers.able": `package helpers
import views.defs.{Lens}
fn render<T:Lens>(value:T)->String {value.render()}
fn copy_render<T:Lens>(value:T)->String {value.copy().render()}`,
	}
	for _, name := range []string{"a", "b"} {
		files[name+".able"] = "package " + name + "\n" + `import views.defs.{Item,Lens,Relay}
import views.helpers.{render,copy_render}
` + visibility + `impl Lens for Item {fn render(self:Self)->String {"` + name + `:"+self.text}}
fn make()->Lens {Item {text:"kept"}}
fn generic_label()->String {render(Item {text:"generic"})}
fn generic_copy()->String {copy_render(Item {text:"copied"})}
fn generic_method()->String {1_i64.relay(Item {text:"method"})}`
	}
	root := t.TempDir()
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(root, "main.able")
}

func TestPrivateInterfaceDictionariesSurvivePackageAndSelfBoundaries(t *testing.T) {
	entry := interfaceScopeProgram(t, true, `import views.a.{make::make_a}
import views.b.{make::make_b}
import views.a.{generic_label::label_a,generic_copy::copy_a}
import views.b.{generic_label::label_b,generic_copy::copy_b}
import views.a.{generic_method::method_a}
import views.b.{generic_method::method_b}
fn main() {
 a:=make_a();b:=make_b()
 print(a.render());print(b.render())
 print(a.copy().render());print(b.copy().render())
 print(a.label(1_i64));print(b.label(false))
 print(label_a());print(label_b());print(copy_a());print(copy_b())
 print(method_a());print(method_b())
}`)
	jar, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "views.jar")
	if err := os.WriteFile(path, jar, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "a:kept\nb:kept\na:kept\nb:kept\na:kept\nb:kept\na:generic\nb:generic\na:copied\nb:copied\na:method\nb:method\n" {
		t.Fatalf("captured package dictionaries: %q", got)
	}
}

func TestConstrainedGenericAcceptsCapturedInterfaceValue(t *testing.T) {
	source := `interface Name for T {fn name(self:Self)->String}
struct Item {}
impl Name for Item {fn name(self:Self)->String {"captured"}}
fn render<T:Name>(value:T)->String {value.name()}
fn main() {value:Name:=Item {};print(render(value))}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_existential.able", source)); got != "captured\n" {
		t.Fatalf("constrained existential: %q", got)
	}
}

func TestPrivateInterfaceImplementationDoesNotLeakToConsumer(t *testing.T) {
	entry := interfaceScopeProgram(t, true, `import views.a.{make}
import views.defs.{Item,Lens}
fn main() {
 result:=(value:Lens:=Item {text:"hidden"})
 print(!result)
 value.render() rescue {case _:Error=>print("unbound")}
}`)
	jar, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "private_view_assertion.jar")
	if err := os.WriteFile(path, jar, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "true\nunbound\n" {
		t.Fatalf("consumer captured another package's private implementation: %q", got)
	}
	if err := os.WriteFile(entry, []byte(`package main
import views.a.{make}
import views.defs.{Item,Lens}
fn consume(value:Lens)->String {value.render()}
fn main() {print(consume(Item {text:"hidden"}))}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := compileFile(entry); err == nil {
		t.Fatal("consumer passed a private implementation across a typed call")
	}
}

func TestConflictingImportedInterfaceDictionariesRejectUpcast(t *testing.T) {
	entry := interfaceScopeProgram(t, false, `import views.a.{make::make_a}
import views.b.{make::make_b}
import views.defs.{Item,Lens}
fn main() {value:Lens:=Item {text:"ambiguous"}}`)
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("conflicting imported dictionaries: %v", err)
	}
}
