package graal

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestSharedPatternStorage(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, source, want string }{
		{"array_capture", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i64{11};fn main(){[x]:=[Stop {}];read:=fn()->bool{!x};print(read());x=make();print(read())}`, "true\nfalse\n"},
		{"struct_capture", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};struct Holder{value:Stop};fn make()->i64{11};fn main(){Holder{value::x}:=Holder{value:Stop {}};read:=fn()->bool{!x};print(read());x=make();print(read())}`, "true\nfalse\n"},
		{"nested_array", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i64{11};fn main(){[[x]]:=[[Stop {}]];read:=fn()->bool{!x};print(read());x=make();print(read())}`, "true\nfalse\n"},
		{"numeric_pattern", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn main(){[x]:=[0_i32];read:=fn(){x match{case _:i32=>"i32",case _:i64=>"i64",case _=>"wrong"}};print(read());x+=1_i64;print(read())}`, "i32\ni64\n"},
		{"pattern_dependency", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};struct Holder{value:i64};fn main(){x:=Stop {};read:=fn()->bool{!x};Holder{value::rhs}:=Holder{value:11_i64};x=rhs;print(read())}`, "false\n"},
		{"rest_capture", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn main(){[head,...tail]:=[Stop {}];read:=fn()->bool{tail match{case _:String=>true,case _=>false}};print(read());tail="now";print(read())}`, "false\ntrue\n"},
		{"option_initial", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->?i32{nil};fn main(){x:=make();read:=fn()->bool{!x};print(read());x="now";print(read())}`, "true\nfalse\n"},
		{"union_initial", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make(flag:bool)->i32|String{if flag{3_i32}else{"old"}};fn main(){x:=make(false);read:=fn()->bool{!x};print(read());x=false;print(read())}`, "false\ntrue\n"},
		{"typed_array", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i32{11};fn main(){[x:i64]:=[0_i64];read:=fn()->i64{x};r:=(x=make());print(read());print(r match{case _:i64=>"i64",case _=>"wrong"})}`, "11\ni64\n"},
		{"typed_struct", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};struct Holder{value:i64};fn make()->i32{11};fn main(){Holder{value::x:i64}:=Holder{value:0_i64};read:=fn()->i64{x};r:=(x=make());print(read());print(r match{case _:i64=>"i64",case _=>"wrong"})}`, "11\ni64\n"},
		{"pattern_write", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn main(){[x]:=[0_i32];read:=fn()->i64{x match{case n:i32=>n as i64,case n:i64=>n}};src:=[7_i64];r:=([x]=src);print(read());src[0]=9_i64;print(((r or {[0_i64]})[0]) or {0_i64})}`, "7\n9\n"},
		{"failed_write", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn main(){[a,b]:=[0_i32,0_i32];read:=fn()->i64{(a+b) as i64};if [a,b]=[9_i64]{print("wrong")}else{print("miss")};print(read())}`, "miss\n0\n"},
		{"mixed_declaration", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn main(){[a]:=[Stop {}];read:=fn()->bool{!a};print(read());[a,b]:=[11_i64,12_i64];print(read());print(b)}`, "true\nfalse\n12\n"},
		{"raised_pattern_rhs", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->Array i64{raise "failed"};fn main(){[x]:=[Stop {}];read:=fn()->bool{!x};do{[x]=make()} rescue{case _=>print("caught")};print(read())}`, "caught\ntrue\n"},
		{"undefined_pattern", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn empty()->Array i32{[]};fn main(){[x]:=empty();read:=fn()->i64{x match{case n:i32=>n as i64,case n:i64=>n}};do{print(read())}rescue{case _=>print("unbound")};x=11_i64;print(read())}`, "unbound\n11\n"},
		{"rest_alias", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};struct Box{value:i32};fn main(){second:=Box{value:2};src:=[Box{value:1},second];[head,...tail]:=src;read:=fn()->i32{tail match{case xs:Array Box=>(xs[0] or {Box{value:0}}).value,case _=>-1}};print(read());second.value=7;print(read());tail="done";print(read())}`, "2\n7\n-1\n"},
		{"stack_prefix", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn use(prefix:i64,tail:Array i32)->i64{prefix+((tail[0] or {0_i32}) as i64)};fn main(){print(use(100_i64,do{[head,...rest]:=[1_i32,2_i32];rest}))}`, "102\n"},
		{"option_pattern", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make(present:bool)->?i32{if present{7_i32}else{nil}};fn run_case(present:bool){x:=make(present);read:=fn()->String{x match{case nil=>"nil",case n:i32=>` + "`" + `n${n}` + "`" + `,case s:String=>s,case _=>"wrong"}};print(read());x="now";print(read())};fn main(){run_case(false);run_case(true)}`, "nil\nnow\nn7\nnow\n"},
		{"result_pattern", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make(fail:bool)->!i32{if fail{Stop {}}else{7_i32}};fn run_case(fail:bool){x:=make(fail);read:=fn()->String{x match{case _:Stop=>"error",case n:i32=>` + "`" + `n${n}` + "`" + `,case s:String=>s,case _=>"wrong"}};print(read());x="now";print(read())};fn main(){run_case(false);run_case(true)}`, "n7\nnow\nerror\nnow\n"},
		{"option_width", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->?i64{7_i64};fn small()->?i32{11_i32};fn main(){x:=make();read:=fn()->String{x match{case _:i32=>"i32",case _:i64=>"i64",case _=>"wrong"}};print(read());x=small();print(read())}`, "i64\ni32\n"},
		{"union_width", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn make()->i64|String{7_i64};fn small()->i32{11_i32};fn main(){x:=make();read:=fn()->String{x match{case _:i32=>"i32",case _:i64=>"i64",case _=>"wrong"}};print(read());x=small();print(read())}`, "i64\ni32\n"},
		{"forward_array_dependency", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn main(){x:=Stop {};read:=fn()->bool{!x};[rhs]:=[11_i64];x=rhs;print(read())}`, "false\n"},
		{"loop_lifetime", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn main(){a:=fn(n:i64)->i64{-1_i64};b:=fn(n:i64)->i64{-1_i64};i:=0;for seed in [1_i32,2_i32]{[value]:=[seed];read:=fn(extra:i64)->i64{(value match{case n:i32=>n as i64,case n:i64=>n})+extra};value+=10_i64;if i==0{a=read}else{b=read};i+=1};print(a(0));print(b(0));print(a(0))}`, "11\n12\n11\n"},
		{"result_alias", `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};struct Issue{text:String};impl Error for Issue{fn message(self:Self)->String{self.text};fn cause(self:Self)->?Error{nil}};fn make(issue:Issue)->!i32{issue};fn main(){issue:=Issue{text:"first"};x:=make(issue);read:=fn()->String{x match{case e:Issue=>e.text,case _=>"other"}};print(read());issue.text="changed";print(read());x=false;print(read())}`, "first\nchanged\nother\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", test.name, dynamic), func(t *testing.T) {
				source := test.source
				if dynamic {
					body := strings.Replace(source, "fn main()", "fn run()", 1)
					quoted, _ := json.Marshal(body)
					source = `fn main(){p:=dyn.def_package("shared.patterns")!;p.def(` + string(quoted) + `)!;dynimport shared.patterns.{run};do{run()}rescue{case _:Error=>print("raised")}}`
				}
				want := test.want
				if static, ok := staticSharedPatternWants[test.name]; ok && !dynamic {
					want = static
				}
				if raised, ok := dynamicSharedPatternWants[test.name]; ok && dynamic {
					want = raised
				}
				if got := runJar(t, graalJava(t), compileJar(t, "shared_pattern.able", source)); got != want {
					t.Fatalf("got %q, want %q", got, want)
				}
			})
		}
	}
}

// Static code converts a narrower value to the binding's declared type (spec
// 5.1.3); dynamic code may retype the binding.
var staticSharedPatternWants = map[string]string{
	"option_width": "i64\ni64\n",
	"union_width":  "i64\ni64\n",
}

// Dynamic code raises at an unconditional declaration whose pattern fails
// (spec 5.3), so these cases stop at that statement.
var dynamicSharedPatternWants = map[string]string{
	"undefined_pattern": "raised\n",
}

func TestSharedPatternStorageFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_shared_pattern_storage/main.able", "102\ni64\ni64\ni64\ni64\ntrue\nfalse\ntrue\nfalse\ntrue\nfalse\ni32\ni64\nfalse\nfalse\ntrue\ntrue\nfalse\nfalse\ntrue\n11\ni64\n11\ni64\n7\n9\nmiss\n0\ntrue\nfalse\n12\ncaught\ntrue\n2\n7\n-1\n102\nnil\nnow\nn7\nnow\nn7\nnow\nerror\nnow\ni64\ni32\ni64\ni32\nfalse\n11\n12\n11\nfirst\nchanged\nother\n")
}

func TestDynamicPatternUsesLoopBinding(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := checkedAssignmentProgram("loop_pattern", `fn run() {
  read := fn() -> i64 { 0_i64 }
  for seed in [1_i32, 2_i32] {
    [value] := [seed]
    read = fn() -> i64 {
      value match { case n: i32 => n as i64, case n: i64 => n }
    }
    value += 10_i64
  }
  print(read())
}`)
	if got := runJar(t, graalJava(t), compileJar(t, "loop_pattern.able", source)); got != "12\n" {
		t.Fatalf("got %q, want 12", got)
	}
}

func TestDynamicPatternArrayWithUndefinedElementRaises(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := checkedAssignmentProgram("undefined_array_element", `fn run() {
  do { [value] := [missing] } rescue { case _: Error => print("raised") }
}`)
	if got := runJar(t, graalJava(t), compileJar(t, "undefined_array_element.able", source)); got != "raised\n" {
		t.Fatalf("got %q, want raised", got)
	}
}
