package graal

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Static code converts a narrower value to the binding's declared type (spec
// 5.1.3); dynamic code may retype the binding.
var staticSharedComputedWants = map[string]string{
	"downward_width": "i64\ni64\n",
}

func TestSharedComputedStorage(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, source, want string }{
		{"captured_call", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i64{11};fn main(){x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};print(read());x=make();print(read())}`, "true\nfalse\n"},
		{"placeholder_call", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i32{11};fn main(){x:=Stop {};read:=@ || (x match{case _:Stop=>true,case _=>false});print(read(false));x=make();print(read(false))}`, "true\nfalse\n"},
		{"conditional_call", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i64{11};fn choose(flag:bool)->bool{x:=Stop {};if flag{x=make()};x match{case _:Stop=>true,case _=>false}};fn main(){print(choose(false));print(choose(true))}`, "true\nfalse\n"},
		{"captured_alias", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};struct Box{value:i32};fn main(){box:=Box{value:11};x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};print(read());x=box;print(read());box.value=12;print(box.value)}`, "true\nfalse\n12\n"},
		{"declared_later", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};struct Box{value:i32};fn main(){x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};box:=Box{value:11};x=box;print(read())}`, "false\n"},
		{"closure_parameter", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn main(){x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};write:=fn(value:i64)->void{x=value};print(read());write(11);print(read())}`, "true\nfalse\n"},
		{"numeric_call", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i64{11};fn main(){x:=0_i32;read:=fn(){x match {case _:i32=>"i32",case _:i64=>"i64",case _=>"wrong"}};print(read());x=make();print(read())}`, "i32\ni64\n"},
		{"captured_compound", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn main(){x:=0_i32;read:=fn(){x match {case _:i32=>"i32",case _:i64=>"i64",case _=>"wrong"}};print(read());x+=1_i64;print(read())}`, "i32\ni64\n"},
		{"nested_scope", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i64{11};fn main(){if true{x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};print(read());x=make();print(read())}}`, "true\nfalse\n"},
		{"conditional_rhs", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i64{11};fn choose(flag:bool){x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};x=if flag{make()}else{12_i64};print(read())};fn main(){choose(false);choose(true)}`, "false\nfalse\n"},
		{"forward_chain", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};struct Box{value:i32};fn make()->Box{Box{value:11}};fn main(){x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};box:=make();other:=box;x=other;box.value=12;print(read());print(other.value)}`, "false\n12\n"},
		{"nominal_parameter", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};struct Box{value:i32};fn main(){x:=Stop {};read:=fn(){x match {case b:Box=>b.value,case _=>0}};write:=fn(b:Box)->void{x=b};print(read());write(Box{value:13});print(read())}`, "0\n13\n"},
		{"call_argument", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i64{11};fn use(n:i64)->i64{n+1};fn main(){x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};result:=use((x=make()));print(result);print(read())}`, "12\nfalse\n"},
		{"single_effect", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn main(){hits:=0_i64;make:=fn()->i64{hits+=1;11};x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};x=make();print(hits);print(read())}`, "1\nfalse\n"},
		{"declaration_order", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};struct Box{value:i32};fn main(){hits:=0;make:=fn()->Box{hits+=1;Box{value:11}};x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};print(hits);box:=make();print(read());x=box;print(hits);print(read())}`, "0\ntrue\n1\nfalse\n"},
		{"block_versions", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn main(){x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};x=do{tmp:=3_i32;tmp+=5_i64;tmp};print(read());print(x match {case n:i64=>n,case _=>0_i64})}`, "false\n8\n"},
		{"dependency_write", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i64{11};fn main(){other:=3_i32;x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};other=make();x=other;print(read());print(x match {case n:i64=>n,case _=>0_i64})}`, "false\n11\n"},
		{"converted_assignment", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i32{11};fn main(){x:i64:=0;read:=fn()->i64{x};r:=(x=make());print(read());print(r match {case _:i64=>"i64",case _=>"wrong"})}`, "11\ni64\n"},
		{"downward_width", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i32{11};fn main(){x:=3_i64;read:=fn(){x match {case _:i32=>"i32",case _:i64=>"i64",case _=>"wrong"}};print(read());x=make();print(read())}`, "i64\ni32\n"},
		{"repeated_compound", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn main(){x:=0_i32;read:=fn(){x match {case n:i32=>n as i64,case n:i64=>n,case _=>-1_i64}};i:=0;while i < 3 {x+=2_i64;i+=1};print(read())}`, "6\n"},
		{"typed_later", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};struct Box{value:i32};fn main(){x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};box:Box:=Box{value:11};x=box;print(read());box.value=12;print(box.value)}`, "false\n12\n"},
		{"nil_cycle", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->String{"now"};fn main(){x:=nil;read:=fn()->bool{!x};print(read());x=make();print(read());x=nil;print(read())}`, "true\nfalse\ntrue\n"},
		{"overflow_atomic", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn main(){x:=2147483647_i32;read:=fn()->i64{x match {case n:i32=>n as i64,case n:i64=>n}};do{x+=1_i32} rescue {case _=>print("overflow")};print(read());x+=1_i64;print(read())}`, "overflow\n2147483647\n2147483648\n"},
		{"raised_rhs", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i64{raise "failed"};fn main(){x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};do{x=make()} rescue {case _=>print("caught")};print(read())}`, "caught\ntrue\n"},
		{"multiple_writers", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i64{11};fn main(){x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};number:=fn()->void{x=make()};text:=fn(value:String)->void{x=value};print(read());number();print(read());text("now");print(read())}`, "true\nfalse\nfalse\n"},
		{"computed_or_dependency", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->?i64{nil};fn main(){x:=Stop {};read:=fn()->bool{x match{case _:Stop=>true,case _=>false}};rhs:=make() or {7_i64};x=rhs;print(read());print(x match {case n:i64=>n,case _=>-1_i64})}`, "false\n7\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", test.name, dynamic), func(t *testing.T) {
				source := test.source
				if dynamic {
					body := strings.Replace(source, "fn main()", "fn run()", 1)
					quoted, _ := json.Marshal(body)
					source = `fn main(){p:=dyn.def_package("shared.computed")!;p.def(` + string(quoted) + `)!;dynimport shared.computed.{run};run()}`
				}
				want := test.want
				if static, ok := staticSharedComputedWants[test.name]; ok && !dynamic {
					want = static
				}
				if got := runJar(t, graalJava(t), compileJar(t, "shared_computed.able", source)); got != want {
					t.Fatalf("got %q, want %q", got, want)
				}
			})
		}
	}
}

func TestSharedComputedStorageFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_shared_computed_storage/main.able", "true\nfalse\ntrue\nfalse\ntrue\nfalse\ntrue\nfalse\n12\nfalse\ntrue\nfalse\ni32\ni64\ni32\ni64\ntrue\nfalse\nfalse\nfalse\nfalse\n12\n0\n13\n12\nfalse\n1\nfalse\n0\ntrue\n1\nfalse\nfalse\n8\nfalse\n11\n11\ni64\ni64\ni32\n6\nfalse\n12\n")
}
