package graal

import "testing"

const concreteIdentity = `fn identity(n:i64)->i64{n+1_i64};fn identity(n:bool)->bool{n}`

func TestDynamicConcreteOverloadCalls(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"concrete_scalars", "", concreteIdentity, `print(identity(7_i64));print(identity(false));print(identity(9_i64))`, "8\nfalse\n10\n"},
		{"concrete_widths", "", `fn identity(n:i32)->String{"i32"};fn identity(n:i64)->String{"i64"}`, `print(identity(7_i32));print(identity(7_i64))`, "i32\ni64\n"},
		{"concrete_arity", "", `fn identity(n:i64)->i64{n};fn identity(a:i64,b:i64)->i64{a+b}`, `print(identity(7_i64));print(identity(7_i64,11_i64));do{identity(7_i64,11_i64,13_i64)}rescue{case _:Error=>print("arity")}`, "7\n18\narity\n"},
		{"concrete_nullable", "", `fn identity(n:i64,extra:?i64)->i64{n+(extra or{1_i64})};fn identity(n:bool)->bool{n}`, `print(identity(7_i64));print(identity(7_i64,3_i64));print(identity(false))`, "8\n10\nfalse\n"},
		{"concrete_open", "", concreteIdentity, `for code in ["7_i64","false","\"wrong\"","9_i64"]{value:=dyn.eval(code)or{e=>raise e};do{print(identity(value))}rescue{case _:Error=>print("no match")}}`, "8\nfalse\nno match\n10\n"},
		{"concrete_namespace", "", concreteIdentity, `dynimport generic.samples.concrete_namespace::ns;print(ns.identity(7_i64));print(ns.identity(false))`, "8\nfalse\n"},
	})
}

func TestDynamicConcreteOverloadVisibilityAndReplacement(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"concrete_private_first", "", `private fn identity(n:Array i64)->String{"private"};fn identity(n:?Array i64)->String{"public"};fn identity(n:bool)->String{"bool"}`, `print(identity([7_i64]));print(identity(false))`, "public\nbool\n"},
		{"concrete_private_last", "", `fn identity(n:?Array i64)->String{"public"};fn identity(n:bool)->String{"bool"};private fn identity(n:Array i64)->String{"private"}`, `print(identity([7_i64]));print(identity(false))`, "public\nbool\n"},
		{"concrete_private_helper", "", `private fn secret(n:i64)->i64{n+2_i64};fn identity(n:i64)->i64{secret(n)};fn identity(n:bool)->bool{n}`, `print(identity(7_i64));print(identity(false))`, "9\nfalse\n"},
		{"concrete_state", "", `count:=0_i64;fn identity(n:i64)->i64{count+=1_i64;n};fn identity(n:bool)->bool{count+=1_i64;n};fn read()->i64{count}`, `dynimport generic.samples.concrete_state.{read};print(identity(7_i64));print(identity(false));print(read());p.def("fn extra()->void{}")or{e=>raise e};print(identity(9_i64));print(read())`, "7\nfalse\n2\n9\n3\n"},
		{"concrete_replace", `fn observe(n:i64)->i64{dynimport generic.samples.concrete_replace.{identity};identity(n)}`, concreteIdentity, `print(observe(7_i64));p.def("fn identity(n:i64)->i64{19_i64}")or{e=>raise e};print(observe(7_i64));p.def("fn identity(n:i64)->i64{23_i64};fn identity(n:bool)->bool{n}")or{e=>raise e};print(observe(7_i64));print(identity(false))`, "8\n19\n23\nfalse\n"},
		{"concrete_hide", `fn observe()->i64{dynimport generic.samples.concrete_hide.{identity};identity(7_i64)}`, concreteIdentity, `print(observe());p.def("private fn identity(n:i64)->i64{n};private fn identity(n:bool)->bool{n}")or{e=>raise e};do{print(observe())}rescue{case _:Error=>print("private")}`, "8\nprivate\n"},
	})
}

