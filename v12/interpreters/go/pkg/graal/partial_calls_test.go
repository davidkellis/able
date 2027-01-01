package graal

import (
	"strings"
	"testing"
)

func TestPartialCallsCaptureValuesInOrder(t *testing.T) {
	source := `fn add(a:i32,b:i32)->i32 {a+b}
fn subtract(a:i32,b:i32)->i32 {a-b}
fn mark(label:String,value:i32)->i32 {print(label);value}
fn choose()->(i32,i32)->i32 {print("callee");add}
fn main(){
 add(1)
 value:=2; partial:=add(value);value=99
 print(partial(3));print(partial(4));print(add()(2,3));print(add(3)(4))
 callback:(i32,i32)->i32:=add
 saved:=callback(mark("argument",4));callback=subtract;print(saved(3))
 ordered:=choose()(mark("supplied",5));print(ordered(6));print(ordered(7))
}`
	want := "5\n6\n5\n7\nargument\n7\ncallee\nsupplied\n11\n12\n"
	if got := runJar(t, graalJava(t), compileJar(t, "partial_capture.able", source)); got != want {
		t.Fatalf("partial capture output: %q, want %q", got, want)
	}
}

func TestPartialGenericAndOverloadedCalls(t *testing.T) {
	source := `fn pick(a:i32,b:i32)->i32 {a+b}
fn pick(a:String,b:String)->String {a+b}
fn first<T>(a:T,b:T)->T {a}
fn mixed<T,U>(a:T,b:U)->T {a}
fn label(value:i32,tag:?String)->String {tag or {"none"}}
fn main(){
 n:=pick(3);s:=pick("a");print(n(4));print(s("b"))
 keep:=first(8);print(keep(9))
 explicit:=mixed<i32,String>(10);print(explicit("typed"))
 contextual:String->i32:=mixed(11);print(contextual("context"))
 print(label(1));all:=label();print(all(2));print(all(3,"tag"))
}`
	want := "7\nab\n8\n10\n11\nnone\nnone\ntag\n"
	if got := runJar(t, graalJava(t), compileJar(t, "partial_generic.able", source)); got != want {
		t.Fatalf("generic partial output: %q, want %q", got, want)
	}
}

func TestBoundCallableValuesAndPartialMembers(t *testing.T) {
	source := `struct Counter {value:i32}
methods Counter {
 fn inc(self:Self)->i32 {self.value+1}
 fn add(self:Self,a:i32,b:i32)->i32 {self.value+a+b}
 fn replace(self:Self,value:i32)->Self {Counter {value:value}}
}
interface Add {fn add(self:Self,a:i32,b:i32)->i32}
struct Other {value:i32}
impl Add for Other {fn add(self:Self,a:i32,b:i32)->i32 {self.value+a+b}}
struct Box T {value:T}
methods Box T {fn keep<U>(self:Self,ignored:U)->T {self.value}}
fn append(value:String,suffix:String)->String {value+suffix}
fn main(){
 counter:=Counter {value:9};original:=counter;read:=counter.inc;add:=counter.add
 counter=Counter {value:100};print(read());print(add(1,2))
 original.value=20;print(read());partial:=original.add(3);print(partial(4))
 replace:=original.replace;print(replace(5).value)
 view:Add:=Other {value:30};via:=view.add;print(via(1,2));vp:=view.add(4);print(vp(5))
 text:="hello";suffix:=text.append;text="changed";print(suffix("!"))
 box:=Box String {value:"boxed"};keep:i32->String:=box.keep;print(keep(1))
}`
	want := "10\n12\n21\n27\n5\n33\n39\nhello!\nboxed\n"
	if got := runJar(t, graalJava(t), compileJar(t, "bound_partial.able", source)); got != want {
		t.Fatalf("bound partial output: %q, want %q", got, want)
	}
}

func TestPartialCallableFieldCapturesFieldValue(t *testing.T) {
	source := `struct Callable {apply:(i32,i32)->i32}
fn add(a:i32,b:i32)->i32 {a+b}
fn subtract(a:i32,b:i32)->i32 {a-b}
fn main(){object:=Callable {apply:add};partial:=object.apply(7)
 object.apply=subtract;print(partial(3));print(object.apply(7,3))}`
	if got := runJar(t, graalJava(t), compileJar(t, "partial_field.able", source)); got != "10\n4\n" {
		t.Fatalf("callable field capture: %q", got)
	}
}

func TestPartialOverloadNeedsUnambiguousRemainingSignature(t *testing.T) {
	source := `fn choose(a:i32,b:i32)->i32 {a+b}
fn choose(a:i32,b:String)->i32 {a}
fn main(){partial:=choose(1)}`
	if _, err := compileSource("partial_ambiguous.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "complete callable context") {
		t.Fatalf("expected controlled unresolved partial diagnostic, got %v", err)
	}
}

