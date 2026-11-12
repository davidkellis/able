package graal

import (
	"strconv"
	"testing"
)

type dynamicGenericTest struct{ name, head, declaration, body, want string }

func runDynamicGenericTests(t *testing.T, cases []dynamicGenericTest) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			path := "generic.samples." + tc.name
			source := tc.head + `
fn main()->void{
 p:=dyn.def_package("` + path + `")or{e=>raise e}
 p.def(` + strconv.Quote(tc.declaration) + `)or{e=>raise e}
 dynimport ` + path + `.{identity}
 ` + tc.body + `
}`
			if got := runJar(t, graalJava(t), compileJar(t, "generic_export_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("generic export: got %q, want %q", got, tc.want)
			}
		})
	}
}

const dynamicIdentity = `fn identity<T>(value:T)->T{value}`

func TestDynamicGenericExportScalarResults(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"scalars", "", dynamicIdentity, `print(identity(7_i8));print(identity(13_u64));print(identity(1.5_f32));print(identity(false));print(identity('π'));print(identity("text"))`, "7\n13\n1.5\nfalse\nπ\ntext\n"},
		{"literals", "", dynamicIdentity, `print(identity<i64>(7));print(identity<u64>(18446744073709551615));print(identity(-7));print(identity(7));print(identity<u128>(340282366920938463463374607431768211455))`, "7\n18446744073709551615\n-7\n7\n340282366920938463463374607431768211455\n"},
		{"void_nil", "", dynamicIdentity, `print(identity<void>(void));print(identity(void));print(identity<nil>(nil))`, "void\nvoid\nnil\n"},
		{"alias", `type Number=i64`, dynamicIdentity, `print(identity<Number>(7));value:Number:=identity(13_i64);print(value)`, "7\n13\n"},
		{"return_context", "", `fn identity<T>()->Array T{[]}`, `values:Array i64:=identity();print(values.length)`, "0\n"},
		{"implicit_parameters", "", `fn identity(value:T)->T{value}`, `print(identity(7_i64));print(identity("text"))`, "7\ntext\n"},
	})
}

func TestDynamicGenericExportNominalSharing(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"array", "", dynamicIdentity, `items:=[7_i64];again:Array i64:=identity(items);again[0]=13_i64;print(items[0]or{e=>raise e})`, "13\n"},
		{"nominal", `struct Box{value:i64}`, dynamicIdentity, `item:=Box{value:7_i64};again:Box:=identity(item);again.value=13_i64;print(item.value)`, "13\n"},
		{"family", `struct Box T{value:T}`, dynamicIdentity, `item:Box i64:=Box{value:7_i64};again:Box i64:=identity(item);again.value=13_i64;print(item.value)`, "13\n"},
		{"named_union", `union Choice = i64 | String`, dynamicIdentity, `item:Choice:=7_i64;again:Choice:=identity(item);print(again match{case n:i64=>n,case _=>0_i64})`, "7\n"},
	})
}

func TestDynamicGenericExportStateAndReplacement(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"public_after_private", "", `private fn identity<T>(v:Array T)->String{"private"};fn identity<T>(v:T)->String{"public"}`, `print(identity([7_i64]));print(identity(7_i64))`, "public\npublic\n"},
		{"private_after_public", "", `fn identity<T>(v:T)->String{"public"};private fn identity<T>(v:Array T)->String{"private"}`, `print(identity([7_i64]));print(identity(7_i64))`, "public\npublic\n"},
		{"private_helper", "", `private fn secret<T>(v:T)->T{v};fn identity<T>(v:T)->T{secret(v)}`, `print(identity(7_i64))`, "7\n"},
		{"stateful", "", `count:=0_i64;fn identity<T>(v:T)->T{count+=1_i64;v};fn read()->i64{count}`, `dynimport generic.samples.stateful.{read};print(identity(7_i64));print(read());print(identity("text"));print(read());p.def("fn unrelated()->void{}")or{e=>raise e};print(identity(11_i64));print(read())`, "7\n1\ntext\n2\n11\n3\n"},
		{"replacement", `fn observe()->i64{dynimport generic.samples.replacement.{identity};identity(7_i64)}`, dynamicIdentity, `print(observe());p.def("fn identity<T>(v:T)->i64{19_i64}")or{e=>raise e};print(observe());p.def("fn identity(v:i64)->i64{23_i64}")or{e=>raise e};print(observe());p.def("fn identity<T>(v:T)->T{v}")or{e=>raise e};print(observe())`, "7\n19\n23\n7\n"},
		{"privacy", `fn observe()->i64{dynimport generic.samples.privacy.{identity};identity(7_i64)}`, dynamicIdentity, `print(observe());p.def("private fn identity<T>(v:T)->T{v}")or{e=>raise e};do{print(observe())}rescue{case _:Error=>print("private")};p.def("fn identity<T>(v:T)->i64{11_i64}")or{e=>raise e};print(observe())`, "7\nprivate\n11\n"},
	})
}

