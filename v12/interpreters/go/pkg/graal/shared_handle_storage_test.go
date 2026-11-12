package graal

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestSharedHandleStorage(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, source, want string }{
		{"future_scalar", "fn main(){x:=spawn {7_i32};read:=fn()->String{x match{case f:Future i32=>`future ${f.value() or {0_i32}}`,case s:String=>s}};print(read());x=\"plain\";print(read())}", "future 7\nplain\n"},
		{"future_retype", "fn main(){x:=spawn {7_i32};read:=fn()->String{x match{case f:Future i32=>`int ${f.value() or {0_i32}}`,case f:Future String=>f.value() or {\"error\"}}};print(read());x=spawn {\"text\"};print(read())}", "int 7\ntext\n"},
		{"interface_scalar", "interface Label{fn label(self:Self)->String};struct Box{text:String};impl Label for Box{fn label(self:Self)->String{self.text}};fn make(x:Box)->Label{x};fn main(){box:=Box{text:\"first\"};x:=make(box);read:=fn()->String{x match{case v:Label=>v.label(),case n:i64=>`n${n}`}};print(read());box.text=\"mutated\";print(read());x=9_i64;print(read())}", "first\nmutated\nn9\n"},
		{"interface_switch", "interface Label{fn label(self:Self)->String};interface Other{fn other(self:Self)->String};struct Box{text:String};impl Label for Box{fn label(self:Self)->String{self.text}};struct Thing{text:String};impl Other for Thing{fn other(self:Self)->String{self.text}};fn make()->Label{Box{text:\"box\"}};fn next()->Other{Thing{text:\"thing\"}};fn main(){x:=make();read:=fn()->String{x match{case v:Label=>v.label(),case v:Other=>v.other()}};print(read());x=next();print(read())}", "box\nthing\n"},
		{"callable_scalar", "fn main(){x:=fn(n:i32)->i32{n+1};read:=fn()->String{x match{case f:(i32->i32)=>`f${f(3)}`,case s:String=>s}};print(read());x=\"plain\";print(read())}", "f4\nplain\n"},
		{"callable_retype", "fn main(){x:=fn(n:i32)->i32{n+1};read:=fn()->String{x match{case f:(i32->i32)=>`i${f(3)}`,case f:(i32->String)=>f(3)}};print(read());x=fn(n:i32)->String{`s${n}`};print(read())}", "i4\ns3\n"},
		{"callable_direct", "fn main(){x:=fn(n:i32)->i32{n+1};read:=fn(){x(3)};print(read());x=fn(n:i32)->String{`s${n}`};print(read())}", "4\ns3\n"},
		{"callee_snapshot", "fn main(){x:=fn(n:i32)->i32{n+1};read:=fn(){x(do{x=fn(n:i32)->String{`s${n}`};3_i32})};print(read());print(read())}", "4\ns3\n"},
		{"call_order", "fn main(){x:=fn(n:i32)->i32{print(\"int\");n+1};read:=fn(){(do{print(\"callee\");x})(do{print(\"arg\");3_i32})};print(read());x=fn(n:i32)->String{print(\"str\");`s${n}`};print(read())}", "callee\narg\nint\n4\ncallee\narg\nstr\ns3\n"},
		{"nullable_argument", "fn main(){x:=fn(n:?i32)->i32{n or {4_i32}};read:=fn(){x()};print(read());x=fn(n:?i32)->String{if n==nil{\"nil\"}else{\"present\"}};print(read())}", "4\nnil\n"},
		{"unit_return", "fn main(){x:=fn(n:i32)->void{print(\"unit\")};read:=fn()->String{x(3) match{case s:String=>s,case _=>\"done\"}};print(read());x=fn(n:i32)->String{`s${n}`};print(read())}", "unit\ndone\ns3\n"},
		{"numeric_returns", "fn main(){x:=fn(n:i64)->i32{n as i32};read:=fn()->String{x(3_i64) match{case n:i32=>`i32 ${n}`,case n:i64=>`i64 ${n}`}};print(read());x=fn(n:i64)->i64{n};print(read())}", "i32 3\ni64 3\n"},
		{"captured_state", "fn main(){offset:=1_i32;x:=fn(n:i32)->i32{offset+n};alias:=x;read:=fn(){x(3)};print(read());offset=2_i32;print(read());x=fn(n:i32)->String{`s${offset+n}`};print(read());print(alias(3))}", "4\n5\ns5\n5\n"},
		{"argument_raise", "fn fail()->i32{raise \"arg\"};fn main(){hits:=0;x:=fn(n:i32)->i32{hits+=1;n};read:=fn(){x(fail())};do{read()}rescue{case _=>print(\"caught\")};print(hits);x=fn(n:i32)->String{hits+=1;`s${n}`};do{read()}rescue{case _=>print(\"caught\")};print(hits)}", "caught\n0\ncaught\n0\n"},
		{"stack_prefix", "fn main(){x:=fn(n:i64)->i32{n as i32};read:=fn()->i64{100_i64+(x(3_i64) match{case n:i32=>n as i64,case n:i64=>n})};print(read());x=fn(n:i64)->i64{n+1_i64};print(read())}", "103\n104\n"},
		{"future_alias", "fn main(){x:=spawn {7_i32};old:Future i32:=x;read:=fn()->String{x match{case f:Future i32=>`f${f.value() or {0_i32}}`,case s:String=>s}};x=\"new\";print(read());print(old.value() or {0_i32});x=spawn {9_i32};print(read());print(old.value() or {0_i32})}", "new\n7\nf9\n7\n"},
		{"interface_pattern", "interface Label{fn label(self:Self)->String};struct Box{text:String};impl Label for Box{fn label(self:Self)->String{self.text}};fn make()->Label{Box{text:\"first\"}};fn main(){[x]:=[make()];read:=fn()->String{x match{case v:Label=>v.label(),case s:String=>s}};print(read());[x]=[\"next\"];print(read())}", "first\nnext\n"},
		{"function_pattern", "fn main(){[x]:=[fn(n:i32)->i32{n+1}];read:=fn(){x(3)};print(read());[x]=[fn(n:i32)->String{`s${n}`}];print(read())}", "4\ns3\n"},
		{"future_pattern", "fn main(){[x]:=[spawn {7_i32}];read:=fn()->String{x match{case f:Future i32=>`f${f.value() or {0_i32}}`,case s:String=>s}};print(read());[x]=[\"next\"];print(read())}", "f7\nnext\n"},
		{"result_return", "struct Issue;impl Error for Issue{fn message(self:Self)->String{\"bad\"};fn cause(self:Self)->?Error{nil}};fn main(){x:=fn(n:i32)->!i32{if n==0{Issue}else{n}};read:=fn(n:i32)->String{x(n) match{case e:Error=>e.message(),case v:i32=>`n${v}`,case s:String=>s}};print(read(0));print(read(3));x=fn(n:i32)->String{`s${n}`};print(read(0))}", "bad\nn3\ns0\n"},
		{"higher_order", "fn main(){x:=fn(cb:(i32->i32))->i32{cb(3)};read:=fn(){x({n=>n+1})};print(read());x=fn(cb:(i32->i32))->String{`s${cb(3)}`};print(read())}", "4\ns4\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", test.name, dynamic), func(t *testing.T) {
				source := test.source
				if dynamic {
					quoted, _ := json.Marshal(strings.Replace(source, "fn main()", "fn run()", 1))
					source = `fn main(){p:=dyn.def_package("shared.handles")!;p.def(` + string(quoted) + `)!;dynimport shared.handles.{run};run()}`
				}
				if got := runJar(t, graalJava(t), compileJar(t, "shared_handles.able", source)); got != test.want {
					t.Fatalf("got %q, want %q", got, test.want)
				}
			})
		}
	}
}

