package graal

import "testing"

func TestDynamicImportedCallableValues(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"ref_native", "", `fn identity(n:i64)->i64{n+1_i64}`, `saved:=identity;print(saved(7_i64))`, "8\n"},
		{"ref_generic", "", dynamicIdentity, `saved:=identity;print(saved(7_i64));print(saved("text"));print(saved(false))`, "7\ntext\nfalse\n"},
		{"ref_overloaded", "", concreteIdentity, `saved:=identity;print(saved(7_i64));print(saved(false))`, "8\nfalse\n"},
		{"ref_explicit", "", dynamicIdentity, `saved:=identity;print(saved<i64>(7));print(saved<u128>(340282366920938463463374607431768211455))`, "7\n340282366920938463463374607431768211455\n"},
		{"ref_namespace", "", dynamicIdentity, `dynimport generic.samples.ref_namespace::ns;saved:=ns.identity;print(saved(7_i64));print(saved(false))`, "7\nfalse\n"},
		{"ref_renamed", "", dynamicIdentity, `dynimport generic.samples.ref_renamed.{identity::alias};saved:=alias;print(saved(7_i64))`, "7\n"},
		{"ref_closure", "", dynamicIdentity, `make:=fn(){identity};saved:=make();print(saved(7_i64));print(saved("text"))`, "7\ntext\n"},
		{"ref_returned", `fn retain(){dynimport generic.samples.ref_returned.{identity};identity}`, dynamicIdentity, `saved:=retain();print(saved(7_i64));print(saved(false))`, "7\nfalse\n"},
		{"ref_array", "", dynamicIdentity, `items:=[identity];saved:=items[0]or{e=>raise e};print(saved(7_i64));print(saved(false))`, "7\nfalse\n"},
	})
}

func TestDynamicImportedCallableReplacement(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"ref_replace", "", dynamicIdentity, `saved:=identity;print(saved(7_i64));p.def("fn identity<T>(v:T)->i64{19_i64}")or{e=>raise e};print(saved(false));p.def("fn identity(v:i64)->i64{23_i64}")or{e=>raise e};print(saved(7_i64));p.def("private fn identity<T>(v:T)->T{v}")or{e=>raise e};do{print(saved(7_i64))}rescue{case _:Error=>print("private")};p.def("fn identity(v:i64)->i64{v+1_i64};fn identity(v:bool)->bool{v}")or{e=>raise e};print(saved(false));print(saved(7_i64))`, "7\n19\n23\nprivate\nfalse\n8\n"},
		{"ref_private", "", `private fn identity(v:Array i64)->String{"private"};fn identity(v:?Array i64)->String{"public"};fn identity(v:bool)->String{"bool"}`, `saved:=identity;print(saved([7_i64]));print(saved(false))`, "public\nbool\n"},
		{"ref_not_generic", "", `count:=0_i64;fn identity(n:i64)->i64{count+=1_i64;n};fn read()->i64{count}`, `dynimport generic.samples.ref_not_generic.{read};saved:=identity;do{print(saved<i64>(7_i64))}rescue{case _:Error=>print("rejected")};print(read());print(saved(7_i64))`, "rejected\n0\n7\n"},
	})
}

func TestDynamicImportedCallableBoundaries(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"ref_absence", "", dynamicIdentity, `saved:=identity;print(saved(void));print(saved(false)or{true});print(saved(nil)or{"missing"})`, "void\nfalse\nmissing\n"},
		{"ref_raise", "", `fn identity<T>(v:T)->T{raise "raised"}`, `saved:=identity;do{saved(7_i64)or{print("wrong")}}rescue{case e:Error=>print(e.message())}`, "raised\n"},
		{"ref_result_order", "", `count:=0_i64;fn identity<T>(v:T)->T{count+=1_i64;v};fn read()->i64{count}`, `dynimport generic.samples.ref_result_order.{read};saved:=identity;do{value:String:=saved(7_i64);print("wrong")}rescue{case _:Error=>print("conversion")};print(read())`, "conversion\n1\n"},
		{"ref_argument_order", "", `count:=0_i64;fn identity(a:i64,b:i64)->i64{count+=1_i64;a+b};fn read()->i64{count}`, `dynimport generic.samples.ref_argument_order.{read};saved:=identity;do{print(saved(do{print("left");"wrong"},do{print("right");7_i64}))}rescue{case _:Error=>print("caller")};print(read())`, "left\nright\ncaller\n0\n"},
		{"ref_future_handle", `import able.kernel.{Channel}`, dynamicIdentity, `saved:=identity;gate:Channel i32:=Channel.new(1);task:Future i64:=spawn do{gate.receive();23_i64};copy:Future i64:=saved<Future i64>(task);print("stored");gate.send(1);print(copy.value())`, "stored\n23\n"},
		{"ref_value_literal", "", `count:=0_i64;fn identity(v:T)->T{count+=1_i64;v};fn read()->i64{count}`, `dynimport generic.samples.ref_value_literal.{read};saved:=identity;do{print(saved(340282366920938463463374607431768211455))}rescue{case _:Error=>print("rejected")};print(read());print(saved(340282366920938463463374607431768211455_u128))`, "rejected\n0\n340282366920938463463374607431768211455\n"},
	})
}

func TestDynamicImportedCallableSpawn(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"ref_spawn", "", concreteIdentity, `saved:=identity;task:=spawn saved(7_i64);print(task.value()or{e=>raise e});other:=spawn saved(false);print(other.value()or{e=>raise e})`, "8\nfalse\n"},
		{"ref_spawn_explicit", "", dynamicIdentity, `saved:=identity;task:=spawn saved<i64>(7);print(task.value()or{e=>raise e})`, "7\n"},
		{"ref_spawn_snapshot", "", concreteIdentity, `saved:=identity;task:=spawn saved(do{p.def("fn identity(n:i64)->i64{107_i64};fn identity(n:bool)->bool{n}")or{e=>raise e};7_i64});print(task.value()or{e=>raise e});print(saved(7_i64))`, "8\n107\n"},
		{"ref_spawn_private", "", dynamicIdentity, `saved:=identity;p.def("private fn identity<T>(n:T)->T{n}")or{e=>raise e};do{task:=spawn saved(do{print("wrong argument");7_i64});print("wrong task")}rescue{case _:Error=>print("caller")}`, "caller\n"},
		{"ref_spawn_argument", "", `fn identity(n:i64)->i64{n}`, `saved:=identity;do{task:=spawn saved(do{print("argument");"wrong"});print("wrong")}rescue{case _:Error=>print("caller")}`, "argument\ncaller\n"},
		{"ref_spawn_raise", "", `fn identity<T>(n:T)->T{raise "raised"}`, `saved:=identity;task:=spawn saved(7_i64);print("submitted");print(task.value()or{e=>text:String:=e.message();text.contains("raised")})`, "submitted\ntrue\n"},
	})
}

func TestDynamicImportedCallableSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_38_dynamic_callable_values/main.able", "7\nfalse\nstored\n8\nfalse\nargument\n8\n107\n")
}