func TestDynamicConcreteOverloadResultsAndBoundaries(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"concrete_array", "", `fn identity(n:Array i64)->Array i64{n};fn identity(n:bool)->bool{n}`, `values:=[7_i64];again:Array i64:=identity(values);again[0]=13_i64;print(values[0]or{e=>raise e});print(identity(false))`, "13\nfalse\n"},
		{"concrete_void", "", `fn identity(n:i64)->void{void};fn identity(n:bool)->bool{n}`, `print(identity(7_i64));identity(9_i64)or{raise "wrong"};print(identity(false)or{true});print("after")`, "void\nfalse\nafter\n"},
		{"concrete_nil", "", `fn identity(n:?i64)->?i64{n};fn identity(n:bool)->bool{n}`, `print(identity(nil)or{"missing"});print(identity(7_i64));print(identity(false)or{true})`, "missing\n7\nfalse\n"},
		{"concrete_raised", "", `fn identity(n:i64)->i64{raise "raised"};fn identity(n:bool)->bool{n}`, `do{identity(7_i64)or{print("wrong")}}rescue{case e:Error=>print(e.message())};print(identity(false))`, "raised\nfalse\n"},
		{"concrete_returned", "", `struct Fault{code:i64};impl Error for Fault{fn message(self:Self)->String{"fault"};fn cause(self:Self)->?Error{nil}};failure:=Fault{code:17_i64};fn identity(n:i64)->!i64{failure};fn identity(n:bool)->bool{n};fn touch(e:Error)->void{e match{case f:Fault=>{f.code=19_i64},case _=>{}}};fn read()->i64{failure.code}`, `dynimport generic.samples.concrete_returned.{touch,read};failure:=identity(7_i64);failure or{e=>touch(e)};print(read());print(failure or{e=>e.message()});print(identity(false))`, "19\nfault\nfalse\n"},
		{"concrete_result_order", "", `count:=0_i64;fn identity(n:i64)->String{count+=1_i64;"text"};fn identity(n:bool)->i64{99_i64};fn read()->i64{count}`, `dynimport generic.samples.concrete_result_order.{read};do{value:i64:=identity(7_i64);print("wrong")}rescue{case _:Error=>print("conversion")};print(read())`, "conversion\n1\n"},
	})
}

func TestDynamicConcreteOverloadSpawn(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"concrete_spawn", "", concreteIdentity, `task:=spawn identity(7_i64);print(task.value()or{e=>raise e});other:=spawn identity(false);print(other.value()or{e=>raise e})`, "8\nfalse\n"},
		{"concrete_spawn_snapshot", "", concreteIdentity, `task:=spawn identity(do{p.def("fn identity(n:i64)->i64{107_i64};fn identity(n:bool)->bool{n}")or{e=>raise e};7_i64});print(task.value()or{e=>raise e});print(identity(7_i64))`, "8\n107\n"},
		{"concrete_spawn_nomatch", "", concreteIdentity, `do{task:=spawn identity("wrong");print("wrong")}rescue{case _:Error=>print("caller")}`, "caller\n"},
		{"concrete_spawn_result", "", `count:=0_i64;fn identity(n:i64)->String{count+=1_i64;"text"};fn identity(n:bool)->i64{99_i64};fn read()->i64{count}`, `dynimport generic.samples.concrete_spawn_result.{read};task:Future i64:=spawn identity(7_i64);print("submitted");print(task.value()or{e=>"failed"});print(read())`, "submitted\nfailed\n1\n"},
	})
}

