package graal

import (
	"strconv"
	"testing"
)

type genericMemberSpawnTest struct{ name, head, declaration, body, want string }

func genericMemberSpawnSource(tc genericMemberSpawnTest) string {
	namespace := "generic.members." + tc.name
	holder := `dynimport ` + namespace + `.producer.{identity};struct Box F{run:F};fn make(present:bool){if present{Box{run:identity}}else{nil}}`
	return tc.head + `
fn main()->void{
 p:=dyn.def_package("` + namespace + `.producer")or{e=>raise e}
 p.def(` + strconv.Quote(tc.declaration) + `)or{e=>raise e}
 q:=dyn.def_package("` + namespace + `.holder")or{e=>raise e}
 q.def(` + strconv.Quote(holder) + `)or{e=>raise e}
 dynimport ` + namespace + `.holder.{make}
 box:=make(true)
 ` + tc.body + `
}`
}

func runGenericMemberSpawnTests(t *testing.T, cases []genericMemberSpawnTest) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			if got := runJar(t, graalJava(t), compileJar(t, "member_spawn_"+tc.name+".able", genericMemberSpawnSource(tc))); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestExplicitGenericMemberSpawn(t *testing.T) {
	runGenericMemberSpawnTests(t, []genericMemberSpawnTest{
		{"direct", "", dynamicIdentity, `task:=spawn box.run<i64>(7);print(task.value()or{e=>raise e})`, "7\n"},
		{"safe", "", dynamicIdentity, `task:=spawn box?.run<i64>(7);print(task.value()or{e=>raise e})`, "7\n"},
		{"nil", "", dynamicIdentity, `empty:=make(false);task:=spawn empty?.run<i64>(do{print("wrong");7});print(task.value()or{"skipped"});print(task.status()match{case Resolved=>true,case _=>false})`, "skipped\ntrue\n"},
		{"snapshot", "", dynamicIdentity, `task:=spawn box.run<i64>(do{p.def("fn identity<T>(n:T)->i64{107_i64}")or{e=>raise e};7});print(task.value()or{e=>raise e});print(box.run<i64>(7))`, "7\n107\n"},
		{"field_snapshot", "", dynamicIdentity, `task:=spawn box.run<i64>(do{box.run=fn(n:i64)->i64{107_i64};7});print(task.value()or{e=>raise e});print(box.run(7_i64))`, "7\n107\n"},
		{"safe_snapshot", "", dynamicIdentity, `task:=spawn box?.run<i64>(do{p.def("fn identity<T>(n:T)->i64{109_i64}")or{e=>raise e};7});print(task.value()or{e=>raise e});print(box?.run<i64>(7))`, "7\n109\n"},
		{"bound_control", "", dynamicIdentity, `saved:=box.run;task:=spawn saved<i64>(7);print(task.value()or{e=>raise e})`, "7\n"},
		{"receiver_once", "", dynamicIdentity, `read:=fn(){print("receiver");box};task:=spawn read().run<i64>(do{print("argument");7});print(task.value()or{e=>raise e})`, "receiver\nargument\n7\n"},
		{"wide_literal", "", dynamicIdentity, `task:=spawn box.run<u128>(340282366920938463463374607431768211455);print(task.value()or{e=>raise e})`, "340282366920938463463374607431768211455\n"},
		{"wide_block", "", dynamicIdentity, `task:=spawn box.run<u128>(do{print("prefix");do{print("inner");340282366920938463463374607431768211455}});print(task.value()or{e=>raise e})`, "prefix\ninner\n340282366920938463463374607431768211455\n"},
		{"empty_factory", "", `fn identity<T>()->Array T{[]}`, `task:=spawn box.run<i64>();items:Array i64:=task.value()or{e=>raise e};print(items.len())`, "0\n"},
		{"factory_context", "", `fn identity<T>()->Array T{[]}`, `task:Future(Array i64):=spawn box.run();print((task.value()or{e=>raise e}).len())`, "0\n"},
		{"void", "", dynamicIdentity, `task:=spawn box.run<void>(void);task.value()or{raise "wrong"};print("after")`, "after\n"},
		{"false", "", dynamicIdentity, `task:=spawn box?.run<bool>(false);print(task.value()or{true})`, "false\n"},
		{"nil_result", "", dynamicIdentity, `task:=spawn box.run<nil>(nil);print(task.value()or{"missing"});print(task.status()match{case Resolved=>true,case _=>false})`, "missing\ntrue\n"},
	})
}

