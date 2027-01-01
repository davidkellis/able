package graal

import (
	"strconv"
	"testing"
)

func TestOpenSpawnCallableValues(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"scalar", `f:=p.eval("fn(n:i64)->i64{n+1_i64}")or{e=>raise e};task:=spawn f(7_i64);print(task.value()or{e=>raise e})`, "8\n"},
		{"default", `f:=p.eval("fn(n:i64,extra:?i64)->i64{n+(extra or{1_i64})}")or{e=>raise e};a:=spawn f(7_i64);print(a.value()or{e=>raise e});b:=spawn f(7_i64,2_i64);print(b.value()or{e=>raise e})`, "8\n9\n"},
		{"partial", `f:=p.eval("fn(a:i64,b:i64)->i64{a+b}")or{e=>raise e};task:=spawn f(5_i64);partial:=task.value()or{e=>raise e};print(partial(7_i64))`, "12\n"},
		{"zero", `f:=p.eval("fn()->i64{13_i64}")or{e=>raise e};task:=spawn f();print(task.value()or{e=>raise e})`, "13\n"},
		{"void", `f:=p.eval("fn()->void{}")or{e=>raise e};task:=spawn f();result:=task.value()or{e=>raise e};print(result==void)`, "true\n"},
		{"nil", `f:=p.eval("fn()->?i64{nil}")or{e=>raise e};task:=spawn f();print(task.value()or{17_i64})`, "17\n"},
		{"false", `f:=p.eval("fn()->bool{false}")or{e=>raise e};task:=spawn f();print(task.value()or{true})`, "false\n"},
		{"wide", `f:=p.eval("fn(n:u128)->u128{n}")or{e=>raise e};task:=spawn f(340282366920938463463374607431768211455_u128);print(task.value()or{e=>raise e})`, "340282366920938463463374607431768211455\n"},
		{"snapshot", `f:=p.eval("fn(n:i64)->i64{n+1_i64}")or{e=>raise e};other:=p.eval("fn(n:i64)->i64{99_i64}")or{e=>raise e};task:=spawn (do{print("callee");f})(do{print("argument");f=other;7_i64});print(task.value()or{e=>raise e})`, "callee\nargument\n8\n"},
		{"conversion", `f:=p.eval("fn(a:i64,b:i64)->i64{a+b}")or{e=>raise e};do{task:=spawn f("wrong",do{print("argument");7_i64});print("wrong")}rescue{case _:Error=>print("caller")}`, "argument\ncaller\n"},
		{"arity", `f:=p.eval("fn(n:i64)->i64{n}")or{e=>raise e};do{task:=spawn f(1_i64,do{print("argument");2_i64});print("wrong")}rescue{case _:Error=>print("caller")}`, "argument\ncaller\n"},
		{"not_callable", `f:=p.eval("7_i64")or{e=>raise e};do{task:=spawn f(do{print("argument");2_i64});print("wrong")}rescue{case _:Error=>print("caller")}`, "argument\ncaller\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := `fn main()->void{p:=dyn.def_package("open.spawn.` + tc.name + `")or{e=>raise e};` + tc.body + `}`
			if got := runJar(t, graalJava(t), compileJar(t, "open_spawn_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestOpenSpawnProducerPreparation(t *testing.T) {
	for _, tc := range []struct{ name, producer, consumer, want string }{
		{"apply", `import able.core.interfaces.{Apply};struct Scale{factor:i64};impl Apply i64 i64 for Scale{fn apply(self:Self,n:i64)->i64{self.factor*n}};fn make()->Scale{Scale{factor:3_i64}}`, `f:=make();task:=spawn f(7_i64);print(task.value()or{e=>raise e})`, "21\n"},
		{"parking", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn make()->(()->i64){fn()->i64{gate.receive();37_i64}};fn release()->void{gate.send(1)}`, `dynimport index.open_spawn_parking.producer.{release};f:=make();task:=spawn f();print(task.status()match{case Pending=>true,case _=>false});release();print(task.value()or{e=>raise e})`, "true\n37\n"},
		{"future_argument", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn make()->((i64,i64)->i64){fn(a:i64,b:i64)->i64{a+b}};fn first()->Future i64{spawn do{gate.receive();5_i64}};fn release()->i64{gate.send(1);2_i64}`, `dynimport index.open_spawn_future_argument.producer.{first,release};f:=make();argument:=first();two:=release();task:=spawn f(argument.value()!!,two);print(task.value()or{e=>raise e})`, "7\n"},
		{"future_handle_argument", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn make()->((Future i64)->bool){fn(task:Future i64)->bool{task.status()match{case Pending=>true,case _=>false}}};fn first()->Future i64{spawn do{gate.receive();43_i64}};fn release()->void{gate.send(1)}`, `dynimport index.open_spawn_future_handle_argument.producer.{first,release};f:=make();argument:=first();task:=spawn f(argument);print(task.value()or{e=>raise e});release();print(argument.value()or{e=>raise e})`, "true\n43\n"},
		{"future_result", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn make()->(()->Future i64){fn()->Future i64{spawn do{gate.receive();41_i64}}};fn release()->void{gate.send(1)}`, `dynimport index.open_spawn_future_result.producer.{release};f:=make();outer:=spawn f();inner:Future i64:=outer.value()or{e=>raise e};print(inner.status()match{case Pending=>true,case _=>false});release();print(inner.value()or{e=>raise e})`, "true\n41\n"},
		{"indexed", `callbacks:Array(i64->i64):=[fn(n:i64)->i64{n+1_i64}];fn make()->Array(i64->i64){callbacks};fn change()->i64{callbacks[0]=fn(n:i64)->i64{99_i64};7_i64}`, `dynimport index.open_spawn_indexed.producer.{change};values:=make();task:=spawn values[0](change());print(task.value()or{e=>raise e})`, "8\n"},
		{"raised", `fn make()->(()->i64){fn()->i64{raise "worker"}}`, `f:=make();task:=spawn f();print(task.value()or{e=>text:String:=e.message();text.contains("worker")});print(task.status()match{case Failed{error}=>true,case _=>false})`, "true\ntrue\n"},
		{"implicit_failure", `fn make()->(()->i64){fn()->i64{raise "worker"}}`, `f:=make();task:=spawn f();do{value:=task.value()!!;print("wrong")}rescue{case e:Error=>print(e.message().contains("worker"))}`, "true\n"},
		{"returned_error", `struct Problem{code:i64};impl Error for Problem{fn message(self:Self)->String{if self.code==43_i64{"changed"}else{"payload"}};fn cause(self:Self)->?Error{nil}};failure:=Problem{code:41_i64};fn touch()->void{failure.code=43_i64};fn make()->(()->!i64){fn()->!i64{failure}}`, `dynimport index.open_spawn_returned_error.producer.{touch};f:=make();task:=spawn f();failure:=task.value()or{e=>e};print(failure.message());touch();print(failure.message());print(task.status()match{case Resolved=>true,case _=>false})`, "payload\nchanged\ntrue\n"},
		{"cancel", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn make()->(()->i64){fn()->i64{gate.receive();1_i64}}`, `f:=make();task:=spawn f();task.cancel();print(task.status()match{case Cancelled=>true,case _=>false});print(task.value()or{e=>text:String:=e.message();text.contains("cancel")})`, "true\ntrue\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := dynamicIndexProgram("open_spawn_"+tc.name, tc.producer, tc.consumer)
			if got := runJar(t, graalJava(t), compileJar(t, "open_spawn_producer_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("got %q, want %q; producer %s", got, tc.want, strconv.Quote(tc.producer))
			}
		})
	}
}

func TestOpenSpawnSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/12_27_open_callable_spawn/main.able", "argument\n8\n12\ntrue\nfalse\n17\n")
}