func TestBoundOverloadArgumentContextDoesNotLeakBetweenCandidates(t *testing.T) {
	source := `struct Choice
methods Choice {
 fn choose(self:Self,value:i32)->i32 {value+1}
 fn choose(self:Self,value:String)->String {value+"!"}
}
fn invoke(callback:i32->i32,tag:i32)->i32 {callback(tag)}
fn invoke(callback:String->String,tag:String)->String {callback(tag)}
fn consume(callback:String->String)->String {callback("context")}
fn main(){choice:=Choice;print(invoke(choice.choose,"text"));print(invoke(choice.choose,2));print(consume(choice.choose))}`
	if got := runJar(t, graalJava(t), compileJar(t, "partial_context.able", source)); got != "text!\n3\ncontext!\n" {
		t.Fatalf("bound overload context: %q", got)
	}
}

func TestApplyCallOperatorSelectsOnlyApplyProtocol(t *testing.T) {
	source := `interface Apply A R for Self {fn apply(self:Self,value:A)->R}
interface Other for Self {fn apply(self:Self,value:i32)->i32}
struct Callable {factor:i32}
impl Apply i32 i32 for Callable {fn apply(self:Self,value:i32)->i32 {self.factor*value}}
impl Other for Callable {fn apply(self:Self,value:i32)->i32 {999}}
struct Holder {callback:Callable}
fn make()->Callable {print("callee");Callable {factor:5}}
fn mark()->i32 {print("argument");2}
fn main(){callable:=Callable {factor:4};print(callable(3));partial:=callable();print(partial(4))
 holder:=Holder {callback:callable};print(holder.callback(5));print(make()(mark()))}`
	want := "12\n16\n20\ncallee\nargument\n10\n"
	if got := runJar(t, graalJava(t), compileJar(t, "apply_operator.able", source)); got != want {
		t.Fatalf("Apply operator: %q, want %q", got, want)
	}
}

func TestPartialPrimitiveAndVoidCarriers(t *testing.T) {
	source := `fn floats(a:f32,b:f32)->f32 {a+b}
fn wide(a:u128,b:u128)->u128 {a+b}
fn effect(a:i32,b:i32)->void {print(a+b)}
fn future(a:Future i32,b:i32)->i32 {a.value()!!+b}
fn main(){f:=floats(1.5_f32);print(f(2.5_f32)==4.0_f32)
 w:=wide(18446744073709551616_u128);print(w(2_u128)==18446744073709551618_u128)
 p:=effect(4);p(5)
 task:Future i32:=spawn {3};q:=future(task);print(q(4))}`
	if got := runJar(t, graalJava(t), compileJar(t, "partial_carriers.able", source)); got != "true\ntrue\n9\n7\n" {
		t.Fatalf("partial typed carriers: %q", got)
	}
}

func TestPartialConstructionsInsideLoopHaveIndependentCaptures(t *testing.T) {
	source := `fn add(a:i32,b:i32)->i32 {a+b}
fn main(){callbacks:Array (i32->i32):=[];index:=0
 while index < 3 {callbacks.push(add(index));index=index+1}
 print((callbacks[0] or {err=>raise err})(10));print((callbacks[1] or {err=>raise err})(10));print((callbacks[2] or {err=>raise err})(10))}`
	if got := runJar(t, graalJava(t), compileJar(t, "partial_loop.able", source)); got != "10\n11\n12\n" {
		t.Fatalf("fresh partial captures: %q", got)
	}
}

func TestPartialUnqualifiedMethodAndSingletonApply(t *testing.T) {
	source := `struct Counter {value:i32}
methods Counter {fn combine(self:Self,left:i32,right:i32)->i32 {self.value+left+right}}
interface Apply A R for Self {fn apply(self:Self,value:A)->R}
struct Increment
impl Apply i32 i32 for Increment {fn apply(self:Self,value:i32)->i32 {value+1}}
fn main(){partial:=combine(Counter {value:1},2);print(partial(3));print(Increment(4))}`
	if got := runJar(t, graalJava(t), compileJar(t, "partial_method_exports.able", source)); got != "6\n5\n" {
		t.Fatalf("partial method exports: %q", got)
	}
}

func TestPartialCallableReturnContextIsScannedBeforeEmission(t *testing.T) {
	source := `fn mixed<T,U>(left:T,right:U)->T {left}
struct Choice
methods Choice {fn choose(self:Self,value:i32)->i32 {value+1};fn choose(self:Self,value:String)->String {value+"!"}}
fn make()->String->i32 {mixed(7)}
fn explicit()->i32->i32 {return Choice.choose}
fn main(){print(make()("context"));print(explicit()(8))}`
	if got := runJar(t, graalJava(t), compileJar(t, "partial_return_context.able", source)); got != "7\n9\n" {
		t.Fatalf("partial callable return context: %q", got)
	}
}
