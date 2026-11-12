package graal

import (
	"fmt"
	"strings"
	"testing"
)

func TestDynamicInterfaceAdapters(t *testing.T) {
	for _, test := range []struct{ name, body, want string }{
		{"conformance", `view:=dyn.as_interface(Cell {value:7_i64},Reader);print(view match {case v:Reader=>v.read(),case nil=>-1_i64});print(dyn.as_interface(3_i64,Reader)==nil)`, "7\ntrue\n"},
		{"identity", `cell:=Cell {value:7_i64};view:=dyn.as_interface(cell,Reader)!;cell.value=9_i64;print(view.read());print(view.copy().read())`, "9\n9\n"},
		{"captured_view", `original:Reader:=Cell {value:7_i64};view:=dyn.as_interface(original,Reader)!;print(view.read());print(view.copy().read());print(view.default_read())`, "7\n7\n7\n"},
		{"union", `for value in [true,false] {item:=if value {Cell {value:7_i64}} else {3_i64};view:=dyn.as_interface(item,Reader);print(view match {case v:Reader=>v.read(),case nil=>-1_i64})}`, "7\n-1\n"},
		{"nullable", `for present in [true,false] {item:?Cell:=if present {Cell {value:7_i64}} else {nil};view:=dyn.as_interface(item,Reader);print(view match {case v:Reader=>v.read(),case nil=>-1_i64})}`, "7\n-1\n"},
		{"primitive", `print(dyn.as_interface(true,Flag)!.flag());print(dyn.as_interface(1_i64,Flag)==nil)`, "true\ntrue\n"},
		{"definition_binding", `Lens:=Reader;print(dyn.as_interface(Cell {value:7_i64},Lens)!.read())`, "7\n"},
		{"receiver_once", `cell:=Cell {value:0_i64};view:=dyn.as_interface(do {cell.value+=1_i64;cell},Reader)!;print(view.read());print(cell.value)`, "1\n1\n"},
		{"result", `for present in [true,false] {item:!Cell:=if present {Cell {value:7_i64}} else {DivisionByZeroError {}};print(dyn.as_interface(item,Reader) match {case v:Reader=>v.read(),case nil=>-1_i64})}`, "7\n-1\n"},
		{"different_view", `first:Reader:=Cell {value:7_i64};second:=dyn.as_interface(first,Other)!;print(second.other());print(dyn.as_interface(first,Flag)==nil)`, "7\ntrue\n"},
		{"erased_nominal", `h:=__able_channel_new(1);cell:=Cell {value:7_i64};__able_channel_send(h,cell);view:=dyn.as_interface(__able_channel_receive(h),Reader)!;cell.value=9_i64;print(view.copy().read());__able_channel_send(h,3_i64);print(dyn.as_interface(__able_channel_receive(h),Reader)==nil)`, "9\ntrue\n"},
		{"erased_captured", `h:=__able_channel_new(1);original:Reader:=Cell {value:7_i64};__able_channel_send(h,original);print(dyn.as_interface(__able_channel_receive(h),Reader)!.default_read())`, "7\n"},
		{"erased_primitive", `h:=__able_channel_new(1);__able_channel_send(h,true);print(dyn.as_interface(__able_channel_receive(h),Flag)!.flag());__able_channel_close(h);print(dyn.as_interface(__able_channel_receive(h),Flag)==nil)`, "true\ntrue\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := dynamicInterfacePrelude + "\nfn main(){" + test.body + "}"
			if got := runJar(t, graalJava(t), compileJar(t, test.name+".able", source)); got != test.want {
				t.Fatalf("stdout=%q want=%q", got, test.want)
			}
		})
	}
}

const dynamicInterfacePrelude = `interface Reader {fn read(self:Self)->i64;fn copy(self:Self)->Self {self};fn default_read(self:Self)->i64 {self.read()}}
struct Cell {value:i64}
impl Reader for Cell {fn read(self:Self)->i64 {self.value}}
interface Flag {fn flag(self:Self)->bool}
impl Flag for bool {fn flag(self:Self)->bool {self}}
interface Other {fn other(self:Self)->i64}
impl Other for Cell {fn other(self:Self)->i64 {self.value}}`

