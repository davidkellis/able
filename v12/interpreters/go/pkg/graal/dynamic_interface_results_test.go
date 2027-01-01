package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDynamicInterfaceDeclarationRetainsProducerDictionary(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := interfaceScopeProgram(t, true, `import views.defs.{Lens}
dynimport views.a.{make::make_a}
dynimport views.b.{make::make_b}
fn main(){
 a:Lens=make_a();b:Lens:=make_b()
 print(a.render());print(b.render());print(a.copy().render());print(b.copy().render())
}`)
	// The producer has an additional instantiated generic slot. Its retained
	// dictionary must still adapt to the consumer's smaller interface carrier.
	for _, name := range []string{"a.able", "b.able"} {
		path := filepath.Join(filepath.Dir(entry), name)
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		source = append(source, []byte(`
fn preload_label()->String {make().label(1_i64)}`)...)
		if err := os.WriteFile(path, source, 0600); err != nil {
			t.Fatal(err)
		}
	}
	runImplementationEntry(t, entry, "a:kept\nb:kept\na:kept\nb:kept\n")
}

func TestDynamicInterfaceResultReplacementAndAlias(t *testing.T) {
	entry := sourcePackageEntry(t, `import sourced.defs.{Lens,Item}
dynimport sourced.api.{make,cell}
fn read()->String {value:Lens:=make();value.copy().render()}
fn main(){
 saved:Lens:=make();original:Item:=cell();original.text="changed"
 print(saved.render());print(read())
 p:=dyn.package("sourced.api")!
 p.def("fn make()->bool {false}")!
 print(read() rescue {case _:Error=>"mismatch"})
 print(saved.render())
 p.def("fn make()->Lens {Item {text:\"new\"}}")!
 print(read());print(saved.render())
}`, map[string]string{
		"defs.able": `package defs
interface Lens {fn render(self:Self)->String;fn copy(self:Self)->Self {self}}
struct Item {text:String}`,
		"api.able": `package api
import sourced.defs.{Lens,Item}
private impl Lens for Item {fn render(self:Self)->String {"private:"+self.text}}
original:=Item {text:"old"}
fn make()->Lens {original}
fn cell()->Item {original}`,
	})
	runImplementationEntry(t, entry, "private:changed\nprivate:changed\nmismatch\nprivate:changed\nprivate:new\nprivate:changed\n")
}

func TestDynamicInterfaceResultContextDoesNotReachArguments(t *testing.T) {
	entry := sourcePackageEntry(t, `import sourced.defs.{Read}
dynimport sourced.api.{make}
fn text()->String {print("argument");"text"}
fn main(){
 value:Read String:=make(text())
 print(value.read());print(value.copy().read())
}`, map[string]string{
		"defs.able": `package defs
interface Read T {fn read(self:Self)->T;fn copy(self:Self)->Self {self}}`,
		"api.able": `package api
import sourced.defs.{Read}
struct Box T {value:T}
private impl Read T for Box T {fn read(self:Self)->T {self.value}}
fn make(text:String,tag:?String)->Read String {print("body");Box {value:text}}`,
	})
	runImplementationEntry(t, entry, "argument\nbody\ntext\ntext\n")
}

func TestInterfaceDeclarationMismatchPreservesBindings(t *testing.T) {
	source := `interface Read {fn read(self:Self)->i64}
struct Item {value:i64};impl Read for Item {fn read(self:Self)->i64 {self.value}}
fn main(){
 view:Read:=Item {value:7_i64}
 print(!(view:Read=3_i64));print(view.read())
 print(!(fresh:Read:=3_i64));print(fresh.read() rescue {case _:Error=>19_i64})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "interface_mismatch.able", source)); got != "true\n7\ntrue\n19\n" {
		t.Fatalf("interface assertion changed bindings: %q", got)
	}
}

func TestDynamicInterfaceResultObservesMemoizedFutureLayers(t *testing.T) {
	entry := sourcePackageEntry(t, `import sourced.defs.{Read}
dynimport sourced.api.{make,nested,calls,blocked,release}
fn receive()->Read {make(false).value()!!}
fn main(){
 first:Read:=make(false).value()!!;print(first.read())
 task:Future Read:=make(false);second:Read:=task.value()!!;print(second.read())
 print(receive().read());last:Read:=nested().value()!!.value()!!;print(last.read());print(calls())
 pending:Future Read:=blocked();print("not joined");release();view:Read:=pending.value()!!;print(view.read())
 do {first=make(true).value()!!;print("wrong")} rescue {case _:Error=>print("failed")}
 print(first.read());print(calls())
}`, map[string]string{
		"defs.able": `package defs
interface Read {fn read(self:Self)->i64}`,
		"api.able": `package api
import sourced.defs.{Read}
struct Item {value:i64};private impl Read for Item {fn read(self:Self)->i64 {self.value}}
struct Stop;impl Error for Stop {fn message(self:Self)->String {"stop"};fn cause(self:Self)->?Error {nil}}
original:=Item {value:7_i64};count:=0_i64;gate:=__able_channel_new(0)
fn make(fail:bool)->Future Read {count+=1_i64;spawn {if fail {raise Stop};view:Read:=original;view}}
fn nested()->Future (Future Read) {spawn {task:Future Read:=make(false);task}}
fn calls()->i64 {count}
fn blocked()->Future Read {spawn {__able_channel_receive(gate);view:Read:=original;view}}
fn release()->void {__able_channel_send(gate,1_i64)}`,
	})
	runImplementationEntry(t, entry, "7\n7\n7\n7\n4\nnot joined\n7\nfailed\n7\n5\n")
}
