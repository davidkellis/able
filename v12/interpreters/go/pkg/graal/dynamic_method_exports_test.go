package graal

import (
	"strconv"
	"strings"
	"testing"
)

type dynamicMethodTest struct{ name, head, declaration, imports, body, want string }

const dynamicMethodBox = `struct Box{base:i64};methods Box{fn echo<T>(self:Self,v:T)->T{v};fn empty<T>(self:Self)->Array T{[]}};fn make()->Box{Box{base:11_i64}}`

func dynamicMethodSource(tc dynamicMethodTest) string {
	if tc.declaration == "" {
		tc.declaration = dynamicMethodBox
	}
	if tc.imports == "" {
		tc.imports = "make,echo,empty"
	}
	namespace := "dynamic.methods." + tc.name
	source := tc.head + `
fn main()->void{
 p:=dyn.def_package("$namespace")or{e=>raise e}
 p.def(` + strconv.Quote(tc.declaration) + `)or{e=>raise e}
 dynimport $namespace.{` + tc.imports + `}
 box:=make()
 ` + tc.body + `
}`
	return strings.ReplaceAll(source, "$namespace", namespace)
}

func runDynamicMethodTests(t *testing.T, cases []dynamicMethodTest) {
	t.Helper()
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, "dynamic_method_"+tc.name+".able", dynamicMethodSource(tc))); got != tc.want {
				t.Fatalf("method export: got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDynamicMethodExports(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{
		{"ordinary", "", "", "", `print(echo<i64>(box,7));print(box.echo<i64>(8));print(box?.echo<i64>(9));print(box.echo("text"))`, "7\n8\n9\ntext\n"},
		{"bound", "", "", "", `saved:=box.echo;print(saved<i64>(7));print(saved("text"));safe:=box?.echo;print(safe<bool>(false))`, "7\ntext\nfalse\n"},
		{"rename", "", "", "make,echo::renamed", `print(box.renamed<i64>(7));saved:=box.renamed;print(saved<i64>(8));do{print(box.echo<i64>(9))}rescue{case _:Error=>print("not imported")}`, "7\n8\nnot imported\n"},
		{"owner", "", `struct Box T{base:T};methods Box T{fn echo<U>(self:Self,v:U)->U{v};fn base(self:Self)->T{self.base}};fn make()->Box i64{Box{base:11_i64}}`, "make,echo,base", `print(box.echo<String>("text"));print(base(box));saved:=box.echo;print(saved<i64>(7))`, "text\n11\n7\n"},
		{"zero_body", "", `count:=0_i64;struct Box{base:i64};methods Box{fn echo<T>(self:Self)->i64{count+=1_i64;self.base}};fn read()->i64{count};fn make()->Box{Box{base:11_i64}}`, "make,echo,read", `saved:=box.echo;print(read());print(saved<i64>());print(read())`, "0\n11\n1\n"},
		{"nominal_result", "", "", "", `again:=box.echo(box);print(again.base);again.base=19_i64;print(box.base);print(again.echo<i64>(7))`, "11\n19\n7\n"},
		{"callable_result", "", "", "", `saved:=box.echo(fn(v:i64)->i64{v+1_i64});print(saved(7_i64))`, "8\n"},
		{"array_result", "", "", "", `input:=[7_i64];values:=box.echo(input);print(values[0]or{e=>raise e});values[0]=13_i64;print(input[0]or{e=>raise e})`, "7\n13\n"},
	})
}

func TestDynamicMethodExportOverloads(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{
		{"concrete", "", `struct Box{base:i64};methods Box{fn echo(self:Self,v:i64)->i64{v+self.base}};fn make()->Box{Box{base:11_i64}}`, "make,echo", `print(echo(box,7_i64));print(box.echo(7_i64));saved:=box.echo;task:=spawn saved(7_i64);print(task.value()or{e=>raise e})`, "18\n18\n18\n"},
		{"mixed", "", `struct Box{base:i64};methods Box{fn echo(self:Self,v:i64)->String{"method"}};fn echo<T>(box:Box,v:T)->String{"free"};fn make()->Box{Box{base:11_i64}}`, "make,echo", `print(box.echo(7_i64));print(box.echo("text"));saved:=box.echo;print(saved(7_i64));print(saved("text"))`, "method\nfree\nmethod\nfree\n"},
		{"mixed_reverse", "", `struct Box{base:i64};methods Box{fn echo<T>(self:Self,v:T)->String{"method"}};fn echo(box:Box,v:i64)->String{"free"};fn make()->Box{Box{base:11_i64}}`, "make,echo", `print(box.echo(7_i64));print(box.echo("text"));saved:=box.echo;print(saved(7_i64));print(saved("text"))`, "free\nmethod\nfree\nmethod\n"},
	})
}

