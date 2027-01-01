package graal

import (
	"strconv"
	"testing"
)

type dynamicSpawnTest struct{ name, head, declaration, body, want string }

func runDynamicSpawnTests(t *testing.T, cases []dynamicSpawnTest) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := tc.head + `
fn main()->void{
 p:=dyn.def_package("tasks.samples.` + tc.name + `")or{e=>raise e}
 p.def(` + strconv.Quote(tc.declaration) + `)or{e=>raise e}
 dynimport tasks.samples.` + tc.name + `.{work}
 ` + tc.body + `
}`
			if got := runJar(t, graalJava(t), compileJar(t, "imported_spawn_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("imported spawn: got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestImportedSpawnScalarAndNamespace(t *testing.T) {
	runDynamicSpawnTests(t, []dynamicSpawnTest{
		{"scalar", "", `fn work(n:i64)->i64{n+1_i64}`, `task:=spawn work(7_i64);print(task.value()or{e=>raise e})`, "8\n"},
		{"typed", "", `fn work(n:i64)->i64{n+1_i64}`, `task:Future i64:=spawn work(7_i64);print(task.value()or{e=>raise e})`, "8\n"},
		{"namespace", "", `fn work(n:i64)->i64{n+1_i64}`, `dynimport tasks.samples.namespace::pkg;task:=spawn pkg.work(7_i64);print(task.value()or{e=>raise e})`, "8\n"},
		{"primitive", "", `fn work(n:u128)->u128{n}`, `task:=spawn work(340282366920938463463374607431768211455_u128);print(task.value()or{e=>raise e})`, "340282366920938463463374607431768211455\n"},
		{"integer_consumer", "", `fn work()->i64{7_i64}`, `task:=spawn work();n:=5_i64;print(n.wrapping_add(task.value()or{e=>raise e}))`, "12\n"},
		{"integer_rejection", "", `fn work()->String{"wrong"}`, `task:=spawn work();n:=5_i64;do{print(n.wrapping_add(task.value()or{e=>raise e}))}rescue{case _:Error=>print("rejected")}`, "rejected\n"},
	})
}

func TestImportedSpawnPreparationOrder(t *testing.T) {
	runDynamicSpawnTests(t, []dynamicSpawnTest{
		{"snapshot", "", `fn work(n:i64)->i64{n+1_i64}`, `task:=spawn work(do{print("argument");p.def("fn work(n:i64)->i64{107_i64}")or{e=>raise e};7_i64});print(task.value()or{e=>raise e});print(work(7_i64))`, "argument\n8\n107\n"},
		{"conversion", "", `fn work(a:i64,b:i64)->i64{a+b}`, `do{task:=spawn work(do{print("first");"wrong"},do{print("second");7_i64});print("wrong")}rescue{case _:Error=>print("caller")}`, "first\nsecond\ncaller\n"},
		{"arity", "", `fn work(n:i64)->i64{n}`, `do{task:=spawn work(1_i64,do{print("second");7_i64});print("wrong")}rescue{case _:Error=>print("caller")}`, "second\ncaller\n"},
		{"argument_raise", "", `fn work(a:i64,b:i64)->i64{a+b}`, `do{task:=spawn work(do{raise "argument";1_i64},do{print("wrong");7_i64});print("wrong")}rescue{case e:Error=>print(e.message())}`, "argument\n"},
		{"missing", "dynimport tasks.samples.missing.{absent}", `fn work()->void{}`, `do{task:=spawn absent(do{print("wrong");7_i64});print("wrong")}rescue{case _:Error=>print("caller")}`, "caller\n"},
		{"local", "", `fn work(n:i64)->i64{n+1_i64};fn change()->i64{p:=dyn.package("tasks.samples.local")or{e=>raise e};p.def("fn work(n:i64)->i64{107_i64}")or{e=>raise e};7_i64};fn launch()->Future i64{spawn work(change())}`, `dynimport tasks.samples.local.{launch};task:=launch();print(task.value()or{e=>raise e});print(work(7_i64))`, "8\n107\n"},
	})
}

func TestImportedSpawnGenericArguments(t *testing.T) {
	runDynamicSpawnTests(t, []dynamicSpawnTest{
		{"generic", "", `fn work<T>(n:T)->T{n}`, `task:=spawn work<i64>(7_i64);print(task.value()or{e=>raise e});other:=spawn work(false);print(other.value()or{e=>raise e})`, "7\nfalse\n"},
		{"generic_snapshot", "", `fn work<T>(n:T)->T{n}`, `task:=spawn work<i64>(do{p.def("fn work<T>(n:T)->i64{107_i64}")or{e=>raise e};7_i64});print(task.value()or{e=>raise e});print(work(7_i64))`, "7\n107\n"},
		{"open", "", `fn work<T>(n:T)->T{n}`, `for text in ["7_i8","false","void"]{value:=dyn.eval(text)or{e=>raise e};task:=spawn work(value);print(task.value()or{e=>raise e})}`, "7\nfalse\nvoid\n"},
		{"array", "", `fn work<T>(n:T)->T{n}`, `values:=[3_i64];task:=spawn work(values);again:Array i64:=task.value()or{e=>raise e};again[0]=13_i64;print(values[0]or{e=>raise e})`, "13\n"},
		{"factory", "", `fn work<T>()->Array T{[]}`, `task:Future(Array i64):=spawn work();values:=task.value()or{e=>raise e};print(values.length)`, "0\n"},
		{"generic_widen", "", `fn work<T>(n:T)->T{n}`, `task:=spawn work<i64>(7_i32);result:i64:=task.value()or{e=>raise e};print(result)`, "7\n"},
		{"generic_reject", "", `fn work<T>(n:T)->T{n}`, `do{task:=spawn work<i64>(7_u64);print("wrong")}rescue{case _:Error=>print("caller")}`, "caller\n"},
	})
}

func TestImportedSpawnFutureAndErrorBoundaries(t *testing.T) {
	runDynamicSpawnTests(t, []dynamicSpawnTest{
		{"parking", "", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn work()->i64{gate.receive();37_i64};fn release()->void{gate.send(1)}`, `dynimport tasks.samples.parking.{release};task:=spawn work();print(task.status()match{case Pending=>true,case _=>false});release();print(task.value()or{e=>raise e})`, "true\n37\n"},
		{"handle", `import able.kernel.{Channel}`, `fn work<T>(n:T)->T{n}`, `gate:Channel i32:=Channel.new(1);original:Future i64:=spawn do{gate.receive();23_i64};task:=spawn work<Future i64>(original);copy:Future i64:=task.value()or{e=>raise e};print(copy.status()match{case Pending=>true,case _=>false});gate.send(1);print(copy.value()or{e=>raise e})`, "true\n23\n"},
		{"raised", "", `fn work()->i64{raise "worker"}`, `task:=spawn work();print(task.value()or{e=>text:String:=e.message();text.contains("worker")});print(task.status()match{case Failed{error}=>true,case _=>false})`, "true\ntrue\n"},
		{"returned", "", `struct Problem{code:i64};impl Error for Problem{fn message(self:Self)->String{if self.code==43_i64{"changed"}else{"payload"}};fn cause(self:Self)->?Error{nil}};failure:=Problem{code:41_i64};fn work()->!i64{failure};fn touch()->void{failure.code=43_i64}`, `dynimport tasks.samples.returned.{touch};task:=spawn work();failure:=task.value()or{e=>e};print(failure.message());touch();print(failure.message());print(task.status()match{case Resolved=>true,case _=>false})`, "payload\nchanged\ntrue\n"},
		{"cancel", "", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn work()->i64{gate.receive();1_i64}`, `task:=spawn work();task.cancel();print(task.status()match{case Cancelled=>true,case _=>false});print(task.value()or{e=>text:String:=e.message();text.contains("cancel")})`, "true\ntrue\n"},
		{"live_helper", "", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn helper(n:i64)->i64{n+1_i64};fn work(n:i64)->i64{helper(n)};fn release()->void{gate.send(1)}`, `p.def("fn helper(n:i64)->i64{gate.receive();107_i64}")or{e=>raise e};dynimport tasks.samples.live_helper.{release};task:=spawn work(7_i64);print(task.status()match{case Pending=>true,case _=>false});release();print(task.value()or{e=>raise e})`, "true\n107\n"},
	})
}

func TestImportedSpawnCompletionsAndPartials(t *testing.T) {
	runDynamicSpawnTests(t, []dynamicSpawnTest{
		{"void", "", `fn work()->void{}`, `task:=spawn work();print((task.value()or{e=>raise e})==void)`, "true\n"},
		{"nil", "", `fn work()->?i64{nil}`, `task:=spawn work();print(task.value()or{17_i64})`, "17\n"},
		{"false", "", `fn work()->bool{false}`, `task:=spawn work();print(task.value()or{true})`, "false\n"},
		{"omitted", "", `fn work(n:i64,extra:?i64)->i64{n+(extra or{1_i64})}`, `task:=spawn work(7_i64);print(task.value()or{e=>raise e})`, "8\n"},
		{"partial", "", `fn work(a:i64,b:i64)->i64{a+b}`, `task:=spawn work(do{p.def("fn work(a:i64,b:i64)->i64{107_i64}")or{e=>raise e};5_i64});partial:=task.value()or{e=>raise e};print(partial(7_i64))`, "12\n"},
		{"generic_partial", "", `fn work<T>(a:T,b:T)->T{a}`, `task:=spawn work<i64>(5_i64);partial:=task.value()or{e=>raise e};print(partial(7_i64))`, "5\n"},
		{"typed_partial", "", `fn work(a:i64,b:i64)->i64{a+b}`, `task:Future(i64->i64):=spawn work(5_i64);partial:=task.value()or{e=>raise e};print(partial(7_i64))`, "12\n"},
		{"completion", "", `struct Problem{code:i64};impl Error for Problem{fn message(self:Self)->String{"payload"};fn cause(self:Self)->?Error{nil}};fn work(fail:bool)->!void{if fail{Problem{code:7_i64}}else{void}}`, `success:=spawn work(false);print((success.value()or{e=>raise e})==void);failure:=spawn work(true);print(failure.value()or{e=>e.message()});print(failure.status()match{case Resolved=>true,case _=>false})`, "true\npayload\ntrue\n"},
		{"result_mismatch", "", `fn work()->String{"wrong"}`, `task:Future i64:=spawn work();print(task.value()or{e=>"future"});print(task.status()match{case Failed{error}=>true,case _=>false})`, "future\ntrue\n"},
	})
}

func TestImportedSpawnSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/12_32_imported_spawn_capture/main.able", "argument\n8\n107\n7\nvoid\nfalse\n17\n12\ntrue\ntrue\nsecond\ncaller\n")
}