func TestDynamicConcreteOverloadResultOrdering(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"concrete_unit_order", "", `count:=0_i64;fn identity(n:i64)->void{count+=1_i64;void};fn identity(n:bool)->i64{99_i64};fn read()->i64{count}`, `dynimport generic.samples.concrete_unit_order.{read};do{value:i64:=identity(7_i64);print("wrong")}rescue{case _:Error=>print("conversion")};print(read())`, "conversion\n1\n"},
		{"concrete_raise_order", "", `count:=0_i64;fn identity(n:i64)->String{count+=1_i64;raise "raised"};fn identity(n:bool)->i64{99_i64};fn read()->i64{count}`, `dynimport generic.samples.concrete_raise_order.{read};do{value:i64:=identity(7_i64);print("wrong")}rescue{case e:Error=>print(e.message())};print(read())`, "raised\n1\n"},
		{"concrete_argument_order", "", `count:=0_i64;fn identity(n:i64)->i64{count+=1_i64;n};fn identity(n:bool)->bool{count+=1_i64;n};fn read()->i64{count}`, `dynimport generic.samples.concrete_argument_order.{read};do{value:i64:=identity(do{print("argument");"wrong"});print("wrong")}rescue{case _:Error=>print("caller")};print(read())`, "argument\ncaller\n0\n"},
		{"concrete_future_value_order", "", `count:=0_i64;fn identity(n:i64)->Future String{count+=1_i64;spawn do{"text"}};fn identity(n:bool)->i64{99_i64};fn read()->i64{count}`, `dynimport generic.samples.concrete_future_value_order.{read};do{value:i64:=identity(7_i64).value()!!;print("wrong")}rescue{case _:Error=>print("conversion")};print(read())`, "conversion\n1\n"},
		{"concrete_future_failure", "", `count:=0_i64;fn identity(n:i64)->Future String{count+=1_i64;spawn do{raise "task"}};fn identity(n:bool)->i64{99_i64};fn read()->i64{count}`, `dynimport generic.samples.concrete_future_failure.{read};do{value:i64:=identity(7_i64).value()!!;print("wrong")}rescue{case e:Error=>print(e.message())};print(read())`, "task\n1\n"},
		{"concrete_future_payload", "", `struct Fault{code:i64};impl Error for Fault{fn message(self:Self)->String{"task"};fn cause(self:Self)->?Error{nil}};failure:=Fault{code:17_i64};fn identity(n:i64)->Future String{spawn do{raise failure}};fn identity(n:bool)->i64{99_i64};fn touch(e:Error)->void{e match{case f:Fault=>{f.code=19_i64},case _=>{}}};fn read()->i64{failure.code}`, `dynimport generic.samples.concrete_future_payload.{touch,read};do{value:i64:=identity(7_i64).value()!!;print("wrong")}rescue{case e:Error=>{print(e.message());touch(e)}};print(read())`, "task\n19\n"},
		{"concrete_future_nominal_failure", "", `struct Box{value:i64};struct Fault{code:i64};impl Error for Fault{fn message(self:Self)->String{"task"};fn cause(self:Self)->?Error{nil}};failure:=Fault{code:17_i64};fn identity(n:i64)->Future Box{spawn do{raise failure}};fn identity(n:bool)->i64{99_i64};fn touch(e:Error)->void{e match{case f:Fault=>{f.code=19_i64},case _=>{}}};fn read()->i64{failure.code}`, `dynimport generic.samples.concrete_future_nominal_failure.{touch,read};do{value:i64:=identity(7_i64).value()!!;print("wrong")}rescue{case e:Error=>{print(e.message());touch(e)}};print(read())`, "task\n19\n"},
		{"concrete_future_nominal_value", "", `struct Box{value:i64};count:=0_i64;fn identity(n:i64)->Future Box{count+=1_i64;spawn do{Box{value:7_i64}}};fn identity(n:bool)->i64{99_i64};fn read()->i64{count}`, `dynimport generic.samples.concrete_future_nominal_value.{read};do{value:i64:=identity(7_i64).value()!!;print("wrong")}rescue{case _:Error=>print("conversion")};print(read())`, "conversion\n1\n"},
		{"concrete_future_returned", "", `struct Fault{code:i64};impl Error for Fault{fn message(self:Self)->String{"task"};fn cause(self:Self)->?Error{nil}};failure:=Fault{code:17_i64};fn identity(n:i64)->Future (!i64){spawn do{returned:!i64:=failure;returned}};fn identity(n:bool)->bool{n};fn touch(e:Error)->void{e match{case f:Fault=>{f.code=19_i64},case _=>{}}};fn read()->i64{failure.code}`, `dynimport generic.samples.concrete_future_returned.{touch,read};print(identity(7_i64).value() or{e=>do{touch(e);e.message()}});print(read())`, "task\n19\n"},
		{"concrete_future_handle_order", `import able.kernel.{Channel}`, `import able.kernel.{Channel};count:=0_i64;gate:Channel i32:=Channel.new(0);fn identity(n:i64)->Future String{count+=1_i64;spawn do{gate.receive();"text"}};fn identity(n:bool)->i64{99_i64};fn read()->i64{count};fn release()->void{gate.send(1);void}`, `dynimport generic.samples.concrete_future_handle_order.{read,release};do{value:Future i64:=identity(7_i64);print("wrong")}rescue{case _:Error=>print("conversion")};print(read());release()`, "conversion\n1\n"},
		{"concrete_open_result", "", `count:=0_i64;fn identity(n:i64){count+=1_i64;dyn.eval(if n>0_i64{"7_i64"}else{"\"text\""})or{e=>raise e}};fn identity(n:bool)->bool{n};fn read()->i64{count}`, `dynimport generic.samples.concrete_open_result.{read};value:i64:=identity(7_i64);print(value);do{other:i64:=identity(-1_i64);print("wrong")}rescue{case _:Error=>print("conversion")};print(read())`, "7\nconversion\n2\n"},
	})
}

func TestDynamicConcreteOverloadSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_37_dynamic_concrete_overloads/main.able", "8\nfalse\n13\nfalse\n4\nargument\n8\n107\n5\n19\n")
}
