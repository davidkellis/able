package graal

import "testing"

func TestRetainedOpenFieldWritesSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/06_10_dynamic_field_writes/main.able", "8\n13\n13\n")
}

func TestOpenVoidCompletionSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/11_05_open_completion_values/main.able", "true\ntrue\ntrue\ntrue\ntrue\ntrue\n")
}

func TestDynamicOpenFieldWrites(t *testing.T) {
	for _, test := range []struct{ name, producer, body, want string }{
		{"converted_values", `struct Box {wide:i64,small:u8,single:f32,flag:bool,optional:?i64}
 item:=Box{wide:0_i64,small:0_u8,single:0_f32,flag:true,optional:1_i64}
 fn make()->Box{item}`, `
 item:=make()
 result:=(item.wide=13_i32)
 print(result match{case _:i64=>true,case _=>false});print(item.wide)
 print(item.small=255);print(item.single=16777217);print(item.flag=false)
 print((item.optional=nil)==nil)
 do{item.small=7_i32} rescue{case _:MatchError=>print("no narrowing")}
 do{item.small=256} rescue{case _:MatchError=>print("range")}
 do{item.flag=7_i32} rescue{case _:MatchError=>print("type")}
 print(item.small);print(item.flag)`, "true\n13\n255\n16777216.0\nfalse\ntrue\nno narrowing\nrange\ntype\n255\nfalse\n"},
		{"order", `struct Box {value:i64}
 item:=Box{value:7_i64}
 fn make()->Box{print("receiver");item}
 fn rhs()->i32{print("rhs");3_i32}`, `
 dynimport index.field_order.producer.{rhs}
 print(make().value=rhs());print(make().value+=rhs());print(make().value)
 do{make().value=do{print("failed rhs");raise "stop"}}rescue{case _:Error=>print("caught")}
 print(make().value)`, "rhs\nreceiver\n3\nrhs\nreceiver\n6\nreceiver\n6\nfailed rhs\ncaught\nreceiver\n6\n"},
		{"positional_generic", `struct Pair {i64,String}
 struct Box T{value:T}
 pair:=Pair{1_i64,"first"};number:=Box{value:3_i64};text:=Box{value:"old"}
 fn make_pair()->Pair{pair};fn make()->Box i64{number};fn make_text()->Box String{text}`, `
 dynimport index.field_positional_generic.producer.{make_pair,make_text}
 pair:=make_pair();print(pair.0=7_i32);print(pair.1="new")
 item:=make();alias:=item;print(item.value+=5_i32);print(alias.value)
 text:=make_text();print(text.value="changed");print(text.value)`, "7\nnew\n8\n8\nchanged\nchanged\n"},
		{"lookup_failures", `struct Box{value:i64};fn make()->Box{Box{value:7_i64}}
 fn number()->i64{3_i64};fn absent()->nil{nil}
 fn rhs()->i64{print("rhs");9_i64}`, `
 dynimport index.field_lookup_failures.producer.{number,absent,rhs}
 do{make().missing=rhs()}rescue{case _:Error=>print("missing")}
 do{number().value=rhs()}rescue{case _:Error=>print("not a struct")}
 do{absent().value=rhs()}rescue{case _:Error=>print("nil receiver")}
 print(make().value)`, "rhs\nmissing\nrhs\nnot a struct\nrhs\nnil receiver\n7\n"},
		{"callable_and_error", `struct Stop{code:i64}
 impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
 struct Box{callback:i64->i64,error:!i64}
 item:=Box{callback:fn(n:i64)->i64{n},error:1_i64};failure:=Stop{code:17_i64}
 fn make()->Box{item};fn problem()->Stop{failure};fn inspect()->i64{failure.code}`, `
 dynimport index.field_callable_and_error.producer.{problem,inspect}
 item:=make();callback:=fn(n:i64)->i64{n+7_i64}
 item.callback=callback;print(item.callback(3_i64))
 error:=problem();print((item.error=error) match{case _:Error=>true,case _=>false})
 error.code=19_i64;print(inspect());print(item.error match{case _:Error=>true,case _=>false})`, "10\ntrue\n19\ntrue\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := dynamicIndexProgram("field_"+test.name, test.producer, test.body)
			if got := runJar(t, graalJava(t), compileJar(t, "field_write_"+test.name+".able", source)); got != test.want {
				t.Fatalf("open field write: %q, want %q", got, test.want)
			}
		})
	}
}