func TestDynamicMethodTasks(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{
		{"spawn", "", "", "", `task:=spawn box.echo<i64>(7);print(task.value()or{e=>raise e});safe:=spawn box?.echo<bool>(false);print(safe.value()or{true});saved:=box.echo;bound:=spawn saved<String>("text");print(bound.value()or{e=>raise e})`, "7\nfalse\ntext\n"},
		{"factory", "", "", "", `task:Future(Array i64):=spawn box.empty<i64>();print((task.value()or{e=>raise e}).len());other:Future(Array String):=spawn box.empty();print((other.value()or{e=>raise e}).len());saved:=box.empty;bound:Future(Array i64):=spawn saved();print((bound.value()or{e=>raise e}).len())`, "0\n0\n0\n"},
		{"units", "", "", "", `saved:=box.echo;a:=spawn saved<void>(void);a.value()or{raise "wrong"};print("after");b:=spawn box.echo<nil>(nil);print(b.value()or{"missing"});print(b.status()match{case Resolved=>true,case _=>false})`, "after\nmissing\ntrue\n"},
		{"blocking", "", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(1);struct Box{base:i64};methods Box{fn echo<T>(self:Self,v:T)->i64{gate.receive();self.base}};fn release()->void{gate.send(1);void};fn make()->Box{Box{base:11_i64}}`, "make,echo,release", `saved:=box.echo;task:Future i64:=spawn saved<i64>(7);print("submitted");release();print(task.value()or{e=>raise e})`, "submitted\n11\n"},
		{"worker", "", `struct Box T{base:T};methods Box T{fn echo<U>(self:Self,selected:U,count:i64)->i64{total:=0_i64;index:=0_i64;while index < count{if selected{total=total.wrapping_add(index)};index+=1_i64};total}};fn make()->Box i64{Box{base:11_i64}}`, "make,echo", `saved:=box.echo;task:=spawn saved<bool>(true,100_i64);print(task.value()or{e=>raise e})`, "4950\n"},
	})
}

func TestDynamicMethodPreparation(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{
		{"once", "", "", "", `read:=fn(){print("receiver");box};task:=spawn read().echo<i64>(do{print("argument");7});print(task.value()or{e=>raise e})`, "receiver\nargument\n7\n"},
		{"argument_raise", "", "", "", `saved:=box.echo;do{task:=spawn saved<i64>(do{print("argument");raise "failure"});print("wrong")}rescue{case e:Error=>print(e.message())}`, "argument\nfailure\n"},
		{"conversion", "", `count:=0_i64;struct Box{base:i64};methods Box{fn echo<T>(self:Self,a:T,b:i64)->T{count+=1_i64;a}};fn read()->i64{count};fn make()->Box{Box{base:11_i64}}`, "make,echo,read", `saved:=box.echo;do{task:=spawn saved<i64>(do{print("left");"wrong"},do{print("right");7});print("wrong")}rescue{case _:Error=>print("caller")};print(read())`, "left\nright\ncaller\n0\n"},
		{"wide", "", "", "", `saved:=box.echo;task:=spawn saved<u128>(do{print("prefix");340282366920938463463374607431768211455});print(task.value()or{e=>raise e});print(saved<i64>(-7))`, "prefix\n340282366920938463463374607431768211455\n-7\n"},
	})
}

func TestDynamicMethodFieldsAndScope(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{
		{"field", "", `struct Box F{echo:F};methods Box F{fn echo<T>(self:Self,v:T)->String{"method"}};fn alternative(v:i64)->String{"field"};fn make(){Box{echo:alternative}}`, "make,echo", `print(box.echo(7_i64));saved:=box.echo;print(saved(7_i64));task:=spawn box.echo(7_i64);print(task.value()or{e=>raise e})`, "field\nfield\nfield\n"},
		{"noncallable", "", `struct Box{echo:i64};methods Box{fn echo<T>(self:Self,v:T)->String{"wrong method"}};fn make()->Box{Box{echo:11_i64}}`, "make,echo", `do{print(box.echo<i64>(7))}rescue{case _:Error=>print("not callable")}`, "not callable\n"},
		{"unimported", "", "", "make", `do{print(box.echo<i64>(7))}rescue{case _:Error=>print("not imported")}`, "not imported\n"},
		{"namespace", "", "", "make", `dynimport $namespace::ns;do{print(box.echo<i64>(7))}rescue{case _:Error=>print("not imported")};print(ns.echo<i64>(box,8))`, "not imported\n8\n"},
		{"private_overload", "", `struct Box{base:i64};methods Box{fn echo<T>(self:Self,v:T)->String{"public"};private fn echo<T>(self:Self,v:Array T)->String{"private"}};fn make()->Box{Box{base:11_i64}}`, "make,echo", `print(echo(box,[7_i64]));print(box.echo([7_i64]));saved:=box.echo;print(saved([7_i64]))`, "public\npublic\npublic\n"},
	})
}

func TestDynamicMethodReplacement(t *testing.T) {
	replacement := strconv.Quote(`methods Box{fn echo<T>(self:Self,v:T)->i64{107_i64}}`)
	runDynamicMethodTests(t, []dynamicMethodTest{
		{"static_generic", "", `struct Box{base:i64};fn echo<T>(box:Box,v:T)->T{v};fn make()->Box{Box{base:11_i64}}`, "make,echo", `saved:=box.echo;print(saved<i64>(7));p.def("methods Box{fn echo()->i64{99_i64}}")or{e=>raise e};print(saved<i64>(8));print(box.echo<i64>(9))`, "7\n8\n9\n"},
		{"static_native", "", `struct Box{base:i64};fn echo(box:Box,v:i64)->i64{v};fn make()->Box{Box{base:11_i64}}`, "make,echo", `saved:=box.echo;print(saved(7_i64));p.def("methods Box{fn echo()->i64{99_i64}}")or{e=>raise e};print(saved(8_i64));print(box.echo(9_i64))`, "7\n8\n9\n"},
		{"live", "", "", "", `saved:=box.echo;print(saved<i64>(7));p.def(` + replacement + `)or{e=>raise e};print(saved<i64>(7));print(box.echo<i64>(7))`, "7\n107\n107\n"},
		{"snapshot", "", "", "", `task:=spawn box.echo<i64>(do{p.def(` + replacement + `)or{e=>raise e};7});print(task.value()or{e=>raise e});print(box.echo<i64>(7))`, "7\n107\n"},
		{"bound_snapshot", "", "", "", `saved:=box.echo;task:=spawn saved<i64>(do{p.def(` + replacement + `)or{e=>raise e};7});print(task.value()or{e=>raise e});print(saved<i64>(7))`, "7\n107\n"},
		{"bound_receiver", "", `struct Box{base:i64};methods Box{fn echo<T>(self:Self,v:T)->i64{self.base}};fn make()->Box{Box{base:11_i64}}`, "make,echo", `saved:=box.echo;box.base=19_i64;print(saved<i64>(7));box=make();box.base=23_i64;print(saved<i64>(7));print(box.echo<i64>(7))`, "19\n19\n23\n"},
	})
}

func TestDynamicMethodResultBoundaries(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{
		{"raised", "", `struct Box{base:i64};methods Box{fn echo<T>(self:Self,v:T)->T{raise "body error"}};fn make()->Box{Box{base:11_i64}}`, "make,echo", `saved:=box.echo;do{print(saved<i64>(7)or{"wrong"})}rescue{case e:Error=>print(e.message())};task:=spawn saved<i64>(7);print("submitted");print(task.value()or{e=>e.message().contains("body error")})`, "body error\nsubmitted\ntrue\n"},
		{"wrong_result", "", `count:=0_i64;struct Box{base:i64};methods Box{fn echo<T>(self:Self,v:T)->String{count+=1_i64;"text"}};fn read()->i64{count};fn make()->Box{Box{base:11_i64}}`, "make,echo,read", `saved:=box.echo;task:Future i64:=spawn saved<i64>(7);print("submitted");print(task.value()or{"failed"});print(read());print(task.status()match{case Failed{error}=>true,case _=>false})`, "submitted\nfailed\n1\ntrue\n"},
		{"error_value", "", `struct Issue{code:i64};impl Error for Issue{fn message(self:Self)->String{"issue"};fn cause(self:Self)->?Error{nil}};problem:=Issue{code:47_i64};struct Box{base:i64};methods Box{fn echo<T>(self:Self,v:T)->Error{problem}};fn code(e:Error)->i64{e match{case Issue{code}=>code,case _=>0_i64}};fn make()->Box{Box{base:11_i64}}`, "make,echo,code", `saved:=box.echo;task:Future(!void):=spawn saved<i64>(7);print(task.value()or{e=>code(e)});print(task.status()match{case Resolved=>true,case _=>false})`, "47\ntrue\n"},
		{"nested_future", `import able.kernel.{Channel}`, "", "", `gate:Channel i32:=Channel.new(1);inner:Future i64:=spawn do{gate.receive();23_i64};saved:=box.echo;task:Future(Future i64):=spawn saved<Future i64>(inner);copy:Future i64:=task.value()or{e=>raise e};print("stored");gate.send(1);print(copy.value())`, "stored\n23\n"},
		{"safe_nil", "", "", "", `missing:=dyn.eval("nil")or{nil};task:=spawn missing?.echo<i64>(do{print("wrong");7});print(task.value()or{"skipped"});print(task.status()match{case Resolved=>true,case _=>false})`, "skipped\ntrue\n"},
	})
}

func TestDynamicMethodExportsSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_40_dynamic_method_exports/main.able", "7\ntext\nfalse\n9\nargument\n13\n0\n107\n107\n107\n109\n")
}

func TestDynamicBoundCallCache(t *testing.T) {
	replacement := strconv.Quote(`methods Box{fn echo<T>(self:Self,v:T)->i64{107_i64}}`)
	runDynamicMethodTests(t, []dynamicMethodTest{
		{"receiver_cache", "", `struct Box{base:i64};methods Box{fn echo<T>(self:Self,v:T)->i64{self.base}};fn make()->Box{Box{base:11_i64}}`, "make,echo", `current:=box;next:=21_i64;for unused in [true,false,true]{saved:=current.echo;print(saved<i64>(7));current=make();current.base=next;next+=10_i64}`, "11\n21\n31\n"},
		{"symbol_cache", "", `struct Box{base:i64};methods Box{fn echo<T>(self:Self,v:T)->i64{self.base};fn other<T>(self:Self,v:T)->i64{-self.base}};fn make()->Box{Box{base:11_i64}}`, "make,echo,other", `saved:=box.echo;for flag in [true,false,true]{saved=if flag{box.echo}else{box.other};print(saved<i64>(7))}`, "11\n-11\n11\n"},
		{"snapshot_cache", "", "", "", `saved:=box.echo;for unused in [true,false]{task:=spawn saved<i64>(7);print(task.value()or{e=>raise e});p.def(` + replacement + `)or{e=>raise e}}`, "7\n107\n"},
		{"privacy_cache", "", "", "", `saved:=box.echo;for hidden in [false,true]{if hidden{p.def("methods Box{private fn echo<T>(self:Self,v:T)->T{v}}")or{e=>raise e}};do{print(saved<i64>(7))}rescue{case _:Error=>print("private")}}`, "7\nprivate\n"},
		{"result_cache", "", "", "", `saved:=box.echo;for changed in [false,true]{if changed{p.def("methods Box{fn echo<T>(self:Self,v:T)->bool{false}}")or{e=>raise e}};print(saved<i64>(7))}`, "7\nfalse\n"},
	})
}