func TestExplicitGenericMemberSpawnFailures(t *testing.T) {
	runGenericMemberSpawnTests(t, []genericMemberSpawnTest{
		{"private_callee", "", dynamicIdentity, `p.def("private fn identity<T>(v:T)->T{v}")or{e=>raise e};do{task:=spawn box.run<i64>(do{print("wrong argument");7});print("wrong task")}rescue{case _:Error=>print("caller")}`, "caller\n"},
		{"argument_raise", "", dynamicIdentity, `do{task:=spawn box.run<i64>(do{print("argument");raise "argument error"});print("wrong")}rescue{case e:Error=>print(e.message())}`, "argument\nargument error\n"},
		{"argument_conversion", "", `count:=0_i64;fn identity<T>(a:T,b:i64)->T{count+=1_i64;a};fn read()->i64{count}`, `dynimport generic.members.argument_conversion.producer.{read};do{task:=spawn box.run<i64>(do{print("left");"wrong"},do{print("right");7_i64});print("wrong")}rescue{case _:Error=>print("caller")};print(read())`, "left\nright\ncaller\n0\n"},
		{"body_raise", "", `fn identity<T>(v:T)->T{raise "body error"}`, `task:=spawn box.run<i64>(7);print("submitted");print(task.value()or{e=>text:String:=e.message();text.contains("body error")})`, "submitted\ntrue\n"},
		{"result_conversion", "", `count:=0_i64;fn identity<T>(v:T)->String{count+=1_i64;"text"};fn read()->i64{count}`, `dynimport generic.members.result_conversion.producer.{read};task:Future i64:=spawn box.run<i64>(7);print("submitted");print(task.value()or{"failed"});print(read())`, "submitted\nfailed\n1\n"},
		{"nongeneric", "", `count:=0_i64;fn identity(v:i64)->i64{count+=1_i64;v};fn read()->i64{count}`, `dynimport generic.members.nongeneric.producer.{read};do{task:=spawn box.run<i64>(7);print("wrong")}rescue{case _:Error=>print("caller")};print(read())`, "caller\n0\n"},
		{"stored_width_widen", "", `count:=0_i64;fn identity<T>(v:T)->T{count+=1_i64;v};fn read()->i64{count}`, `dynimport generic.members.stored_width_widen.producer.{read};n:=7_i32;first:=spawn box.run<i64>(do{print("stored");n});print(first.value()or{e=>raise e});second:=spawn box.run<i64>(do{print("explicit");7_i32});print(second.value()or{e=>raise e});print(read())`, "stored\n7\nexplicit\n7\n2\n"},
		{"stored_width", "", `count:=0_i64;fn identity<T>(v:T)->T{count+=1_i64;v};fn read()->i64{count}`, `dynimport generic.members.stored_width.producer.{read};n:=7_u64;do{task:=spawn box.run<i64>(do{print("stored");n});print("wrong")}rescue{case _:Error=>print("rejected")};do{task:=spawn box.run<i64>(do{print("explicit");7_u64});print("wrong")}rescue{case _:Error=>print("rejected")};print(read())`, "stored\nrejected\nexplicit\nrejected\n0\n"},
		{"native_literal_block", "", `fn identity(v:u8)->u8{v}`, `task:=spawn box.run(do{print("valid");255});print(task.value()or{e=>raise e});do{task:=spawn box.run(do{print("invalid");256});print("wrong")}rescue{case _:Error=>print("caller")}`, "valid\n255\ninvalid\ncaller\n"},
		{"value_literal_block", "", `count:=0_i64;fn identity(v:T)->T{count+=1_i64;v};fn read()->i64{count}`, `dynimport generic.members.value_literal_block.producer.{read};do{task:=spawn box.run(do{print("prefix");340282366920938463463374607431768211455});print("wrong")}rescue{case _:Error=>print("caller")};print(read())`, "prefix\ncaller\n0\n"},
	})
}