func TestDynamicInterfaceAdapterInRuntimeDefinedSource(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := dynamicInterfacePrelude + `
fn run()->i64 {h:=__able_channel_new(1);cell:=Cell {value:7_i64};__able_channel_send(h,cell);view:=dyn.as_interface(__able_channel_receive(h),Reader) or {raise "missing Reader"};cell.value=9_i64;print(dyn.as_interface(false,Reader)==nil);view.copy().default_read()}`
	source := fmt.Sprintf(`fn main(){p:=dyn.def_package("adapters.local")!;p.def(%q)!;dynimport adapters.local.{run};print(run())}`, body)
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_adapter.able", source)); got != "true\n9\n" {
		t.Fatalf("runtime-defined adapter: %q", got)
	}
}

func TestDynamicInterfaceAdapterRejectsNonInterfaceTarget(t *testing.T) {
	for _, target := range []string{"Cell", "7_i64"} {
		source := dynamicInterfacePrelude + "\nfn main(){dyn.as_interface(Cell {value:7_i64}," + target + ")}"
		if _, err := compileSource("invalid_adapter.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "interface definition") {
			t.Fatalf("target=%s diagnostic=%v", target, err)
		}
	}
}

func TestDynamicInterfaceAdaptersPreservePrivateDictionaries(t *testing.T) {
	entry := interfaceScopeProgram(t, true, `import views.a.{make::make_a}
import views.b.{make::make_b}
import views.defs.{Item,Lens}
fn main(){
 a:=dyn.as_interface(make_a(),Lens)!
 b:=dyn.as_interface(make_b(),Lens)!
 print(a.render());print(b.render());print(a.copy().render());print(b.label(1_i64))
 print(dyn.as_interface(Item {text:"hidden"},Lens)==nil)
 h:=__able_channel_new(1);__able_channel_send(h,a)
 print(dyn.as_interface(__able_channel_receive(h),Lens)!.render())
}`)
	runImplementationEntry(t, entry, "a:kept\nb:kept\na:kept\nb:kept\ntrue\na:kept\n")
}

func TestDynamicInterfaceAdaptersRaiseUnknownAmbiguity(t *testing.T) {
	entry := interfaceScopeProgram(t, false, `import views.a.{make::make_a}
import views.b.{make::make_b}
import views.defs.{Item,Lens}
fn main(){h:=__able_channel_new(1);__able_channel_send(h,Item {text:"ambiguous"})
 do {dyn.as_interface(__able_channel_receive(h),Lens);print("wrong")} rescue {case err:Error=>print("ambiguous")}
}`)
	runImplementationEntry(t, entry, "ambiguous\n")
}

func TestDynamicInterfaceAdapterGenericWitness(t *testing.T) {
	source := `interface Read R {fn read(self:Self)->R}
struct Cell {value:i64}
impl Read i64 for Cell {fn read(self:Self)->i64 {self.value}}
fn adapt<I,T>(value:T)->?I {dyn.as_interface(value,I)}
fn main(){print(adapt<Read i64,Cell>(Cell {value:7_i64})!.read());print(adapt<Read i64,bool>(false)==nil)}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_adapter.able", source)); got != "7\ntrue\n" {
		t.Fatalf("generic witness: %q", got)
	}
}

func TestDynamicInterfaceSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	runImplementationEntry(t, "../../../../fixtures/exec/13_28_dyn_interface_adapters/main.able", "7\n9\n9\ntrue\ntrue\ntrue\ntrue\n9\n7\n-1\n9\n9\ntrue\ntrue\n9\ntrue\ntrue\n11\n")
	runImplementationEntry(t, "../../../../fixtures/exec/13_29_dyn_interface_scopes/main.able", "a:kept\nb:kept\na:kept\nb:kept\ntrue\na:kept\nc\nd\nambiguous\na:argument\nb:argument\n")
}

func TestDynamicInterfaceAdaptersRejectKnownAmbiguity(t *testing.T) {
	entry := interfaceScopeProgram(t, false, `import views.a.{make::make_a}
import views.b.{make::make_b}
import views.defs.{Item,Lens}
fn main(){dyn.as_interface(Item {text:"ambiguous"},Lens)}`)
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("ambiguous adaptation: %v", err)
	}
}
