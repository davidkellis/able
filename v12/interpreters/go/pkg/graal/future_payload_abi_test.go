package graal

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestFuturePayloadABI(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range []struct{ name, source, want string }{
		{"callback", `fn use(f:(Future (void|i64))->i64)->i64{task:=spawn{value:(void|i64):=7_i64;value};f(task)};fn main(){f:=fn(task:Future (i64|void))->i64{(task.value() or {err=>raise err}) match{case n:i64=>n,case void=>0_i64}};print(use(f))}`, "7\n"},
		{"nested_callback", `struct Box T{value:T};fn use(box:Box ((Future ?(void|i64))->i64)){};fn main(){box:=Box{value:fn(task:Future ?(i64|void))->i64{0_i64}};use(box)}`, ""},
		{"views", `fn view(task:Future (void|i64))->Future (void|i64){task};fn main(){count:=0_i64;task:=spawn{count+=1_i64;value:(i64|void):=11_i64;value};alias:=view(task);print(alias.value()!);value:(void|i64):=alias.value()!!;print(value);print(task.value()!);print(count)}`, "11\n11\n11\n1\n"},
		{"void", `fn view(task:Future (void|i64))->Future (void|i64){task};fn main(){task:=spawn{value:(i64|void):=void;value};alias:=view(task);print(alias.value()! match{case void=>"unit",case _:i64=>"wrong"});value:(void|i64):=alias.value()!!;print(value match{case void=>"unit",case _:i64=>"wrong"})}`, "unit\nunit\n"},
		{"await_literal", `fn view(task:Future (void|i64))->Future (void|i64){task};fn main(){task:=spawn{value:(i64|void):=13_i64;value};alias:=view(task);print(await([alias]));print(task.value()!)}`, "13\n13\n"},
		{"await_array", `fn view(tasks:Array (Future (void|i64)))->Array (Future (void|i64)){tasks};fn main(){task:=spawn{value:(i64|void):=17_i64;value};tasks:=[task];alias:=view(tasks);print(await(alias));print((tasks[0] or {err=>raise err}).value()!)}`, "17\n17\n"},
		{"option", `fn show(value:!(?(i64|void))){value match{case nil=>print("nil"),case void=>print("unit"),case n:i64=>print(n),case err:Error=>print(err.message())}};fn view(task:Future ?(void|i64))->Future ?(void|i64){task};fn make(value:?(i64|void))->Future ?(i64|void){spawn{value}};fn main(){for value in [19_i64,void,nil]{task:=view(make(value));show(task.value());show(await([task]));tasks:=[task];show(await(tasks))}}`, "19\n19\n19\nunit\nunit\nunit\nnil\nnil\nnil\n"},
		{"result", `fn show(value:!(void|i64)){value match{case void=>print("unit"),case n:i64=>print(n),case err:Error=>print(err.message())}};struct Broken{detail:String};impl Error for Broken{fn message(self:Self)->String{self.detail};fn cause(self:Self)->?Error{nil}};fn view(task:Future !(void|i64))->Future !(void|i64){task};fn make(value:!(i64|void))->Future !(i64|void){spawn{value}};fn main(){for value in [23_i64,void,Broken{detail:"returned"}]{task:=view(make(value));show(task.value());show(await([task]));tasks:=[task];show(await(tasks))}}`, "23\n23\n23\nunit\nunit\nunit\nreturned\nreturned\nreturned\n"},
		{"mutable_alias", `struct Item{n:i64};fn view(task:Future (void|Item))->Future (void|Item){task};fn main(){item:=Item{n:29_i64};task:=spawn{value:(Item|void):=item;value};alias:=view(task);alias.value()! match{case found:Item=>found.n=31_i64,case void=>0_i64};print(item.n);(await([alias])) match{case found:Item=>found.n=37_i64,case void=>0_i64};print(item.n);task.value()! match{case found:Item=>print(found.n),case void=>print(0_i64)}}`, "31\n37\n37\n"},
		{"handle_union", `fn view(task:Future (void|i64))->Future (void|i64){task};fn main(){task:=spawn{value:(i64|void):=41_i64;value};selected:(Future (void|i64))|String:=view(task);selected match{case h:Future (void|i64)=>print(h.value()!),case _:String=>print(0_i64)}}`, "41\n"},
		{"generic", `fn choose<T>(left:T,right:T)->T{right};fn read(task:Future (void|i64))->i64{(task.value() or {err=>raise err}) match{case n:i64=>n,case void=>0_i64}};fn main(){a:=spawn{value:(i64|void):=43_i64;value};b:=spawn{value:(void|i64):=47_i64;value};print(read(choose(a,b)))}`, "47\n"},
		{"generic_array_alias", `fn choose<T>(left:T,right:T)->T{right};fn change(tasks:Array (Future (void|i64))){tasks[0]=spawn{value:(void|i64):=107_i64;value}};fn main(){a:=spawn{value:(i64|void):=103_i64;value};b:=spawn{value:(void|i64):=109_i64;value};left:=[a];right:=[b];selected:=choose(left,right);change(selected);print((right[0] or {err=>raise err}).value()!);print((left[0] or {err=>raise err}).value()!)}`, "107\n103\n"},
		{"wide_union", `fn view(task:Future (f64|String|i64))->Future (f64|String|i64){task};fn make(value:i64|f64|String)->Future (i64|f64|String){spawn{value}};fn main(){for value in [53_i64,2.5,"text"]{task:=view(make(value));print(task.value()!);print(await([task]))}}`, "53\n53\n2.5\n2.5\ntext\ntext\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", tc.name, dynamic), func(t *testing.T) {
				source := futureABIAsyncMain(tc.source)
				if dynamic {
					quoted, _ := json.Marshal(strings.Replace(source, "fn main()", "fn run()", 1))
					source = `fn main(){p:=dyn.def_package("future.payload.abi")!;p.def(` + string(quoted) + `)!;dynimport future.payload.abi.{run};run()}`
				}
				if got := runJar(t, graalJava(t), compileJar(t, "future_payload_abi.able", source)); got != tc.want {
					t.Fatalf("Future payload ABI: %q, want %q", got, tc.want)
				}
			})
		}
	}
}