func TestDynamicGenericExportOpenArguments(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"open_scalars", `fn echo(source:String){dynimport generic.samples.open_scalars.{identity};value:=dyn.eval(source)or{e=>raise e};identity(value)}`, dynamicIdentity, `print(echo("7_i8"));print(echo("false"));print(echo("7_i8"))`, "7\nfalse\n7\n"},
		{"open_conflict", "", `fn identity<T>(a:T,b:T)->T{a}`, `a:=dyn.eval("7_i64")or{e=>raise e};b:=dyn.eval("\"text\"")or{e=>raise e};for same in [false,true]{other:=if same{a}else{b};do{print(identity(a,other))}rescue{case _:Error=>print("rejected")}}`, "rejected\n7\n"},
		{"open_unit", "", dynamicIdentity, `a:=dyn.eval("nil")or{nil};print(identity(a));b:=dyn.eval("void")or{e=>raise e};print(identity(b))`, "nil\nvoid\n"},
		{"open_nominal", "", `struct Box{value:i64};fn make()->Box{Box{value:7_i64}};fn identity<T>(v:T)->T{v}`, `dynimport generic.samples.open_nominal.{make};a:=make();b:=identity(a);b.value=13_i64;print(a.value)`, "13\n"},
		{"future_handle", `import able.kernel.{Channel}`, dynamicIdentity, `gate:Channel i32:=Channel.new(1);task:Future i64:=spawn do{gate.receive();23_i64};copy:Future i64:=identity<Future i64>(task);print("stored");gate.send(1);print(copy.value())`, "stored\n23\n"},
	})
}

func TestDynamicGenericExportContractFailures(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"width_widening", "", dynamicIdentity, `do{print(identity<i64>(7_i32))}rescue{case _:Error=>print("rejected")}`, "7\n"},
		{"width_rejection", "", dynamicIdentity, `do{print(identity<i64>(7_u64))}rescue{case _:Error=>print("rejected")}`, "rejected\n"},
		{"constraint_rejection", "", `interface View{fn view(self:Self)->i64};fn identity<T:View>(v:T)->T{v}`, `do{print(identity(7_i64))}rescue{case _:Error=>print("rejected")}`, "rejected\n"},
		{"type_arity", "", dynamicIdentity, `do{print(identity<i64,String>(7_i64))}rescue{case _:Error=>print("rejected")}`, "rejected\n"},
		{"value_arity", "", dynamicIdentity, `do{print(identity(7_i64,9_i64))}rescue{case _:Error=>print("rejected")}`, "rejected\n"},
		{"raised", "", `fn identity<T>(v:T)->T{raise "raised"}`, `do{print(identity(7_i64)or{"wrong"})}rescue{case e:Error=>print(e.message())}`, "raised\n"},
		{"returned", "", `struct Fault{code:i64};impl Error for Fault{fn message(self:Self)->String{"fault"};fn cause(self:Self)->?Error{nil}};failure:=Fault{code:17_i64};fn identity<T>(v:T)->!T{failure};fn touch(e:Error)->void{e match{case f:Fault=>{f.code=19_i64},case _=>{}}};fn inspect()->i64{failure.code}`, `dynimport generic.samples.returned.{touch,inspect};failure:=identity(7_i64);failure or{e=>touch(e)};print(inspect());print(failure or{e=>e.message()})`, "19\nfault\n"},
	})
}

func TestGenericVoidTypeArgument(t *testing.T) {
	source := `fn identity<T>(v:T)->T{v};fn main()->void{print(identity<void>(void));print(identity(void));print(identity<nil>(nil))}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_void_argument.able", source)); got != "void\nvoid\nnil\n" {
		t.Fatalf("generic void identity: %q", got)
	}
}

func TestDynamicBareCompletionHandler(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main()->void{
 p:=dyn.def_package("generic.handler")or{e=>raise e}
 p.def("struct Fault{code:i64};impl Error for Fault{fn message(self:Self)->String{\"fault\"};fn cause(self:Self)->?Error{nil}};failure:=Fault{code:17_i64};fn problem()->Fault{failure};fn touch(e:Error)->void{e match{case f:Fault=>{f.code=19_i64},case _=>{}}};fn inspect()->i64{failure.code};fn value()->i64{7_i64}")or{e=>raise e}
 dynimport generic.handler.{problem,touch,inspect,value}
 completion:!void:=value();print(completion==void)
 assigned:=(completion=problem());assigned or{e=>touch(e)}
 print(inspect());print(completion match{case _:Error=>true,case _=>false})
 completion=value();print(completion==void)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "bare_completion_handler.able", source)); got != "true\n19\ntrue\ntrue\n" {
		t.Fatalf("bare handler result: %q", got)
	}
}

func TestDynamicGenericSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_36_dynamic_generic_exports/main.able", "7\ntext\n13\n19\ntrue\nfalse\n6\n23\n6\n")
}

func TestDynamicGenericConcurrentSpecialization(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `import able.kernel.{Channel}
fn main()->void{
 p:=dyn.def_package("generic.concurrent")or{e=>raise e}
 p.def("fn identity<T>(value:T)->T{value}")or{e=>raise e}
 dynimport generic.concurrent.{identity}
 gate:Channel i32:=Channel.new(4)
 a:Future i64:=spawn do{gate.receive();identity(7_i64)}
 b:Future String:=spawn do{gate.receive();identity("text")}
 c:Future bool:=spawn do{gate.receive();identity(false)}
 d:Future char:=spawn do{gate.receive();identity('π')}
 gate.send(1);gate.send(1);gate.send(1);gate.send(1)
 print(a.value());print(b.value());print(c.value());print(d.value())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "concurrent_generic_specialization.able", source)); got != "7\ntext\nfalse\nπ\n" {
		t.Fatalf("concurrent specialization: %q", got)
	}
}
