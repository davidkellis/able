package graal

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestMethodParameterInference(t *testing.T) {
	java := graalJava(t)
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range []struct{ name, source, want string }{
		{"instance", `struct Box {value:i64}
methods Box {fn keep(self:Self,value){value}}
fn main(){b:=Box{value:7_i64};print(b.keep(9_i64));print(b.keep("word"));print(keep(b,true))}`, "9\nword\ntrue\n"},
		{"static", `struct Box {value:i64}
methods Box {fn create(value)->Self{Self{value:value}}}
fn main(){print(Box.create(11_i64).value)}`, "11\n"},
		{"explicit", `struct Box {value:i64}
methods Box {fn pick<T>(self:Self,value:T,extra){extra}}
fn main(){b:=Box{value:7_i64};print(b.pick<i32>(3_i32,"extra"));print(pick<i64>(b,4_i64,true))}`, "extra\ntrue\n"},
		{"unbound", `struct Box T {value:T}
methods Box T {fn pick<U>(self:Self,value:U,extra){extra}}
fn main(){f:=pick;print(f<String>(Box{value:7_i64},"chosen",11_i64));print(f<i32>(Box{value:false},3_i32,"last"))}`, "11\nlast\n"},
		{"partial", `struct Box {value:i64}
methods Box {fn pick<T>(self:Self,value:T,extra){extra}}
fn main(){b:=Box{value:7_i64};f:String->String:=b.pick<i32>(3_i32);print(f("partial"))}`, "partial\n"},
		{"generic_static", `struct Box T {value:T}
methods Box T {fn create<U>(value:T,extra)->Self{Self{value:value}}}
fn main(){print(Box.create<i64,String>(11_i64,true).value)}`, "11\n"},
		{"shorthand_handle", `struct Box {value:i64}
methods Box {fn #keep(value){value}}
fn main(){b:=Box{value:7_i64};task:=spawn{13_i64};alias:=b.keep(task);print(alias);print(alias.value());print(b.keep("again"))}`, "[future]\n13\nagain\n"},
		{"bound_context", `struct Box {value:i64}
methods Box {fn keep(self:Self,value){value}}
fn main(){b:=Box{value:7_i64};f:(i64->i64):=b.keep;print(f(19_i64))}`, "19\n"},
		{"factory_receiver", `struct Box T {value:?T}
methods Box T {
 fn empty()->Self{Self{value:nil}}
 fn keep<U>(self:Self,value:T,extra){extra}
}
fn main(){print(Box.empty().keep<i64>(7_i32,"receiver"))}`, "receiver\n"},
		{"copied_factory", `struct Box T {value:T}
methods Box T {fn create<U>(value:T,extra)->Self{Self{value:value}}}
fn main(){factory:=Box;print(factory.create<i64,String>(23_i64,true).value)}`, "23\n"},
		{"result_context", `struct Box T {value:T}
methods Box T {fn create(value)->Self{Self{value:value}}}
fn main(){b:Box i64:=Box.create(29_i32);print(b.value)}`, "29\n"},
		{"effect_order", `struct Box {value:i64}
methods Box {fn #keep(value){#value+=1;value}}
fn receiver(b:Box)->Box{print("receiver");b}
fn argument()->i64{print("argument");31_i64}
fn main(){b:=Box{value:7_i64};print(receiver(b).keep(argument()));print(b.value)}`, "receiver\nargument\n31\n8\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", tc.name, dynamic), func(t *testing.T) {
				source := tc.source
				if dynamic {
					quoted, _ := json.Marshal(strings.Replace(source, "fn main()", "fn run()", 1))
					source = `fn main(){p:=dyn.def_package("inferred.methods")!;p.def(` + string(quoted) + `)!;dynimport inferred.methods.{run};run()}`
				}
				if got := runJar(t, java, compileJar(t, "method_parameters.able", source)); got != tc.want {
					t.Fatalf("method inference: %q, want %q", got, tc.want)
				}
			})
		}
	}
}

func TestMethodParameterInferenceRejectsExplicitSyntheticArguments(t *testing.T) {
	for _, call := range []string{
		`b.keep<i64>(3_i64)`,
		`b.pick<i32,String>(3_i32,"extra")`,
		`f:=pick;f<i32,String>(b,3_i32,"extra")`,
		`partial:(String->String):=b.pick<i32,String>(3_i32)`,
	} {
		source := `struct Box {value:i64}
methods Box {fn keep(self:Self,value){value};fn pick<T>(self:Self,value:T,extra){extra}}
fn main(){b:=Box{value:7_i64};` + call + `}`
		if _, err := compileSource("invalid_method_arguments.able", []byte(source)); err == nil {
			t.Fatalf("accepted explicit synthetic argument: %s", call)
		}
	}
}

func TestMethodParameterInferencePreservesImportedConstraints(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"values.able": `package values
interface Mark {fn mark(self:Self)->String}
struct Box T {value:T}
private fn home()->String{"home"}
methods Box T where T:Mark {
 fn keep<U>(self:Self,value:U,extra){print(home());print(self.value.mark());extra}
}`,
		"main.able": `import collisions.values.{Box,Mark,keep::select}
impl Mark for i32 {fn mark(self:Self)->String{"mark"}}
fn main(){b:=Box{value:7_i32};print(b.select<String>("first",37_i64));f:=select;print(f<i64>(b,3_i64,"last"))}`,
	})
	runImplementationEntry(t, entry, "home\nmark\n37\nhome\nmark\nlast\n")
	source := `interface Mark {fn mark(self:Self)->String}
struct Box T {value:T}
methods Box T where T:Mark {fn keep(self:Self,value){value}}
fn main(){b:=Box{value:true};print(b.keep(3_i64))}`
	if _, err := compileSource("missing_method_constraint.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("missing owner constraint: %v", err)
	}
}

func TestMethodParameterInferenceFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/07_20_method_parameter_inference/main.able", "9\nword\ntrue\nextra\ntrue\n11\nlast\npartial\n23\n31\n8\n13\n9\nword\ntrue\nextra\ntrue\n11\nlast\npartial\n23\n31\n8\n13\n")
}