func TestFuturePayloadABISharedDynamicHandle(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range []struct{ name, source, want string }{
		{"incoming", `fn main(){task:=spawn{value:(i64|void):=59_i64;value};p:=dyn.def_package("future.incoming")!;p.def("fn read(task:Future (void|i64))->i64{(task.value() or {err=>raise err}) match{case n:i64=>n,case void=>0_i64}}")!;dynimport future.incoming.{read};print(read(task));print(task.value()!)}`, "59\n59\n"},
		{"outgoing", `fn read(task:Future (void|i64))->i64{(task.value() or {err=>raise err}) match{case n:i64=>n,case void=>0_i64}};fn main(){p:=dyn.def_package("future.outgoing")!;p.def("fn make()->Future (i64|void){spawn{value:(i64|void):=61_i64;value}}")!;dynimport future.outgoing.{make};task:Future (void|i64):=make();print(read(task));print(await([task]))}`, "61\n61\n"},
		{"cancellation", `fn view(task:Future (void|i64))->Future (void|i64){task};fn main(){gate:Channel i64:=Channel.new(0);task:=spawn{gate.receive();value:(i64|void):=67_i64;value};alias:=view(task);alias.cancel();print(task.status() match{case Cancelled {}=>true,case _=>false});print(task.value() or {err=>err.message()});print(alias.value() or {err=>err.message()})}`, "true\nFuture cancelled\nFuture cancelled\n"},
		{"scalar_value", `fn main(){p:=dyn.def_package("future.scalar")!;p.def("fn add(a:i64,b:i128,c:f64)->f64{(a as f64)+(b as f64)+c}")!;dynimport future.scalar.{add};a:=spawn{7_i32};b:=spawn{11_u64};c:=spawn{2.5_f32};print(add(a.value()!!,b.value()!!,c.value()!!))}`, "20.5\n"},
		{"scalar_failure", `fn fail()->i64{raise "original"};fn main(){p:=dyn.def_package("future.failure")!;p.def("fn read(a:i64)->i64{a}")!;dynimport future.failure.{read};task:=spawn fail();print(do{read(task.value()!!)}rescue{case err=>err.message()});gate:Channel i64:=Channel.new(0);cancelled:=spawn{gate.receive() or {0_i64}};cancelled.cancel();print(do{read(cancelled.value()!!)}rescue{case err:FutureError=>err.message(),case _=>"wrong"})}`, "original\nFuture cancelled\n"},
		{"task_argument", `fn main(){p:=dyn.def_package("future.order")!;p.def("fn read(a:i64)->i64{a}")!;dynimport future.order.{read};a:=spawn{1_i64};print(do{read(a)}rescue{case err=>err.message()})}`, "Parameter type mismatch for 'a': expected i64, got Future i64: `task.value()` waits for the result of a task\n"},
		{"unit_parameter", `fn main(){p:=dyn.def_package("future.unit")!;p.def("fn read(value:void)->String{\"ready\"}")!;dynimport future.unit.{read};gate:Channel i64:=Channel.new(0);task:=spawn{gate.receive() or {0_i64}};print(read(task));task.cancel()}`, "ready\n"},
		{"redefinition", `fn use()->i64{dynimport future.replace.{make};task:Future (void|i64):=make();(task.value() or {err=>raise err}) match{case n:i64=>n,case void=>0_i64}};fn main(){p:=dyn.def_package("future.replace")!;p.def("fn make()->Future (i64|void){spawn{value:(i64|void):=71_i64;value}}")!;print(use());p.def("fn make()->Future (i32|void){spawn{value:(i32|void):=73_i32;value}}")!;do{use();print("wrong")}rescue{case _=>print("rejected")};p.def("fn make()->Future (i64|void){spawn{value:(i64|void):=79_i64;value}}")!;print(use())}`, "71\nrejected\n79\n"},
		{"argument_redefinition", `fn use(task:Future (i64|void))->i64{dynimport future.arguments.{read};read(task)};fn main(){p:=dyn.def_package("future.arguments")!;p.def("fn read(task:Future (void|i64))->i64{83_i64}")!;task:=spawn{value:(i64|void):=89_i64;value};print(use(task));p.def("fn read(task:Future (void|i32))->i64{97_i64}")!;do{use(task);print("wrong")}rescue{case _=>print("rejected")};p.def("fn read(task:Future (void|i64))->i64{101_i64}")!;print(use(task))}`, "83\nrejected\n101\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, "future_shared_handle.able", futureABIAsyncMain(tc.source))); got != tc.want {
				t.Fatalf("shared Future handle: %q, want %q", got, tc.want)
			}
		})
	}
}

