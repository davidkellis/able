package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDynamicNamespaceParserRouting(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`fn main(){}`, "routes.parent"},
		{`## package Bogus;
fn text()->String{"package Fake;"}`, "routes.parent"},
		{`package Child;fn value()->i32{7}`, "routes.parent.Child"},
	} {
		t.Run(tc.want+tc.source[:2], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "unit.able")
			if err := os.WriteFile(path, []byte(tc.source), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := dynamicPackageRoute(path, "routes.parent")
			if err != nil || got != tc.want {
				t.Fatalf("route %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestDynamicNamespaceStateAndRouting(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn install()->!void{
 p:=dyn.def_package("routes.parent")!
 p.def("fn value()->i32{3}")!
 p.def("package Child;count:i32:=0;fn value()->i32{7};fn next()->i32{count+=1;count}")!
 child:=dyn.package("routes.parent.Child")!
 print(child.eval("value()"))
 child.def("fn more()->i32{value()+2}")!
 p.def("package Child;fn value()->i32{11}")!
 child.def("fn extra()->i32{value()+4}")!
 p.def("package Sibling;fn value()->i32{23}")!
 nested:=dyn.package("routes.parent.Child")!;nested.def("package Leaf;fn value()->i32{17}")!
 print(p.def("package Child;fn value()->i32{99};fn broken(") match{case _:ParseError=>true,case _=>false})
 print(p.def("package Missing;fn broken(") match{case _:ParseError=>true,case _=>false})
 print(dyn.package("routes.parent.Missing") match{case _:Error=>true,case _=>false})
 print(p.eval("package Child;next()"))
 void
}
fn main()->void{
 install() or{e=>raise e}
 dynimport routes.parent.{value}
 dynimport routes.parent.Child.{value::child_value,next,more,extra}
 dynimport routes.parent.Sibling.{value::sibling}
 dynimport routes.parent.Child.Leaf.{value::shared}
 print(value());print(child_value());print(more());print(extra());print(next());print(sibling());print(shared())
}`
	want := "7\ntrue\ntrue\ntrue\n1\n3\n11\n13\n15\n2\n23\n17\n"
	if got := runJar(t, graalJava(t), compileJar(t, "routing.able", source)); got != want {
		t.Fatalf("routes: got %q, want %q", got, want)
	}
}

func TestDynamicNamespaceSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/06_10_dynamic_package_routes/main.able", "7\ntrue\ntrue\ntrue\n1\n3\n11\n13\n15\n2\n23\n17\n")
}

func TestDynamicNamespaceRetainedStatefulFunctions(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"initializers_and_private_nominals", `fn main(){
 p:=dyn.def_package("routing.state")!
 p.def("package Child;struct Box{value:i32};saved:=Box{value:7};private fn helper()->Box{saved};fn read()->i32{saved.value}")!
 p.def("package Child;fresh:Box:=helper();fn next()->i32{fresh.value+=1;fresh.value}")!
 child:=dyn.package("routing.state.Child")!
 print(child.eval("next()"))
 child.def("fn later()->i32{item:Box:=helper();item.value+=1;item.value}")!
 dynimport routing.state.Child.{read,later}
 print(later());print(read())
 print(do{dynimport routing.state.Child.{helper};helper();false}rescue{case _:Error=>true})
}`, "8\n9\n9\ntrue\n"},
		{"source_tokens", `fn main(){
 p:=dyn.def_package("routing.tokens")!
 p.def("## package Wrong;\nfn text()->String{\"package Fake;\"}")!
 p.def("## leading\npackage Child;fn text()->String{\"child\"}")!
 dynimport routing.tokens.{text}
 dynimport routing.tokens.Child.{text::child}
 print(text());print(child())
 print(dyn.package("routing.tokens.Wrong") match{case _:Error=>true,case _=>false})
}`, "package Fake;\nchild\ntrue\n"},
		{"concurrent_namespaces", `fn define(source:String)->!void{p:=dyn.package("routing.concurrent")!;p.def(source)!;void}
fn main(){
 p:=dyn.def_package("routing.concurrent")!
 first:=spawn define("package Left;state:i32:=7;fn value()->i32{state}")
 second:=spawn define("package Right;state:i32:=11;fn value()->i32{state}")
 first.value() or{e=>raise e};second.value() or{e=>raise e}
 p.def("package Left;fn value()->i32{state+2}")!
 dynimport routing.concurrent.Left.{value::left}
 dynimport routing.concurrent.Right.{value::right}
 print(left());print(right())
}`, "9\n11\n"},
	})
}

func TestDynamicInitializerErrorsKeepPayloadAndIdentity(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/06_10_dynamic_initializer_errors/main.able", "77\n79\ntrue\n79\n")
}
