package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDynamicConsumerInstantiatesCapturedGenericDefault(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := interfaceScopeProgram(t, true, `import views.defs.{Lens}
dynimport views.a.{make::make_a}
dynimport views.b.{make::make_b}
fn main(){
 a:Lens=make_a();b:Lens:=make_b()
 print(a.render());print(b.render());print(a.copy().label(1_i64));print(b.copy().label(false))
}`)
	runImplementationEntry(t, entry, "a:kept\nb:kept\na:kept\nb:kept\n")
}

func TestDynamicConsumerInstantiatesCapturedGenericOverride(t *testing.T) {
	entry := sourcePackageEntry(t, `import sourced.defs.{Lens,Item}
dynimport sourced.api.{make,cell}
fn main(){
 a:Lens:=make();original:Item:=cell();original.text="changed"
 print(a.label(1_i64));print(a.label(false));print(a.copy().label("text"))
 p:=dyn.package("sourced.api")!
 p.def("import sourced.defs.{Lens,Item};fn make()->Lens {Item {text:\"new\"}}")!
 b:Lens:=make();print(b.label(2_i64));print(a.label(3_i64));print(original.text)
}`, map[string]string{
		"defs.able": `package defs
interface Lens {fn render(self:Self)->String;fn copy(self:Self)->Self {self};fn label<U>(self:Self,value:U)->String {"wrong-default"}}
struct Item {text:String}`,
		"api.able": `package api
import sourced.defs.{Lens,Item}
private impl Lens for Item {
 fn render(self:Self)->String {"private:"+self.text}
 fn label<U>(self:Self,value:U)->String {self.text=self.text+"!";self.render()}
}

original:=Item {text:"old"}
fn make()->Lens {original}
fn cell()->Item {original}`,
	})
	runImplementationEntry(t, entry, "private:changed!\nprivate:changed!!\nprivate:changed!!!\nprivate:new!\nprivate:changed!!!!\nchanged!!!!\n")
}

func TestDynamicConsumerInstantiatesBoundInterfaceGenericResults(t *testing.T) {
	entry := sourcePackageEntry(t, `import sourced.defs.{Lens}
dynimport sourced.api.{make}
fn main(){
 a:Lens String:=make()
 print(a.echo(13_i32));print(a.echo(17_i64));print(a.echo(false));print(a.echo("value"))
 print(a.render());print(a.copy().echo("copy"))
}`, map[string]string{
		"defs.able": `package defs
interface Lens T {fn render(self:Self)->T;fn copy(self:Self)->Self {self};fn echo<U>(self:Self,value:U)->U {value}}`,
		"api.able": `package api
import sourced.defs.{Lens}
struct Item {text:String}
private impl Lens String for Item {fn render(self:Self)->String {self.text}}
fn make()->Lens String {Item {text:"kept"}}`,
	})
	runImplementationEntry(t, entry, "13\n17\nfalse\nvalue\nkept\ncopy\n")
}

func TestInterfaceDemandVersionIsChecked(t *testing.T) {
	path := filepath.Join(t.TempDir(), "demands.json")
	if err := os.WriteFile(path, []byte(`{"version":2,"methods":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readInterfaceDemands(path); err == nil {
		t.Fatal("accepted unsupported interface demand protocol")
	}
}