// Await is legal only inside an asynchronous task. Use the same entry shape in
// exact Go/JVM probes, including the runtime-defined versions of these sources.
func futureABIAsyncMain(source string) string {
	if strings.Contains(source, "await ") {
		head, body, found := strings.Cut(source, "fn main(){")
		if !found {
			panic("missing test main")
		}
		source = head + "fn main(){suite:=spawn{" + strings.TrimSuffix(body, "}") + "};suite.value() or {err=>raise err};void}"
	}
	if strings.Contains(source, "Channel") {
		source = "import able.kernel.{Channel}\n" + source
	}
	return source
}

func TestFuturePayloadABIInvariantSignatures(t *testing.T) {
	for _, source := range []string{
		`fn use(task:Future (void|i64)){};fn main(){task:=spawn{value:(i32|void):=7_i32;value};use(task)}`,
		`fn use(task:Future (void|i64)){};fn main(){task:=spawn{value:(i64|bool|void):=7_i64;value};use(task)}`,
		`union A=i64|void;union B=i64|void;fn use(task:Future A){};fn main(){task:=spawn{value:B:=7_i64;value};use(task)}`,
		`fn use(tasks:Array (Future (void|i64))){};fn main(){task:=spawn{value:(i32|void):=7_i32;value};use([task])}`,
	} {
		if _, err := compileSource("invalid_future_abi.able", []byte(source)); err == nil {
			t.Fatalf("invariant Future payload accepted: %s", source)
		}
	}
}

func TestFuturePayloadABISharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/12_21_future_payload_abi/main.able", "7\n11\n11\n11\n1\nunit\nunit\n13\n13\n23\n23\n23\nunit\nunit\nunit\nreturned\nreturned\nreturned\n31\n37\n37\n41\n47\n107\n103\n53\n53\n2.5\n2.5\ntext\ntext\n59\n59\n61\n61\ntrue\nFuture cancelled\nFuture cancelled\n20.5\n7\n11\n11\n11\n1\nunit\nunit\n13\n13\n23\n23\n23\nunit\nunit\nunit\nreturned\nreturned\nreturned\n31\n37\n37\n41\n47\n107\n103\n53\n53\n2.5\n2.5\ntext\ntext\n59\n59\n61\n61\ntrue\nFuture cancelled\nFuture cancelled\n20.5\n")
}