func TestDynamicOpenFieldWritesKeepTasks(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("field_future", `
 import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(0)
 struct Box{value:i64,task:Future i64}
 item:=Box{value:0_i64,task:spawn{1_i64}}
 fn first()->Future i64{spawn{gate.receive();7_i64}}
 fn make()->Box{print("receiver");gate.send(1);item}
 fn raw()->Box{item}`, `
 dynimport index.field_future.producer.{first,raw}
 waiting:=first();print(make().value=9_i64);print(waiting.value()!!)
 item:=raw();task:=first();item.task=task
 handle:Future i64:=item.task
 print(handle.status() match{case Pending=>true,case _=>false})
 make();print(handle.value() or{err=>raise err})`)
	if got := runJar(t, graalJava(t), compileJar(t, "field_write_future.able", source)); got != "receiver\n9\n7\ntrue\nreceiver\n7\n" {
		t.Fatalf("field write Future observation: %q", got)
	}
}

func TestDynamicOpenFieldWritesKeepRetiredAndReplacementObjects(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn install()->!void{
 p:=dyn.def_package("field.replacement.producer")!
 p.def("struct Box{value:i64};fn make()->Box{Box{value:7_i64}}")!
 q:=dyn.def_package("field.replacement.consumer")!
 q.def("dynimport field.replacement.producer.{make};item:=make();saved:=item;fn write(n:i64)->i64{item.value=n;item.value};fn refresh()->void{item=make()};fn old()->i64{saved.value}")!
 void
}
fn main()->void{
 install() or{err=>raise err}
 dynimport field.replacement.consumer.{write,refresh,old}
 i:=0_i64;while i < 20000_i64{write(9_i64);i+=1_i64};print(old())
 p:=dyn.package("field.replacement.producer") or{err=>raise err}
 p.def("struct Box{other:i64,value:i64};fn make()->Box{Box{other:5_i64,value:11_i64}}") or{err=>raise err}
 refresh();print(write(17_i64));print(old())
 p.def("struct Box{value:String};fn make()->Box{Box{value:\"new\"}}") or{err=>raise err}
 refresh()
 do{write(19_i64);print(false)}rescue{case _:Error=>print(true)}
 q:=dyn.package("field.replacement.consumer") or{err=>raise err}
 print(q.eval("item.value") or{err=>raise err});print(old())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "field_write_replacement.able", source)); got != "9\n17\n9\ntrue\nnew\n9\n" {
		t.Fatalf("field write replacement: %q", got)
	}
}

func TestDynamicOpenFieldWritesMutateCompiledNominal(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `struct Box{value:i64}
fn install()->!void{
 p:=dyn.def_package("field.compiled")!
 p.def("fn update(h:i64)->i64{item:=__able_channel_receive(h);item.value=13_i32;item.value}")!
 void
}

fn main()->void{
 install() or{err=>raise err}
 dynimport field.compiled.{update}
 item:=Box{value:7_i64};alias:=item
 h:=__able_channel_new(1);__able_channel_send(h,item)
 print(update(h));print(alias.value);__able_channel_close(h)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "field_write_compiled.able", source)); got != "13\n13\n" {
		t.Fatalf("field write compiled nominal: %q", got)
	}
}

func TestDynamicOpenFieldWritesPreserveVoidCompletionErrors(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("field_completion", `
 struct Stop{code:i64}
 impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
 struct Box{completion:!void}
 failure:=Stop{code:17_i64};item:=Box{completion:void}
 fn make()->Box{item};fn problem()->Stop{failure};fn inspect()->i64{failure.code}`, `
 dynimport index.field_completion.producer.{problem,inspect}
 item:=make();failure:=problem()
 print((item.completion=failure) match{case _:Error=>true,case _=>false})
 failure.code=19_i64;print(item.completion.code)
 print((item.completion=void)==void);print(item.completion==void);print(inspect())`)
	if got := runJar(t, graalJava(t), compileJar(t, "field_write_completion.able", source)); got != "true\n19\ntrue\ntrue\n19\n" {
		t.Fatalf("field write void completion: %q", got)
	}
}
