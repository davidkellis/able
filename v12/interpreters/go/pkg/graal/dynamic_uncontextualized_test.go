package graal

import (
	"strconv"
	"testing"
)

func TestUncontextualizedDynamicResultJoins(t *testing.T) {
	for _, tc := range []struct{ name, declaration, body, want string }{
		{"boolean_rescue", `fn read()->bool{true}`, `print(read()rescue{case e:Error=>e.message()})`, "true\n"},
		{"false_rescue", `fn read()->bool{false}`, `print(read()rescue{case e:Error=>e.message()})`, "false\n"},
		{"narrow_rescue", `fn read()->i8{13_i8}`, `value:=read()rescue{case e:Error=>{raise e}};print(value match{case _:i8=>true,case _=>false});print(value)`, "true\n13\n"},
		{"float_branch", `fn read()->f32{1.5_f32}`, `value:=if true{read()}else{"fallback"};print(value match{case _:f32=>true,case _=>false});print(value)`, "true\n1.5\n"},
		{"character_match", `fn read()->char{'π'}`, `value:=true match{case true=>read(),case _=>"fallback"};print(value match{case _:char=>true,case _=>false});print(value)`, "true\nπ\n"},
		{"block_rescue", `fn read()->bool{true}`, `print(do{read()}rescue{case e:Error=>e.message()})`, "true\n"},
		{"ensure_rescue", `fn read()->bool{true}`, `print((read()ensure{print("cleanup")})rescue{case e:Error=>e.message()})`, "cleanup\ntrue\n"},
		{"raised_failure", `fn read()->i64{raise "raised"}`, `print(read()rescue{case e:Error=>e.message()})`, "raised\n"},
		{"returned_failure", `struct Boom{code:i64};impl Error for Boom{fn message(self:Self)->String{if self.code==17_i64{"code 17"}else{"wrong payload"}};fn cause(self:Self)->?Error{nil}};fn read()->!i64{Boom{code:17_i64}}`, `print((read()rescue{case _:Error=>"wrong"})or{e=>e.message()})`, "code 17\n"},
		{"void_success", `fn read()->void{}`, `value:=read()rescue{case e:Error=>{raise e}};print(value==void);print(value or{print("wrong");nil})`, "true\nvoid\n"},
		{"nil_failure", `fn read()->nil{nil}`, `value:=read()rescue{case e:Error=>{raise e}};print(value==nil);print(value or{"absent"})`, "true\nabsent\n"},
		{"false_success", `fn read()->bool{false}`, `value:=read()rescue{case e:Error=>{raise e}};print(value or{print("wrong");nil})`, "false\n"},
		{"future_handle", `fn read()->Future i64{spawn do{21_i64}}`, `value:=read()rescue{case e:Error=>{raise e}};handle:Future i64:=value;print(handle.value());print(handle.value())`, "21\n21\n"},
		{"explicit_boolean", `fn read()->bool{true}`, `value:bool:=read();print(value)`, "true\n"},
		{"explicit_bad_boolean", `fn read()->i64{13_i64}`, `do{value:bool:=read();print(value)}rescue{case _:Error=>print("shape rejected")}`, "shape rejected\n"},
		{"explicit_bad_integer", `fn read()->bool{false}`, `do{value:i64:=read();print(value)}rescue{case _:Error=>print("shape rejected")}`, "shape rejected\n"},
		{"callee_failure", `fn read()->bool{zero:=0;(1//zero)>0}`, `print(read()rescue{case _:Error=>"callee failed"})`, "callee failed\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := `fn main()->void{p:=dyn.def_package("uncontextualized.joins")or{e=>raise e};p.def(` + strconv.Quote(tc.declaration) + `)or{e=>raise e};dynimport uncontextualized.joins.{read};` + tc.body + `}`
			if got := runJar(t, graalJava(t), compileJar(t, "uncontextualized_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUncontextualizedDynamicSafeReceiver(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn argument()->i64{print("argument");7_i64}
fn main()->void{
 p:=dyn.def_package("uncontextualized.members")or{e=>raise e}
 p.def("struct Box{work:i64->i64};fn make(ok:bool)->?Box{if ok{Box{work:fn(n:i64)->i64{n}}}else{nil}}")or{e=>raise e}
 dynimport uncontextualized.members.{make}
 for present in [false,true]{value:=make(present);print(value?.work(argument()))}
 print(make(false)?.work(argument()));print(make(true)?.work(argument()))
 joined:=if true{make(true)}else{nil};print(joined?.work(8_i64))
 rescued:=make(true)rescue{case _:Error=>nil};print(rescued?.work(9_i64))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "uncontextualized_safe_receiver.able", source)); got != "nil\nargument\n7\nnil\nargument\n7\n8\n9\n" {
		t.Fatalf("safe open receiver: %q", got)
	}
}

func TestUncontextualizedDynamicResultRedefinition(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn observe(){dynimport uncontextualized.replace.{read};read()rescue{case e:Error=>e.message()}}
fn main()->void{
 p:=dyn.def_package("uncontextualized.replace")or{e=>raise e}
 p.def("fn read()->bool{false}")or{e=>raise e};print(observe())
 p.def("fn read()->String{\"changed\"}")or{e=>raise e};print(observe())
 p.def("fn read()->u8{13_u8}")or{e=>raise e};print(observe())
 p.def("fn read()->void{}")or{e=>raise e};print(observe())
 p.def("fn read()->nil{nil}")or{e=>raise e};print(observe())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "uncontextualized_redefinition.able", source)); got != "false\nchanged\n13\nvoid\nnil\n" {
		t.Fatalf("late result replacement: %q", got)
	}
}

func TestUncontextualizedDynamicCompletionContract(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn install()->!void{dynimport uncontextualized.completion.{read};read()rescue{case _:Error=>void}}
fn main()->void{
 p:=dyn.def_package("uncontextualized.completion")or{e=>raise e}
 p.def("struct Boom{code:i64};impl Error for Boom{fn message(self:Self)->String{if self.code==29_i64{\"payload\"}else{\"wrong\"}};fn cause(self:Self)->?Error{nil}};fn read()->!void{Boom{code:29_i64}}")or{e=>raise e}
 print(install()or{e=>e.message()})
 p.def("fn read()->!void{void}")or{e=>raise e};print(install()==void)
 p.def("fn read()->!void{raise \"raised\"}")or{e=>raise e};print(install()==void)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "uncontextualized_completion.able", source)); got != "payload\ntrue\ntrue\n" {
		t.Fatalf("completion result: %q", got)
	}
}

func TestUncontextualizedDynamicSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_35_late_result_values/main.able", "true\nfalse\ntrue\n13\ntrue\ntrue\nabsent\nnil\nargument\n7\n21\n23\n")
}