func TestDynamicWrappedUnionCallable(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `fn seed(present:bool)->?((i32->i32)|(i32->String)){if present {fn(n:i32)->i32{n+1}}else{nil}}
 fn event()->i32{print("arg");3}
 fn run(){selected:=seed(true);print(selected(event()));selected=fn(n:i32)->String{` + "`s${n}`" + `};print(selected(event()));selected=nil;do{selected(event())}rescue{case _=>print("absent")}}`
	quoted, _ := json.Marshal(body)
	source := `fn main(){p:=dyn.def_package("shared.wrapped")!;p.def(` + string(quoted) + `)!;dynimport shared.wrapped.{run};run()}`
	if got := runJar(t, graalJava(t), compileJar(t, "shared_wrapped.able", source)); got != "arg\n4\narg\ns3\narg\nabsent\n" {
		t.Fatalf("got %q", got)
	}
}

func TestSharedHandleStorageFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_shared_handle_storage/main.able", "future 7\nplain\nfirst\nmutated\nn9\nbox\nthing\nf4\nplain\n4\ns3\n4\ns3\ncallee\narg\nint\n4\ncallee\narg\nstr\ns3\n4\nnil\nunit\ndone\ns3\ni32 3\ni64 3\n4\n5\ns5\n5\ncaught\n0\ncaught\n0\n103\n104\nnew\n7\nf9\n7\nfirst\nnext\n4\ns3\nf7\nnext\nbad\nn3\ns0\n4\ns4\nfuture 7\nplain\nfirst\nmutated\nn9\nbox\nthing\nf4\nplain\n4\ns3\n4\ns3\ncallee\narg\nint\n4\ncallee\narg\nstr\ns3\n4\nnil\nunit\ndone\ns3\ni32 3\ni64 3\n4\n5\ns5\n5\ncaught\n0\ncaught\n0\n103\n104\nnew\n7\nf9\n7\nfirst\nnext\n4\ns3\nf7\nnext\nbad\nn3\ns0\n4\ns4\n")
}
