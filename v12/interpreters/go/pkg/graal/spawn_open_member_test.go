package graal

import "testing"

func TestOpenSpawnMemberPreparation(t *testing.T) {
	for _, tc := range []struct{ name, producer, body, want string }{
		{"field", `struct Box{work:i64->i64};box:=Box{work:fn(n:i64)->i64{n+1_i64}};fn make()->Box{print("receiver");box};fn argument()->i64{print("argument");box.work=fn(n:i64)->i64{99_i64};7_i64}`, `dynimport index.spawn_member_field.producer.{argument};task:=spawn make().work(argument());print(task.value()or{e=>raise e})`, "receiver\nargument\n8\n"},
		{"safe_nil", `struct Box{work:i64->i64};fn make()->?Box{print("receiver");nil};fn argument()->i64{print("wrong");raise "wrong"}`, `dynimport index.spawn_member_safe_nil.producer.{argument};task:=spawn make()?.work(argument());print(task.value()match{case nil=>true,case _=>false})`, "receiver\ntrue\n"},
		{"ufcs", `struct Box{value:i64};fn make()->Box{Box{value:7_i64}}`, `fn extra<T>(value:T,n:i64)->i64{n+1_i64};box:=make();task:=spawn box.extra(7_i64);print(task.value()or{e=>raise e})`, "8\n"},
		{"safe_ufcs", `struct Box{value:i64};fn make()->?Box{Box{value:7_i64}}`, `fn extra<T>(value:T,n:i64)->i64{n+1_i64};box:=make();task:=spawn box?.extra(7_i64);print(task.value()or{e=>raise e})`, "8\n"},
		{"safe_field", `struct Box{work:i64->i64};box:=Box{work:fn(n:i64)->i64{n+1_i64}};fn make()->?Box{print("receiver");box};fn argument()->i64{print("argument");box.work=fn(n:i64)->i64{99_i64};7_i64}`, `dynimport index.spawn_member_safe_field.producer.{argument};task:=spawn make()?.work(argument());print(task.value()or{e=>raise e})`, "receiver\nargument\n8\n"},
		{"field_priority", `struct Box{work:i64->i64};fn make()->Box{Box{work:fn(n:i64)->i64{n+1_i64}}}`, `fn work<T>(value:T,n:i64)->i64{99_i64};box:=make();task:=spawn box.work(7_i64);print(task.value()or{e=>raise e})`, "8\n"},
		{"nil_field_priority", `struct Box{work:?i64};fn make()->Box{Box{work:nil}}`, `fn work<T>(value:T,n:i64)->i64{print("wrong fallback");99_i64};box:=make();do{task:=spawn box?.work(do{print("argument");7_i64});print("wrong")}rescue{case _:Error=>print("caller")}`, "argument\ncaller\n"},
		{"missing", `struct Box;fn make()->Box{Box}`, `box:=make();do{task:=spawn box.missing(do{print("wrong");7_i64});print("wrong")}rescue{case _:Error=>print("caller")}`, "caller\n"},
		{"conversion", `struct Box{work:(i64,i64)->i64};fn make()->Box{Box{work:fn(a:i64,b:i64)->i64{print("wrong body");a+b}}}`, `box:=make();do{task:=spawn box?.work("wrong",do{print("argument");7_i64});print("wrong")}rescue{case _:Error=>print("caller")}`, "argument\ncaller\n"},
		{"raised_argument", `struct Box{work:i64->i64};fn make()->Box{Box{work:fn(n:i64)->i64{print("wrong body");n}}};fn argument()->i64{print("argument");raise "stop"}`, `dynimport index.spawn_member_raised_argument.producer.{argument};box:=make();do{task:=spawn box.work(argument());print("wrong")}rescue{case _:Error=>print("caller")}`, "argument\ncaller\n"},
		{"partial", `struct Box{work:(i64,i64)->i64};fn make()->Box{Box{work:fn(a:i64,b:i64)->i64{print("body");a+b}}}`, `box:=make();task:=spawn box?.work(5_i64);callback:=task.value()or{e=>raise e};print("prepared");print(callback(7_i64))`, "prepared\nbody\n12\n"},
		{"ufcs_partial", `struct Box;fn make()->Box{Box}`, `fn extra<T>(value:T,a:i64,b:i64)->i64{print("body");a+b};box:=make();task:=spawn box.extra(5_i64);callback:=task.value()or{e=>raise e};print("prepared");print(callback(7_i64))`, "prepared\nbody\n12\n"},
		{"void", `struct Box{work:()->void};fn make()->Box{Box{work:fn()->void{}}}`, `box:=make();task:=spawn box?.work();print((task.value()or{e=>raise e})==void)`, "true\n"},
		{"false", `struct Box{work:()->bool};fn make()->Box{Box{work:fn()->bool{false}}}`, `box:=make();task:=spawn box?.work();print(task.value()or{true})`, "false\n"},
		{"ufcs_void", `struct Box;fn make()->Box{Box}`, `fn extra<T>(value:T)->void{};box:=make();task:=spawn box?.extra();print((task.value()or{e=>raise e})==void)`, "true\n"},
		{"ufcs_nil", `struct Box;fn make()->Box{Box}`, `fn extra<T>(value:T)->?i64{nil};box:=make();task:=spawn box.extra();print(task.value()or{17_i64})`, "17\n"},
		{"raised_body", `struct Box{work:()->i64};fn make()->Box{Box{work:fn()->i64{raise "worker"}}}`, `box:=make();task:=spawn box?.work();print(task.value()or{e=>e.message().contains("worker")});print(task.status()match{case Failed{error}=>true,case _=>false})`, "true\ntrue\n"},
		{"ufcs_future_handle", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn make()->Future i64{spawn do{gate.receive();7_i64}};fn release()->void{gate.send(1)}`, `fn extra<T>(value:T)->i64{dynimport index.spawn_member_ufcs_future_handle.producer.{release};release();3_i64};first:=make();task:=spawn first?.extra();print(task.value()or{e=>raise e});print(first+1_i64)`, "3\n8\n"},
		{"ufcs_future_result", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn make()->bool{true};fn later()->Future i64{spawn do{gate.receive();41_i64}};fn release()->void{gate.send(1)}`, `fn extra<T>(value:T)->Future i64{dynimport index.spawn_member_ufcs_future_result.producer.{later};later()};dynimport index.spawn_member_ufcs_future_result.producer.{release};box:=make();outer:=spawn box?.extra();inner:Future i64:=outer.value()or{e=>raise e};print(inner.status()match{case Pending=>true,case _=>false});release();print(inner.value()or{e=>raise e})`, "true\n41\n"},
		{"ufcs_generic_future_result", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn make()->Future i64{spawn do{gate.receive();41_i64}};fn release()->void{gate.send(1)}`, `fn keep<T>(value:T)->T{value};dynimport index.spawn_member_ufcs_generic_future_result.producer.{release};value:=make();outer:=spawn value.keep();inner:Future i64:=outer.value()or{e=>raise e};print(inner.status()match{case Pending=>true,case _=>false});release();print(inner.value()or{e=>raise e})`, "true\n41\n"},
		{"ufcs_generic_safe_future_result", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn make()->Future i64{spawn do{gate.receive();43_i64}};fn release()->void{gate.send(1)}`, `fn keep<T>(value:T)->T{value};dynimport index.spawn_member_ufcs_generic_safe_future_result.producer.{release};value:=make();outer:=spawn value?.keep();inner:Future i64:=outer.value()or{e=>raise e};print(inner.status()match{case Pending=>true,case _=>false});release();print(inner.value()or{e=>raise e})`, "true\n43\n"},
		{"generic_block_result", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn make()->Future i64{spawn do{gate.receive();47_i64}};fn release()->void{gate.send(1)}`, `fn capture<T>(value:T)->Future T{spawn do{value}};dynimport index.spawn_member_generic_block_result.producer.{release};value:=make();outer:=capture(value);inner:Future i64:=outer.value()or{e=>raise e};print(inner.status()match{case Pending=>true,case _=>false});release();print(inner.value()or{e=>raise e})`, "true\n47\n"},
		{"ufcs_error", `struct Box;fn make()->Box{Box};struct Problem{code:i64};impl Error for Problem{fn message(self:Self)->String{"payload"};fn cause(self:Self)->?Error{nil}};fn failure()->!i64{Problem{code:43_i64}}`, `fn extra<T>(value:T)->!i64{dynimport index.spawn_member_ufcs_error.producer.{failure};failure()};box:=make();task:=spawn box?.extra();failure:=task.value()or{e=>e};print(failure.message());print(failure.value.code);print(task.status()match{case Resolved=>true,case _=>false})`, "payload\n43\ntrue\n"},
		{"error_member", openErrorProducer, `f:=make();failure:=f()or{e=>e};task:=spawn failure.message();safe:=spawn failure?.cause();print(task.value()or{e=>raise e});print(safe.value()or{"no cause"})`, "original\nno cause\n"},
		{"loop_prefix", `struct Box{work:()->f64};fn make(present:bool)->?Box{if present{Box{work:fn()->f64{2.5}}}else{nil}}`, `fn total(n:i64)->f64{sum:=0.0;i:=0_i64;while i < n{box:=make(i > 0_i64);sum=sum+do{task:=spawn box?.work();task.value()or{1.5}};i+=1_i64};sum};print(total(0_i64));print(total(1_i64));print(total(3_i64))`, "0.0\n1.5\n6.5\n"},
		{"scoped_capture", `struct Box;fn make()->Box{Box}`, `offset:=3_i64;fn extra<T>(value:T,n:i64)->i64{offset+n};box:=make();task:=spawn box?.extra(7_i64);print(task.value()or{e=>raise e})`, "10\n"},
		{"literal", `struct Box{work:u8->u8};fn make()->Box{Box{work:fn(n:u8)->u8{n}}}`, `box:=make();task:=spawn box?.work(255);print(task.value()or{e=>raise e});do{invalid:=spawn box.work(256);print("wrong")}rescue{case _:Error=>print("overflow")}`, "255\noverflow\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := dynamicIndexProgram("spawn_member_"+tc.name, tc.producer, tc.body)
			if got := runJar(t, graalJava(t), compileJar(t, "spawn_member_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestOpenSpawnMemberSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/12_29_open_member_spawn/main.able", "argument\n8\ntrue\n9\n99\n")
}

func TestOpenSpawnSafeContextualPlaceholder(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("spawn_member_placeholder", `struct Box{work:(i64,i64)->i64};box:?Box:=Box{work:fn(a:i64,b:i64)->i64{print("body");a+b}};fn make()->?Box{print("receiver");box};fn clear()->void{box=nil}`, `task:Future(i64->?i64):=spawn make()?.work(@,5_i64);print("prepared");callback:i64->?i64:=task.value()or{e=>raise e};print(callback(7_i64)or{0_i64});dynimport index.spawn_member_placeholder.producer.{clear};clear();print(callback(7_i64)or{0_i64})`)
	if got := runJar(t, graalJava(t), compileJar(t, "spawn_member_placeholder.able", source)); got != "prepared\nreceiver\nbody\n12\nreceiver\n0\n" {
		t.Fatalf("placeholder evaluated outside invocation: %q", got)
	}
}
