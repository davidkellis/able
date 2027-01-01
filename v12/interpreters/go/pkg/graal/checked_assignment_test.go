package graal

import (
	"strconv"
	"testing"
)

func checkedAssignmentProgram(name, body string) string {
	path := "checked.assignment." + name
	return `fn install()->!void{p:=dyn.def_package(` + strconv.Quote(path) + `)!;p.def(` + strconv.Quote(body) + `)!;void}
fn main()->void{install() or{err=>raise err};dynimport ` + path + `.{run};run()}`
}

func TestCheckedAssignmentSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_checked_assignment_failures/main.able", "field\n7\ncaptured\n11\nglobal\n17\nparameter\n19\n13\n23\n29\nraised\n31\n23\n")
}

func TestCheckedFieldAssignmentResults(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"mismatch", `struct Box{value:i64};fn run()->void{
 box:=Box{value:7_i64};alias:=box
 do{box.value="wrong"} rescue{case err:Error=>print(err.message())}
 print(alias.value);print(box.value=13_i32);print(alias.value)
}`, "Typed pattern mismatch in assignment: expected i64, got String\n7\n13\n13\n"},
		{"context", `struct Box{items:Array i64,callback:i64->i64};fn run()->void{
 box:=Box{items:[7_i64],callback:fn(n:i64)->i64{n}}
 box.items=[];box.callback=fn(n){n+1_i64}
 print(box.items.length);print(box.callback(7_i64))
}`, "0\n8\n"},
		{"numeric", `struct Box{value:u8};fn run()->void{
 box:=Box{value:7_u8}
 print(box.value=255)
 do{box.value=256} rescue{case _:MatchError=>print("range")}
 do{box.value=7_i32} rescue{case _:MatchError=>print("narrow")}
 print(box.value)
}`, "255\nrange\nnarrow\n255\n"},
		{"prefix", `struct Box{value:i64}
 fn event(n:i64)->i64{print(n);n}
 fn add(a:i64,b:i64,c:i64)->i64{a+b+c}
 fn run()->void{
 box:=Box{value:7_i64}
 print(add(event(1_i64),(box.value="wrong") rescue{case _:MatchError=>event(2_i64)},event(3_i64)))
 values:=[event(4_i64),(box.value=false) rescue{case _:MatchError=>event(5_i64)},event(6_i64)]
 print(values[1] or{err=>raise err});print(box.value)
}`, "1\n2\n3\n6\n4\n5\n6\n5\n7\n"},
		{"generic_implicit", `struct Box T{value:T}
 methods Box T{fn reject(self:Self)->!T{#value="wrong"}}
 fn update(box:Box i64,value:i32|String)->void{
 do{box.value=value} rescue{case _:MatchError=>print("mismatch")}
 print(box.value)
 }
 fn run()->void{box:=Box{value:7_i64};update(box,"wrong");update(box,13_i32);do{box.reject() or{}} rescue{case _:MatchError=>print("implicit")};print(box.value)}`, "mismatch\n7\n13\nimplicit\n13\n"},
		{"order", `struct Box{value:i64};box:=Box{value:7_i64}
 fn address()->Box{print("address");box}
 fn rhs()->i32|String{print("rhs");"wrong"}
 fn success()->i32|String{print("success");13_i32}
 fn run()->void{
 (address().value=rhs()) rescue{case _:MatchError=>print("failed")}
 print(address().value=success());print(box.value)
 }`, "rhs\naddress\nfailed\nsuccess\naddress\n13\n13\n"},
		{"future", `struct Fault{code:i64}
 impl Error for Fault{fn message(self:Self)->String{"fault"};fn cause(self:Self)->?Error{nil}}
 struct Box{value:i64};box:=Box{value:7_i64};failure:=Fault{code:17_i64}
 fn address()->Box{print("address");box}
 fn worker()->i32{13_i32}
 fn bad()->i64{raise failure}
 fn run()->void{
 print(address().value=(spawn worker()).value()!!)
 do{(address().value=(spawn bad()).value()!!) or{err=>print("bad or")}}rescue{case fault:Fault=>{fault.code=19_i64;print(fault.message())}}
 print(failure.code);print(box.value)
 }`, "address\n13\nfault\n19\n13\n"},
		{"values", `struct Fault{code:i64}
 impl Error for Fault{fn message(self:Self)->String{"fault"};fn cause(self:Self)->?Error{nil}}
 struct Box{value:!void,flag:bool,optional:?i64}
 fn run()->void{
 box:=Box{value:void,flag:true,optional:7_i64};failure:=Fault{code:17_i64}
 print((box.value=failure) match{case _:Error=>true,case _=>false})
 failure.code=19_i64;print(box.value match{case e:Fault=>e.code,case _=>0_i64})
 print(box.flag=false);print((box.optional=nil)==nil)
 print((box.value=void)==void)
 }`, "true\n19\nfalse\ntrue\ntrue\n"},
		{"raised_rhs", `struct Fault
 impl Error for Fault{fn message(self:Self)->String{"fault"};fn cause(self:Self)->?Error{nil}}
 struct Box{value:i64};box:=Box{value:7_i64}
 fn address()->Box{print("bad address");box}
 fn run()->void{
 do{address().value=do{print("rhs");raise Fault}}rescue{case _:Fault=>print("raised")}
 print(box.value)
 }`, "rhs\nraised\n7\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := checkedAssignmentProgram(test.name, test.source)
			if got := runJar(t, graalJava(t), compileJar(t, "checked_assignment_"+test.name+".able", source)); got != test.want {
				t.Fatalf("checked assignment: %q, want %q", got, test.want)
			}
		})
	}
}