func TestExplicitGenericMemberSpawnHandles(t *testing.T) {
	runGenericMemberSpawnTests(t, []genericMemberSpawnTest{
		{"pending_handle", `import able.kernel.{Channel}`, dynamicIdentity, `gate:Channel i32:=Channel.new(1);inner:Future i64:=spawn do{gate.receive();23_i64};task:=spawn box.run<Future i64>(inner);copy:Future i64:=task.value()or{e=>raise e};print("stored");gate.send(1);print(copy.value())`, "stored\n23\n"},
		{"typed_nested_handle", `import able.kernel.{Channel}`, dynamicIdentity, `gate:Channel i32:=Channel.new(1);inner:Future i64:=spawn do{gate.receive();29_i64};task:Future(Future i64):=spawn box.run<Future i64>(inner);copy:Future i64:=task.value()or{e=>raise e};print("stored");gate.send(1);print(copy.value())`, "stored\n29\n"},
		{"typed_blocking", "", `import able.kernel.{Channel};gate:Channel i32:=Channel.new(1);fn identity<T>(v:T)->i64{gate.receive();43_i64};fn release()->void{gate.send(1);void}`, `dynimport generic.members.typed_blocking.producer.{release};task:Future i64:=spawn box.run<i64>(7);print("submitted");release();print(task.value()or{e=>raise e})`, "submitted\n43\n"},
		{"primitive_mismatch", "", `fn identity<T>(v:T)->bool{true}`, `task:Future i64:=spawn box.run<i64>(7);print("submitted");print(task.value()or{e=>"failed"});print(task.status()match{case Failed{error}=>true,case _=>false})`, "submitted\nfailed\ntrue\n"},
		{"completion_success", "", `fn identity<T>(v:T)->void{void}`, `task:Future(!void):=spawn box.run<i64>(7);task.value()or{raise "wrong"};print("after")`, "after\n"},
		{"completion_error", "", `struct Issue{code:i64};impl Error for Issue{fn message(self:Self)->String{"issue"};fn cause(self:Self)->?Error{nil}};fn identity<T>(v:T)->Error{Issue{code:47_i64}};fn code(e:Error)->i64{e match{case Issue{code}=>code,case _=>0_i64}}`, `dynimport generic.members.completion_error.producer.{code};task:Future(!void):=spawn box.run<i64>(7);print(task.value()or{e=>code(e)});print(task.status()match{case Resolved=>true,case _=>false})`, "47\ntrue\n"},
		{"error_payload", "", `struct Issue{code:i64};impl Error for Issue{fn message(self:Self)->String{"issue"};fn cause(self:Self)->?Error{nil}};failure:=Issue{code:41_i64};fn identity<T>(v:T)->Error{failure};fn code(e:Error)->i64{e match{case Issue{code}=>code,case _=>0_i64}}`, `dynimport generic.members.error_payload.producer.{code};task:=spawn box?.run<i64>(7);print(task.value()or{e=>code(e)});print(task.status()match{case Resolved=>true,case _=>false})`, "41\ntrue\n"},
	})
}

func TestBoundaryIntegerBlockTransfers(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := genericMemberSpawnSource(genericMemberSpawnTest{name: "transfer", declaration: dynamicIdentity,
		body: `fn early()->i64{task:=spawn box.run<i64>(do{print("prefix");return 11_i64;7});print("wrong");0_i64};print(early())`})
	if got := runJar(t, graalJava(t), compileJar(t, "member_spawn_transfer.able", source)); got != "prefix\n11\n" {
		t.Fatalf("argument transfer: %q", got)
	}
}

func TestGenericMemberSpawnSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_39_generic_member_spawn/main.able", "7\nfalse\nargument\n7\n107\nskipped\nwide\n340282366920938463463374607431768211455\n0\n")
}
