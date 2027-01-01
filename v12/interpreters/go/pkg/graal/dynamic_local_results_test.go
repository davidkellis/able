package graal

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestDynamicLocalResultBindings(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range []struct{ name, definition, replacement, run, checks, want string }{
		{"inferred", `private fn helper(){10_i64}`, `private fn helper(){100_i64}`, `helper()+n`, `print(saved(1_i64))`, "11\n101\n102\n"},
		{"nominal", `struct Box {value:i64};private fn helper()->Box {Box{value:10_i64}}`, `private fn helper()->Box {Box{value:100_i64}}`, `helper().value+n`, `print(saved(1_i64))`, "11\n101\n102\n"},
		{"inferred_nominal", `struct Box {value:i64};private fn helper(){Box{value:10_i64}}`, `private fn helper(){Box{value:100_i64}}`, `item:=helper();item.value+n`, `print(saved(1_i64))`, "11\n101\n102\n"},
		{"nominal_method", `struct Box {value:i64};methods Box{fn read(self:Self)->i64{self.value}};private fn helper()->Box {Box{value:10_i64}}`, `private fn helper()->Box {Box{value:100_i64}}`, `helper().read()+n`, `print(saved(1_i64))`, "11\n101\n102\n"},
		{"array", `private fn helper()->Array i64 {[10_i64]}`, `private fn helper()->Array i64 {[100_i64]}`, `items:=helper();(items[0] or {err=>raise err})+n`, `print(saved(1_i64))`, "11\n101\n102\n"},
		{"future", `private fn helper()->Future i64 {spawn{10_i64}}`, `private fn helper()->Future i64 {spawn{100_i64}}`, `task:=helper();(task.value() or {err=>raise err})+n`, `print(saved(1_i64))`, "11\n101\n102\n"},
		{"inferred_future", `private fn helper(){spawn{10_i64}}`, `private fn helper(){spawn{100_i64}}`, `task:=helper();(task.value() or {err=>raise err})+n`, `print(saved(1_i64))`, "11\n101\n102\n"},
		{"future_direct", `private fn helper()->Future i64 {spawn{10_i64}}`, `private fn helper()->Future i64 {spawn{100_i64}}`, `(helper().value() or {err=>raise err})+n`, `print(saved(1_i64))`, "11\n101\n102\n"},
		{"callback", `private fn helper()->(i64->i64){fn(n:i64)->i64{10_i64+n}}`, `private fn helper()->(i64->i64){fn(n:i64)->i64{100_i64+n}}`, `callback:=helper();callback(n)`, `print(saved(1_i64))`, "11\n101\n102\n"},
		{"interface", `interface Read {fn read(self:Self)->i64};struct Box {value:i64};impl Read for Box{fn read(self:Self)->i64{self.value}};private fn helper()->Read {Box{value:10_i64}}`, `private fn helper()->Read {Box{value:100_i64}}`, `item:=helper();item.read()+n`, `print(saved(1_i64))`, "11\n101\n102\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial, _ := json.Marshal(tc.definition + `;fn run(n:i64)->i64{` + tc.run + `}`)
			replacement, _ := json.Marshal(tc.replacement)
			source := fmt.Sprintf(`fn main(){p:=dyn.def_package("local.results.%s")!;p.def(%s)!;dynimport local.results.%s.{run};saved:(i64->i64):=run();print(saved(1_i64));p.def(%s)!;%s;print(run(2_i64))}`, tc.name, initial, tc.name, replacement, tc.checks)
			if got := runJar(t, graalJava(t), compileJar(t, "local_results.able", source)); got != tc.want {
				t.Fatalf("live result: %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDynamicLocalResultAliasesAndPendingHandles(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	initial := `struct Box {value:i64};item:=Box{value:7_i64};gate:=__able_channel_new(2)
 private fn helper()->Box{item}
 private fn task()->Future i64{spawn{__able_channel_receive(gate);11_i64}}
 fn read()->Box{helper()};fn pending()->Future i64{task()};fn release()->void{__able_channel_send(gate,1_i64)}
 fn exercise()->void{
 a:=read();old:Future i64:=pending()
 print(old.status() match {case Pending=>true,case _=>false})
 p:=dyn.package("local.result.aliases")!
 p.def("private fn helper()->Box{item.value=13_i64;item};private fn task()->Future i64{spawn{__able_channel_receive(gate);17_i64}}")!
 b:=read();print(a.value);b.value=19_i64;print(a.value)
 current:Future i64:=pending();print(current.status() match {case Pending=>true,case _=>false})
 release();release();print(old.value() or{err=>raise err});print(current.value() or{err=>raise err})
 }`
	quoted, _ := json.Marshal(initial)
	source := `fn main(){p:=dyn.def_package("local.result.aliases")!;p.def(` + string(quoted) + `)!;dynimport local.result.aliases.{exercise};exercise()}`
	if got := runJar(t, graalJava(t), compileJar(t, "local_result_aliases.able", source)); got != "true\n13\n19\ntrue\n11\n17\n" {
		t.Fatalf("alias/handle: %q", got)
	}
}

func TestDynamicLocalResultReplacementRepair(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){p:=dyn.def_package("local.result.repair")!
 p.def("struct Box{value:i64};private fn helper()->Box{Box{value:7_i64}};fn read()->i64{item:Box:=helper();item.value}")!
 dynimport local.result.repair.{read};print(read())
 p.def("private fn helper()->String{\"wrong\"}")!
 do{print(read())}rescue{case _:Error=>print("rejected")}
 p.def("private fn helper()->Box{Box{value:23_i64}}")!;print(read())
 do{dynimport local.result.repair.{helper};helper()}rescue{case _:Error=>print("private")}
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "local_result_repair.able", source)); got != "7\nrejected\n23\nprivate\n" {
		t.Fatalf("replacement repair: %q", got)
	}
}

func TestDynamicLocalResultStatefulReplacementInvalidatesAndRepairs(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	initial := `struct Box{value:i64};seed:=7_i64
 private fn helper()->Box{Box{value:seed}}
 fn exercise()->void{
 item:Box:=helper();print(item.value)
 p:=dyn.package("local.result.removal")!
 p.def("private fn unrelated()->i64{1_i64}")!
 item=helper();print(item.value)
 p.def("private fn helper<T>(value:T)->Box{Box{value:11_i64}}")!
 do{item=helper();print("wrong")}rescue{case _:Error=>print("rejected")}
 p.def("private fn helper()->Box{Box{value:13_i64}}")!
 item=helper();print(item.value)
 }`
	quoted, _ := json.Marshal(initial)
	source := `fn main(){p:=dyn.def_package("local.result.removal")!;p.def(` + string(quoted) + `)!;dynimport local.result.removal.{exercise};exercise()}`
	if got := runJar(t, graalJava(t), compileJar(t, "local_result_removal.able", source)); got != "7\n7\nrejected\n13\n" {
		t.Fatalf("stateful replacement: %q", got)
	}
}

func TestDynamicLocalResultStagedInitializers(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){p:=dyn.def_package("local.result.staging")!
 p.def("struct Box{value:i64};private fn helper(){Box{value:7_i64}};item:Box:=helper();fn old()->i64{item.value};fn read()->i64{current:Box:=helper();current.value}")!
 dynimport local.result.staging.{old,read};print(old());print(read())
 p.def("private fn helper(){Box{value:11_i64}};next:Box:=helper();fn next_value()->i64{next.value}")!
 dynimport local.result.staging.{next_value};print(old());print(read());print(next_value())
 failed:=p.def("private fn helper(){Box{value:17_i64}};broken:i64:=1_i64//0_i64")
 print(failed match{case _:Error=>"rejected",case _=>"wrong"});print(read());print(old())
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "local_result_staging.able", source)); got != "7\n7\n7\n11\n11\nrejected\n11\n7\n" {
		t.Fatalf("staged results: %q", got)
	}
}

func TestDynamicLocalResultSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_31_dynamic_helper_results/main.able", "11\n101\n102\n11\n101\n102\n11\n101\n102\n")
}

// An unused rescue around an open Option/Result local call links an encoded
// value; the call-site name must not carry the result's JVM descriptor.
func TestDynamicLocalOutcomeResultsInsideRescue(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range []struct{ name, ret, value string }{
		{"u8", "!u8", "7_u8"}, {"i32", "!i32", "7"}, {"string", "!String", `"s"`},
		{"bytes", "!Array u8", "[7_u8]"}, {"option", "?u8", "7_u8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(`struct Fault{};impl Error for Fault{fn message(self:Self)->String{"fault"};fn cause(self:Self)->?Error{nil}}
 fn f()->` + tc.ret + `{` + tc.value + `};fn bad()->` + tc.ret + `{raise Fault{}}
 fn run()->void{do{f() or{}} rescue{case _=>print("bad")};do{bad() or{}} rescue{case err:Error=>print(err.message())};print("ok")}`)
			source := fmt.Sprintf(`fn main(){p:=dyn.def_package("local.rescue.%s")!;p.def(%s)!;dynimport local.rescue.%s.{run};run()}`, tc.name, body, tc.name)
			if got := runJar(t, graalJava(t), compileJar(t, "local_rescue.able", source)); got != "fault\nok\n" {
				t.Fatalf("rescued local outcome: %q", got)
			}
		})
	}
}
