package graal

import (
	"fmt"
	"strconv"
	"testing"
)

func TestRuntimeCompositeFormattingValues(t *testing.T) {
	definitions := `struct Node{z:i64,next:?Node};struct Pair{i64,String};struct Marker;fn identity(n:i64)->i64{n}`
	body := `p:=dyn.def_package("format.runtime.values")or{e=>raise e};p.def(` + strconv.Quote(definitions) + `)or{e=>raise e};`
	cases := []string{`do {empty:Array i64:=[];empty}`, `[1_i64,-2_i64,3_i64]`, `[[1_i64],[2_i64,3_i64]]`, `[nil,7_i64] as Array ?i64`, `[true,false]`, `['a','😀']`, `[255_u8,128_u8]`, `[340282366920938463463374607431768211455_u128]`, `Node{z:7_i64,next:Node{z:9_i64,next:nil}}`, `Pair{11_i64,"second"}`, `Marker{}`, `identity`, `[identity]`, `[void,void]`}
	for _, expression := range cases {
		body += `print(p.eval(` + strconv.Quote(expression) + `));`
	}
	runScopedSource(t, `fn main()->void{`+body+`}`, "[]\n[1, -2, 3]\n[[1], [2, 3]]\n[nil, 7]\n[true, false]\n[a, 😀]\n[255, 128]\n[340282366920938463463374607431768211455]\nNode { z: 7, next: Node { z: 9, next: nil } }\nPair { 11, second }\nMarker\n<function>\n[<function>]\n[void, void]\n", true)
}

func TestRuntimeCompositeFormattingDefersEffectsAndFailures(t *testing.T) {
	producer := `struct Counter{n:i64};counter:=Counter{n:0_i64};struct Item{n:i64};struct Container{value:Item};impl Display for Item{fn to_string(self:Self)->String{counter.n+=1_i64;` + "`" + `item${self.n}` + "`" + `}};struct Fault{code:i64};impl Error for Fault{fn message(self:Self)->String{"failed"};fn cause(self:Self)->?Error{nil}};failure:=Fault{code:17_i64};struct Bad;impl Display for Bad{fn to_string(self:Self)->String{raise failure}};fn read()->i64{counter.n};fn code(e:Error)->i64{e match{case f:Fault=>f.code,case _=>0_i64}};fn touch(e:Error)->void{e match{case f:Fault=>{f.code=19_i64},case _=>{}}}`
	source := fmt.Sprintf(`fn main()->void{p:=dyn.def_package("format.runtime.effects")or{e=>raise e};p.def(%q)or{e=>raise e};dynimport format.runtime.effects.{read,code,touch};value:=p.eval("[Item{n:7_i64},Item{n:9_i64}]");print(read());print(value);print(read());container:=p.eval("Container{value:Item{n:11_i64}}");container match{case {value::field}=>{print(read());print(field);print(read())},case _=>print("miss")};bad:=p.eval("[Bad{}]");print("stored");do{print(bad)}rescue{case e:Error=>{print(code(e));touch(e)}};do{print(bad)}rescue{case e:Error=>print(code(e))};print(p.eval("failure"));print("after")}`, producer)
	runScopedSource(t, source, "0\n[item7, item9]\n2\n2\nitem11\n3\nstored\n17\n19\nfailed\nafter\n", true)
}

func TestRuntimeCompositeFormattingCapturedViews(t *testing.T) {
	source := `interface Display{fn to_string(self:Self)->String};struct Key{n:i64};impl Display for Key{fn to_string(self:Self)->String{"captured"}};struct Envelope{value:Display};fn main()->void{h:=__able_channel_new(1);__able_channel_send(h,Envelope{value:Key{n:7_i64}as Display});print(__able_channel_receive(h));__able_channel_close(h)}`
	runScopedSource(t, source, "Envelope { value: captured }\n", false)
}

func TestRuntimeCompositeFormattingFutureAndCompletionLeaves(t *testing.T) {
	definitions := `struct Issue{code:i64};impl Error for Issue{fn message(self:Self)->String{"issue"};fn cause(self:Self)->?Error{nil}};struct Leaves{task:Future i64,callback:fn(i64)->i64,empty:nil,done:void,flag:bool};fn callback(n:i64)->i64{n};fn fail()->i64{raise Issue{code:7_i64}};fn make()->Leaves{task:=spawn fail();task.value() or {0_i64};Leaves{task:task,callback:callback,empty:nil,done:void,flag:false}};fn unit()->!void{void};fn empty()->?i64{nil}`
	source := fmt.Sprintf(`fn main()->void{p:=dyn.def_package("format.runtime.leaves")or{e=>raise e};p.def(%q)or{e=>raise e};print(p.eval("make()"));print(p.eval("[unit(),unit()]"));print(p.eval("[empty(),empty()]"));print(p.eval("[Issue{code:9_i64}]"));print("after")}`, definitions)
	runScopedSource(t, source, "Leaves { task: [future], callback: <function>, empty: nil, done: void, flag: false }\n[void, void]\n[nil, nil]\n[issue]\nafter\n", true)
}

func TestRuntimeFormattingKeepsCallableAndIndexCapabilities(t *testing.T) {
	producer := `fn identity(n:i64)->i64{n+1_i64};struct Cell{value:i64};interface Index T{fn get(self:Self,index:i64)->!T};struct Custom{value:i64};impl Index i64 for Custom{fn get(self:Self,index:i64)->!i64{self.value+index}};struct Callable{value:i64};interface Apply A R{fn apply(self:Self,arg:A)->R};impl Apply i64 i64 for Callable{fn apply(self:Self,arg:i64)->i64{self.value+arg}};fn run()->void{h:=__able_channel_new(1);__able_channel_send(h,[7_i64,9_i64]);items:=__able_channel_receive(h);print(items);print(items[0]);__able_channel_send(h,identity);callback:=__able_channel_receive(h);print(callback);print(callback(11_i64));__able_channel_send(h,Custom{value:13_i64});custom:=__able_channel_receive(h);print(custom);print(custom[2_i64]);__able_channel_send(h,Callable{value:17_i64});callable:=__able_channel_receive(h);print(callable);print(callable(3_i64));__able_channel_close(h)}`
	source := fmt.Sprintf(`fn main()->void{p:=dyn.def_package("format.runtime.capabilities")or{e=>raise e};p.def(%q)or{e=>raise e};dynimport format.runtime.capabilities.{run};run()}`, producer)
	runScopedSource(t, source, "[7, 9]\n7\n<function>\n12\nCustom { value: 13 }\n15\nCallable { value: 17 }\n20\n", true)
}
