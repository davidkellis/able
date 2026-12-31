package graal

import (
	"strings"
	"testing"
)

func TestCompletionAPIsReturnActualVoid(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"definition", `fn install()->!void{p:=dyn.def_package("completion.def")!;p.def("fn answer()->i32{7}")!;print("continued");void};fn main()->void{install() or{e=>raise e};p:=dyn.package("completion.def") or{e=>raise e};print(p.def("fn answer()->i32{9}")==void);p.def("fn other()->i32{11}") or{raise "wrong handler"};print("skipped");print(p.def("fn broken(") match{case e:ParseError=>e.is_incomplete,case _=>false});print(dyn.eval("nil") match{case nil=>true,case _=>false})}`, "continued\ntrue\nskipped\ntrue\ntrue\n"},
		{"array", `fn set_one(a:Array ?i32)->!void{a.set(0,nil)!;print("continued");void};fn main()->void{a:Array ?i32:=[7];set_one(a) or{e=>raise e};print(a.set(0,nil)==void);a.set(0,nil) or{raise "wrong handler"};b:=[true];print(b.set(0,false)==void);print(b.get(0) or{true});a.set(99,nil) or{e=>print(e match{case i:IndexError=>i.index,case _=>0})};print((a[0]=nil) match{case nil=>true,case _=>false});a.set(99,nil);print("returned failure ignored")}`, "continued\ntrue\ntrue\nfalse\n99\ntrue\nreturned failure ignored\n"},
		{"error_element", `struct Fault{code:i32}
impl Error for Fault{
 fn message(self:Self)->String{"fault"}
 fn cause(self:Self)->?Error{nil}
}
fn pass(e:Error)->!void{
 e!
 void
}
fn main()->void{
 fault:=Fault{code:7}
 a:Array Error:=[fault]
 print(a.set(0,fault)==void)
 r:=pass(fault)
 fault.code=9
 print(r match{case e:Fault=>e.code,case _=>0})
 print((a[0]=fault) match{case e:Fault=>e.code,case _=>0})
 print(a.get(0) match{case e:Fault=>e.code,case _=>0})
}`, "true\n9\n9\n9\n"},
		{"union_aliases", `type Completion=!void;type Explicit=Error|void;fn first()->Completion{void};fn second()->Explicit{first()!;void};fn third()->!void{second()!;void};fn nil_result()->!nil{nil};fn nil_alias()->Error|nil{nil_result()!;raise "wrong"};fn flag()->!bool{false!};fn main()->void{third() or{raise "wrong"};print("continued");print(nil_alias() match{case nil=>true,case _=>false});print(flag() or{true});print(false or{true});print((void or{raise "wrong"})==void)}`, "continued\ntrue\nfalse\nfalse\ntrue\n"},
		{"future_set", `fn main()->void{
 a:=[7]
 good:=spawn a.set(0,9)
 good.value() or{e=>raise e}
 print(good.value()==void)
 bad:=spawn a.set(99,7)
 bad.value() or{e=>print(e match{case i:IndexError=>i.index,case _=>0})}
 print(bad.status() match{case Resolved{}=>true,case _=>false})
}`, "true\n99\ntrue\n"},
		{"future", `fn done()->!void{void};fn main()->void{f:=spawn done();handle:Future (!void):=f;print((handle.value() or{raise "future"})==void);n:=spawn do{nil};saved:Future nil:=n;print(saved.value() match{case nil=>true,case _=>false})}`, "true\ntrue\n"},
	})
}

func TestCompletionPropagationRejectsVoidOnlyContracts(t *testing.T) {
	for _, source := range []string{
		`fn done()->!void{void};fn main()->void{done()!}`,
		`fn done()->!void{void};fn wrong()->void{done()!};fn main(){}`,
		`fn nil_result()->!nil{nil};fn wrong()->!void{nil_result()!;void};fn main(){}`,
		`type Maybe=nil|Error|i32;fn read()->Maybe{nil};fn wrong()->Error|void{read()!;void};fn main(){}`,
	} {
		if _, err := compileSource("completion_contract.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid completion contract accepted: %v", err)
		}
	}
	// A bare return completes a function that returns void or an error (§7.3).
	for _, source := range []string{
		`fn done()->!void{return};fn main(){}`,
		`fn done()->Error|void{return};fn main(){}`,
	} {
		if _, err := compileSource("completion_contract.able", []byte(source)); err != nil {
			t.Fatalf("bare return rejected: %v", err)
		}
	}
}

func TestCompletionVoidHostBoundaries(t *testing.T) {
	source := `extern java fn optional_unit(value:bool)->?void{return value?HostSupport.Unit.VALUE:null;}
extern java fn complete(value:bool)->!void{if(!value)throw host_error("completion failed");}
fn install()->!void{complete(true)!;void}
fn main()->void{
 install() or{e=>raise e}
 print(complete(true)==void)
 print(optional_unit(false)==nil)
 complete(false) or{e=>print(e.message())}
 f:=spawn complete(true)
 print((f.value() or{e=>raise e})==void)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "completion_host.able", source)); got != "true\ntrue\ncompletion failed\ntrue\n" {
		t.Fatalf("host completion: %q", got)
	}
}

func TestCompletionVoidSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/11_05_completion_void/main.able", "defined\ntrue\ntrue\nupdated\ntrue\ntrue\nfalse\n99\ntrue\ntrue\n9\n9\ntrue\nfalse\ntrue\n99\ntrue\ntrue\ntrue\nreturned failure ignored\n")
}