func TestCheckedBindingAssignmentResults(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"local", `fn run()->void{
 x:i64:=7_i64;read:=fn()->i64{x}
 do{x="wrong"} rescue{case _:Error=>print("mismatch")}
 print(read());print(x=13_i32);print(read())
 }`, "mismatch\n7\n13\n13\n"},
		{"captured", `type Number=i64
 fn run()->void{
 x:Number:=7_i64;read:=fn()->i64{x}
 update:=fn(){x="wrong"}
 update() rescue{case _:Error=>print("mismatch")};print(read())
 x=13_i32;print(read())
 }`, "mismatch\n7\n13\n"},
		{"parameter", `fn update(x:i64)->void{
 read:=fn()->i64{x}
 do{x="wrong"} rescue{case _:Error=>print("mismatch")}
 print(read());print(x=13_i32);print(read())
 }
 fn run()->void{update(7_i64)}`, "mismatch\n7\n13\n13\n"},
		{"global", `x:i64:=7_i64
 fn read()->i64{x}
 fn run()->void{
 do{x="wrong"} rescue{case _:Error=>print("mismatch")}
 print(read());print(x=13_i32);print(read())
 }`, "mismatch\n7\n13\n13\n"},
		{"prefix", `fn event(x:i64)->i64{print(x);x}
 fn add(a:i64,b:i64,c:i64)->i64{a+b+c}
 fn run()->void{
 x:i64:=7_i64
 print(add(event(1_i64),(x="wrong") rescue{case _:Error=>event(2_i64)},event(3_i64)))
 print(x)
 }`, "1\n2\n3\n6\n7\n"},
		{"inferred", `fn run()->void{
 x:=7_i64;read:=fn(){x}
 x="changed";print(read())
 do{x:i64:=3_i64;do{x="wrong"} rescue{case _:Error=>print("inner")};print(x)}
 print(read())
 }`, "changed\ninner\n3\nchanged\n"},
		{"dynamic_declaration", `fn run()->void{
 p:=dyn.def_package("checked.binding.provider") or{err=>raise err}
 p.def("fn next()->String{\"wrong\"}") or{err=>raise err}
 dynimport checked.binding.provider.{next}
 (x:i64:=next()) rescue{case _:Error=>print(true)}
 print(x rescue{case _:Error=>-1_i64})
 x:i64=13_i32;print(x)
 }`, "true\n-1\n13\n"},
		{"callable", `fn run()->void{
 callback:i64->i64:=fn(n:i64)->i64{n}
 do{callback="wrong"} rescue{case _:Error=>print("callable")}
 print(callback(7_i64))
 callback=fn(n){n+1_i64};print(callback(7_i64))
 }`, "callable\n7\n8\n"},
		{"array", `fn run()->void{
 items:Array i64:=[7_i64]
 do{items="wrong"} rescue{case _:Error=>print("array")}
 print(items[0] or{err=>raise err})
 items=[];print(items.length)
 }`, "array\n7\n0\n"},
		{"completion", `fn run()->void{
 p:=dyn.def_package("checked.completion.provider") or{err=>raise err}
 p.def("struct Fault{code:i64};impl Error for Fault{fn message(self:Self)->String{\"fault\"};fn cause(self:Self)->?Error{nil}};failure:=Fault{code:17_i64};fn problem()->Fault{failure};fn touch(error:Error)->void{error match{case fault:Fault=>{fault.code=19_i64},case _=>{}}};fn inspect()->i64{failure.code};fn value()->void{void}") or{err=>raise err}
 dynimport checked.completion.provider.{problem,touch,inspect,value}
 completion:!void:=value()
 print(completion==void)
 assigned:=(completion=problem())
 assigned or{err=>do{touch(err);void}}
 print(inspect());print(completion match{case _:Error=>true,case _=>false})
 completion=value();print(completion==void)
 }`, "true\n19\ntrue\ntrue\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := checkedAssignmentProgram("binding_"+test.name, test.source)
			if got := runJar(t, graalJava(t), compileJar(t, "checked_binding_"+test.name+".able", source)); got != test.want {
				t.Fatalf("checked binding: %q, want %q", got, test.want)
			}
		})
	}
}
