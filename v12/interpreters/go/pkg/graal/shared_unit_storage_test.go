package graal

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestSharedUnitStorage(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range []struct{ name, source, want string }{
		{"unit_first", `fn main(){x:=void;read:=fn()->String{x match{case void=>"unit",case n:i32=>` + "`n${n}`" + `,case s:String=>s}};print(read());x=7_i32;print(read());x="text";print(read());x=void;print(read())}`, "unit\nn7\ntext\nunit\n"},
		{"linear", `fn main(){x:=void;x=7_i32;print(x);x="text";print(x);x=void;print(x)}`, "7\ntext\nvoid\n"},
		{"returning_unit", `fn done()->void{print("effect")};fn main(){x:=done();read:=fn(){x};print(read());x=11_i64;print(read());x=done();print(read())}`, "effect\nvoid\n11\neffect\nvoid\n"},
		{"unit_later", `fn done()->void{print("effect")};fn main(){x:=13_i64;read:=fn(){x};print(read());x=done();print(read());x=17_i64;print(read())}`, "13\neffect\nvoid\n17\n"},
		{"assignment_value", `fn main(){x:=void;read:=fn(){x};a:=(x=19_i32);print(a match{case n:i32=>"i32",case _=>"wrong"});print(read());b:=(x=void);print(b);print(read());x="last";print(read())}`, "i32\n19\nvoid\nvoid\nlast\n"},
		{"explicit_void", `fn main(){x:void:=void;read:=fn(){x};a:=(x=23_i32);print(a);print(read());x="discarded";print(read())}`, "void\nvoid\nvoid\n"},
		{"destructure", `struct Box T{value:T};fn main(){[x]:=[void];read:=fn(){x};print(read());[x]=[29_i64];print(read());Box{value::x}=Box{value:"box"};print(read());[x]=[void];print(read())}`, "void\n29\nbox\nvoid\n"},
		{"closure_write", `fn main(){x:=void;read:=fn(){x};write:=fn(value:i64)->void{x=value};print(read());write(31_i64);print(read());x=void;print(read())}`, "void\n31\nvoid\n"},
		{"loop", `fn main(){x:=void;read:=fn(){x};i:=0_i32;while i < 3 {print(read());if i==0{x=37_i64}else{if i==1{x="loop"}else{x=void}};i+=1};print(read())}`, "void\n37\nloop\nvoid\n"},
		{"nil", `fn main(){x:=void;read:=fn()->String{x match{case void=>"unit",case nil=>"nil",case n:i64=>"integer"}};print(read());x=nil;print(read());x=41_i64;print(read());x=void;print(read())}`, "unit\nnil\ninteger\nunit\n"},
		{"alias", `struct Box{value:i64};fn main(){x:=void;read:=fn(){x match{case b:Box=>b.value,case _=>0_i64}};b:=Box{value:43_i64};x=b;print(read());b.value=47_i64;print(read());x=void;print(read());print(b.value)}`, "43\n47\n0\n47\n"},
		{"failed_pattern", `fn main(){[x]:=[void];read:=fn(){x};[x]=[53_i64];empty:Array i64:=[];bad:=([x]=empty);print(bad match{case _:Error=>true,case _=>false});print(read());[x]=[void];print(read())}`, "true\n53\nvoid\n"},
		{"raised_rhs", `fn fail()->i64{raise "stop"};fn main(){x:=void;read:=fn(){x};do{x=fail()}rescue{case _=>print("caught")};print(read());x=59_i64;print(read());do{x=fail()}rescue{case _=>print("caught")};print(read())}`, "caught\nvoid\n59\ncaught\n59\n"},
		{"operand_prefix", `fn main(){x:=void;read:=fn(){x};print(100_i64+(x=61_i64));print(read());x=void;print(read());print(200_i128+(x=67_i128));print(read())}`, "161\n61\nvoid\n267\n67\n"},
		{"returned_closures", `fn make(seed:i64)->(()->(i64|void)){x:=void;read:=fn()->(i64|void){x};x=seed;read};fn main(){a:=make(71_i64);b:=make(73_i64);print(a());print(b());print(a())}`, "71\n73\n71\n"},
		{"explicit_unit_result", `fn done()->void{print("done")};fn main(){x:void:=void;read:=fn(){x};a:=(x=done());print(a);print(read());x=79_i64;print(read())}`, "done\nvoid\nvoid\nvoid\n"},
		{"optional_unit", `fn start()->?void{void};fn main(){x:=start();read:=fn(){x};print(read());x=83_i64;print(read());x=nil;print(read());x=void;print(read())}`, "void\n83\nnil\nvoid\n"},
		{"optional_unit_linear", `fn start()->?void{void};fn main(){x:=start();x=89_i64;print(x);x=nil;print(x);x=void;print(x)}`, "89\nnil\nvoid\n"},
		{"result_unit", `struct Issue;impl Error for Issue{fn message(self:Self)->String{"issue"};fn cause(self:Self)->?Error{nil}};fn start()->!void{void};fn main(){x:=start();read:=fn()->String{x match{case void=>"unit",case e:Error=>e.message(),case n:i64=>"integer"}};print(read());x=97_i64;print(read());x=Issue;print(read());x=void;print(read())}`, "unit\ninteger\nissue\nunit\n"},
		{"explicit_optional", `fn start()->?void{void};fn main(){x:?void:=start();read:=fn(){x};x=101_i64;print(read());x=nil;print(read());x=void;print(read())}`, "void\nnil\nvoid\n"},
		{"truthiness", `fn main(){x:=void;read:=fn()->bool{if x{true}else{false}};print(read());x=false;print(read());x=nil;print(read());x=0_i32;print(read());x=void;print(read())}`, "true\nfalse\nfalse\ntrue\ntrue\n"},
		{"array_alias", `fn main(){x:=void;read:=fn()->i64{x match{case a:Array i64=>a[0] or {0_i64},case _=>0_i64}};a:=[103_i64];x=a;print(read());a[0]=107_i64;print(read());x=void;print(read());print(a[0])}`, "103\n107\n0\n107\n"},
		{"mixed_pattern", `fn main(){[x]:=[void];read:=fn(){x};[x,y]:=[109_i64,113_i64];print(read());print(y);values:=[127_i64];assigned:=(([x]=values) or {err=>raise err});values[0]=131_i64;print(read());print(assigned[0]);[x]=[void];print(read())}`, "109\n113\n127\n131\nvoid\n"},
		{"callable", `fn main(){x:=void;read:=fn()->i64{x match{case f:(i64->i64)=>f(3_i64),case _=>0_i64}};print(read());x=fn(n:i64)->i64{n+137_i64};print(read());x=void;print(read())}`, "0\n140\n0\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", tc.name, dynamic), func(t *testing.T) {
				source := tc.source
				if dynamic {
					quoted, _ := json.Marshal(strings.Replace(source, "fn main()", "fn run()", 1))
					source = `fn main(){p:=dyn.def_package("shared.units")!;p.def(` + string(quoted) + `)!;dynimport shared.units.{run};run()}`
				}
				if got := runJar(t, graalJava(t), compileJar(t, "shared_unit.able", source)); got != tc.want {
					t.Fatalf("unit storage: %q, want %q", got, tc.want)
				}
			})
		}
	}
}

func TestSharedUnitStorageFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_shared_unit_storage/main.able", "unit\ni32 7\ntext\nunit\ni64 11\nunit\neffect\nunit\ni64 13\neffect\nunit\ni64 17\nbox\ntrue\nbox\nunit\nunit\nunit\ni64 23\nnil\nunit\nunit\nissue\ni64 29\nunit\ntrue\nfalse\nfalse\ntrue\ntrue\n31\n37\n0\n37\n141\ni64 41\nunit\n243\ni128 43\n0\n50\n0\ni64 59\ni64 61\ni64 59\nunit\ni64 67\nunit\ni64 71\n73\ni64 79\n83\nunit\nunit\ni32 7\ntext\nunit\ni64 11\nunit\neffect\nunit\ni64 13\neffect\nunit\ni64 17\nbox\ntrue\nbox\nunit\nunit\nunit\ni64 23\nnil\nunit\nunit\nissue\ni64 29\nunit\ntrue\nfalse\nfalse\ntrue\ntrue\n31\n37\n0\n37\n141\ni64 41\nunit\n243\ni128 43\n0\n50\n0\ni64 59\ni64 61\ni64 59\nunit\ni64 67\nunit\ni64 71\n73\ni64 79\n83\nunit\n")
}
