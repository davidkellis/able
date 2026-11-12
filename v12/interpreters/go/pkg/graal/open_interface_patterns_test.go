package graal

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenInterfacePatterns(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, body, want string }{
		{"nominal", `cell:=Cell {value:7_i64};__able_channel_send(h,cell)
__able_channel_receive(h) match {case view:Reader=>{cell.value=9_i64;print(view.copy().default_read())},case _=>print("missing")}`, "9\n"},
		{"captured", `cell:=Cell {value:7_i64};original:Reader:=cell;__able_channel_send(h,original)
__able_channel_receive(h) match {case view:Reader=>{cell.value=11_i64;print(view.default_read());print(view.copy().read())},case _=>print("missing")}`, "11\n11\n"},
		{"primitive", `__able_channel_send(h,true)
__able_channel_receive(h) match {case view:Flag=>print(view.flag()),case _=>print("missing")}`, "true\n"},
		{"nonconforming", `__able_channel_send(h,"next")
__able_channel_receive(h) match {case _:Reader=>print("wrong"),case text:String=>print(text),case _=>print("missing")}`, "next\n"},
		{"nullable", `__able_channel_send(h,nil)
__able_channel_receive(h) match {case view:?Reader=>print(view==nil),case _=>print("missing")}
__able_channel_send(h,Cell {value:13_i64})
__able_channel_receive(h) match {case view:?Reader=>print(view!.default_read()),case _=>print("missing")}`, "true\n13\n"},
		{"guard", `__able_channel_send(h,Cell {value:17_i64});result:=(view:Reader:=__able_channel_receive(h))
print(view.default_read());result match {case kept:Reader=>print(kept.read()),case _=>print("missing")}
__able_channel_send(h,false);failed:=(absent:Reader:=__able_channel_receive(h))
failed match {case _:Error=>print("mismatch"),case _=>print("wrong")}`, "17\n17\nmismatch\n"},
		{"projection", `fn project(input:i64)->Reader {__able_channel_receive(input)}
__able_channel_send(h,Cell {value:19_i64});print(project(h).default_read())
__able_channel_send(h,false);__able_channel_send(h,Cell {value:23_i64})
do {project(h);print("wrong")} rescue {case _:Error=>print("mismatch")}
print(project(h).copy().read())`, "19\nmismatch\n23\n"},
		{"nullable_projection", `fn project(input:i64)->?Reader {__able_channel_receive(input)}
__able_channel_send(h,nil);print(project(h)==nil)
__able_channel_send(h,Cell {value:29_i64});print(project(h)!.default_read())`, "true\n29\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", test.name, dynamic), func(t *testing.T) {
				body := dynamicInterfacePrelude + "\nfn run(){h:=__able_channel_new(2);" + test.body + ";__able_channel_close(h)}"
				source := body + "\nfn main(){run()}"
				if dynamic {
					source = fmt.Sprintf(`fn main(){p:=dyn.def_package("patterns.interfaces")!;p.def(%q)!;dynimport patterns.interfaces.{run};run()}`, body)
				}
				if got := runJar(t, graalJava(t), compileJar(t, "open_interface_pattern.able", source)); got != test.want {
					t.Fatalf("got %q, want %q", got, test.want)
				}
			})
		}
	}
}

func TestOpenInterfacePatternsKeepPrivateViews(t *testing.T) {
	entry := interfaceScopeProgram(t, true, `import views.a.{make::make_a}
import views.b.{make::make_b}
import views.defs.{Item,Lens}
fn main(){h:=__able_channel_new(1)
 __able_channel_send(h,make_a())
 __able_channel_receive(h) match {case view:Lens=>print(view.copy().render()),case _=>print("missing")}
 __able_channel_send(h,make_b())
 __able_channel_receive(h) match {case view:Lens=>print(view.label(1_i64)),case _=>print("missing")}
 __able_channel_send(h,Item {text:"hidden"})
 __able_channel_receive(h) match {case _:Lens=>print("wrong"),case _=>print("hidden")}
}`)
	runImplementationEntry(t, entry, "a:kept\nb:kept\nhidden\n")
}

func TestOpenInterfacePatternsUseForeignProofs(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := foreignInterfaceProgram(t, foreignReaderBody, `dynimport foreignproofs.runtime.{send,send_view,mutate}
h:=__able_channel_new(1);send(h)
__able_channel_receive(h) match {case view:Reader=>{mutate(31_i64);print(view.copy().default_read())},case _=>print("missing")}
send_view(h)
__able_channel_receive(h) match {case view:Reader=>print(view.read()),case _=>print("missing")}`)
	runImplementationEntry(t, entry, "31\n31\n")
}

func TestOpenInterfacePatternsSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	const realm = "9\n11\n11\ntrue\nnext\ntrue\n13\n17\n17\nmismatch\n19\n23\ntrue\n29\n"
	runImplementationEntry(t, "../../../../fixtures/exec/13_34_open_interface_patterns/main.able", realm+realm)
}

func TestOpenInterfaceProjectionKeepsConsumerScope(t *testing.T) {
	entry := interfaceScopeProgram(t, true, `import views.a.{project::project_a}
import views.b.{project::project_b}
import views.defs.{Item}
fn main(){h:=__able_channel_new(1)
 __able_channel_send(h,Item {text:"first"});print(project_a(h).render())
 __able_channel_send(h,Item {text:"second"});print(project_b(h).render())
}`)
	for _, name := range []string{"a", "b"} {
		path := filepath.Join(filepath.Dir(entry), name+".able")
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		source = append(source, []byte("\nfn project(input:i64)->Lens {__able_channel_receive(input)}\n")...)
		if err := os.WriteFile(path, source, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	runImplementationEntry(t, entry, "a:first\nb:second\n")
}

func TestOpenInterfacePatternsPropagateAmbiguity(t *testing.T) {
	entry := interfaceScopeProgram(t, false, `import views.a.{make::make_a}
import views.b.{make::make_b}
import views.defs.{Item,Lens}
fn main(){h:=__able_channel_new(1);__able_channel_send(h,Item {text:"ambiguous"})
 do {__able_channel_receive(h) match {case _:Lens=>print("wrong"),case _=>print("swallowed")}}
 rescue {case _:Error=>print("ambiguous")}
}`)
	runImplementationEntry(t, entry, "ambiguous\n")
}