func TestUncontextualizedDynamicLoopPredicate(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main()->void{
 p:=dyn.def_package("uncontextualized.predicate")or{e=>raise e}
 p.def("fn flag(n:i64)->bool{(n .& 1_i64)==1_i64};fn step(count:i64)->i64{dynimport uncontextualized.predicate.{flag};total:=0_i64;index:=0_i64;while index < count {selected:=flag(index)rescue{case _:Error=>false};if selected{total=total.wrapping_add(index)};index+=1_i64};total}")or{e=>raise e}
 dynimport uncontextualized.predicate.{step}
 print(step(10_i64))
 p.def("fn flag(n:i64)->bool{false}")or{e=>raise e};print(step(10_i64))
 p.def("fn flag(n:i64)->bool{raise \"caught\"}")or{e=>raise e};print(step(10_i64))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "uncontextualized_loop_predicate.able", source)); got != "25\n0\n0\n" {
		t.Fatalf("dynamic predicate join: %q", got)
	}
}

func TestUncontextualizedDynamicSpawnContext(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn make()->Future i64{dynimport uncontextualized.spawn.{read};spawn do{read()}}
fn take(task:Future i64)->i64{task.value()or{e=>raise e}}
fn main()->void{
 p:=dyn.def_package("uncontextualized.spawn")or{e=>raise e}
 p.def("import able.kernel.{Channel};gate:Channel i32:=Channel.new(1);fn read()->i64{gate.receive();41_i64};fn release()->void{gate.send(1)}")or{e=>raise e}
 dynimport uncontextualized.spawn.{read,release}
 first:Future i64:=spawn do{read()};print("stored");release();print(first.value())
 release();print(take(spawn do{read()}))
 release();print(make().value())
 p.def("fn read()->bool{false}")or{e=>raise e}
 invalid:Future i64:=spawn do{read()}
 print(invalid.value()match{case _:Error=>true,case _=>false})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "uncontextualized_spawn_context.able", source)); got != "stored\n41\n41\n41\ntrue\n" {
		t.Fatalf("contextual task result: %q", got)
	}
}
