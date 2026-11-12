package graal

import (
	"strings"
	"testing"
)

func TestPipeKeepsLexicalImplicitReceiver(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/07_06_pipe_first_parameter/main.able", "13\n17\n110\n21\n14\n15\n101\n100\n6\n23\n")
	runImplementationEntry(t, "../../../../fixtures/exec/06_01_compiler_pipe/main.able", "call 8\nlambda 6\nmethod 5\nlow 5\n")
	for _, source := range []string{
		`struct Box {value:i32};fn main(){box:=Box{value:4};box |> #inc}`,
		`struct Box {value:i32};fn outer(first:Box){fn inner(){1 |> #value};inner()}`,
		`struct Box {value:i32};fn outer(first:Box){inner:=fn(){1 |> #value};inner()}`,
	} {
		if _, err := compileSource("pipe_implicit_invalid.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "first parameter") {
			t.Fatalf("unbound pipe implicit receiver: %v", err)
		}
	}
}

func TestImplicitReceiverUsesCurrentParameterStorage(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/07_06_implicit_parameter_rebinding/main.able", "9\n11\n3\n99\n11\n11\n7\n13\n17\n")
}

func TestPipeCallsAndPartials(t *testing.T) {
	source := `fn subtract(a:i32,b:i32)->i32 {a-b}
fn add(a:i32,b:i32)->i32 {a+b}
fn identity<T>(value:T)->T {value}
fn chain(value:i32)->i32 {value |> add(2) |> identity}
fn main(){
 print(5 |> subtract(3));print(5 |> subtract)
 partial:=5 |> subtract;print(partial(2))
 print(5 |> (@+1));print(5 |> @*@ |> @+@)
 print("hello" |> (@+"!"));print(2.5 |> (@+1.0))
 print(chain(3));number:=1;number=5 |>> print;print(number)
 callback:i32->i32:={value=>value*2};print(7 |> callback)
}`
	want := "2\n<function>\n3\n6\n50\nhello!\n3.5\n5\n5\n5\n14\n"
	if got := runJar(t, graalJava(t), compileJar(t, "pipe_calls.able", source)); got != want {
		t.Fatalf("pipe output: %q, want %q", got, want)
	}
}

func TestPipeEvaluationOrderAndPlaceholderCaptures(t *testing.T) {
	source := `fn mark(label:String,n:i32)->i32 {print(label);n}
fn add(a:i32,b:i32)->i32 {a+b}
fn pick()->(i32,i32)->i32 {print("callee");add}
fn main(){print(mark("subject",5) |> pick()(mark("argument",3)))
 value:=4;offset:=2;ph1:=100
 print(value |> (@+offset+ph1));print(1+(mark("nested",3) |> add(4)))
 count:=0;while count < 3 {print(count |> add(1));count+=1}
}`
	want := "subject\ncallee\nargument\n8\n106\nnested\n8\n1\n2\n3\n"
	if got := runJar(t, graalJava(t), compileJar(t, "pipe_order.able", source)); got != want {
		t.Fatalf("pipe order: %q, want %q", got, want)
	}
}

func TestPipePartialParameterContextDoesNotLeak(t *testing.T) {
	source := `fn use(callback:String->i32,tag:String)->i32 {callback(tag)}
fn use(callback:i32->i32,tag:i32)->i32 {callback(tag)}
fn partial(value:i32)->i32->i32 {value |> (@1+@2)}
fn main(){print(use(1 |> (@1+@2),2));print(partial(4)(5))}`
	if got := runJar(t, graalJava(t), compileJar(t, "pipe_context.able", source)); got != "3\n9\n" {
		t.Fatalf("pipe candidate context: %q", got)
	}
}

func TestPipeCallableExpressionAndArgumentErrors(t *testing.T) {
	source := `fn plus(value:i32)->i32 {value+2}
fn make()->i32->i32 {print("factory");plus}
fn main(){callback:=do {make()};print(3 |> callback);print(4 |> (do {make()}))}`
	if got := runJar(t, graalJava(t), compileJar(t, "pipe_callable.able", source)); got != "factory\n5\nfactory\n6\n" {
		t.Fatalf("pipe callable expression: %q", got)
	}
	for _, source := range []string{
		`fn main(){print(1 |> 2)}`,
		`fn plus(value:i32)->i32 {value+1};fn main(){print(1 |> plus(2))}`,
	} {
		if _, err := compileSource("pipe_invalid.able", []byte(source)); err == nil || strings.Contains(err.Error(), "panic") {
			t.Fatalf("expected controlled pipe call error, got %v", err)
		}
	}
}

func TestPipePlaceholderMemberIndexAndCast(t *testing.T) {
	source := `struct Box {value:i32}
fn main(){box:=Box {value:9};values:=[1,2,3]
 print(box |> @.value);print(values |> @[1]);print(257 |> (@ as u8))
 offset:=1;print(values |> @[offset])}`
	if got := runJar(t, graalJava(t), compileJar(t, "pipe_placeholder_fields.able", source)); got != "9\n2\n1\n2\n" {
		t.Fatalf("pipe placeholder shapes: %q", got)
	}
}
