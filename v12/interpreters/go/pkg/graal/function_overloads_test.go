package graal

import (
	"strings"
	"testing"
)

func TestV12InterfaceMethodNamesHaveSingleSignatures(t *testing.T) {
	// Sections 7.7 and 10.2.5 permit free/inherent overloads and require one
	// signature per interface method name. Legacy runtime fixtures also contain
	// an interface-overload extension; they do not authorize that extension.
	for _, source := range []string{
		`interface Format {fn format(self:Self,value:i32)->String;fn format(self:Self,value:String)->String}
fn main(){}`,
		`interface Format {fn format(self:Self)->String;fn format(self:Self,value:String)->String}
fn main(){}`,
		`interface Format<T> {fn format(self:Self,value:T)->String;fn format(self:Self,value:String)->String}
fn use(value:Format i32){}
fn main(){}`,
		`interface Format<T> {fn format(self:Self,value:T)->String;fn format(self:Self,value:String)->String}
fn main(){}`,
	} {
		if _, err := compileSource("interface_single_signature.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "duplicate method format") {
			t.Fatalf("interface method contract: got %v", err)
		}
	}
}

const functionOverloadsSource = `struct Box T {value:T}
interface Mark {fn mark(self:Self)->String}
struct Item
impl Mark for Item {fn mark(self:Self)->String {"marked"}}
fn pick(value:i32)->String {"integer"}
fn pick(value:String)->String {value}
fn pick(value:bool)->String {if value {"true"} else {"false"}}
fn rank<T>(value:T)->String {"generic"}
fn rank(value:i32)->String {"concrete"}
fn shape<T>(value:T)->String {"any"}
fn shape<T>(value:Box T)->String {"box"}
fn constrained<T>(value:T)->String {"any"}
fn constrained<T:Mark>(value:T)->String {value.mark()}
fn arity(value:i32)->i32 {value}
fn arity(value:i32,other:i32)->i32 {value+other}
fn note<T>(value:T,tag:?String)->String {tag or {"none"}}
fn call(value:i32,callback:i32->String)->String {callback(value)}
fn chosen()->i32->String {pick}
fn main(){
 print(pick(1));print(pick("text"));print(pick(true))
 print(rank(1));print(rank("s"));print(shape(Box {value:1}));print(shape(1));print(constrained(Item))
 print(arity(3));print(arity(3,4));print(note(1));print(note("a","tag"))
 print(1.pick());print("ufcs".pick());print((Box {value:1}).shape());print(1.note())
 callback:i32->String:=pick;print(callback(1));print(call(1,pick));print(chosen()(1))
 handle:Future String:=spawn pick("spawn");print(handle.value() or {"failed"})
 handle2:Future String:=spawn note(1);print(handle2.value() or {"failed"})
}`

func TestOrdinaryFunctionOverloads(t *testing.T) {
	want := "integer\ntext\ntrue\nconcrete\ngeneric\nbox\nany\nmarked\n3\n7\nnone\ntag\ninteger\nufcs\nbox\nnone\ninteger\ninteger\ninteger\nspawn\nnone\n"
	if got := runJar(t, graalJava(t), compileJar(t, "ordinary_overloads.able", functionOverloadsSource)); got != want {
		t.Fatalf("overloaded calls: %q, want %q", got, want)
	}
}

func TestFunctionOverloadDiagnostics(t *testing.T) {
	for _, test := range []struct{ source, message string }{
		{`type Count=i32;fn same(value:i32)->i32 {1};fn same(value:Count)->String {"x"};fn main(){}`, "duplicate overload same"},
		{`fn f(value:i32)->i32 {1};fn f(value:String)->i32 {2};fn main(){print(f(true))}`, "no overloads match"},
		{`type A=i32|String;type B=String|bool;fn f(value:A)->i32 {1};fn f(value:B)->i32 {2};fn main(){print(f("s"))}`, "ambiguous overload; candidates: f(A) -> i32, f(B) -> i32"},
		{`fn f(value:i32)->i32 {1};fn f(value:String)->i32 {2};fn main(){callback:=f}`, "needs a complete callable context"},
	} {
		if _, err := compileSource("overload_diagnostic.able", []byte(test.source)); err == nil || !strings.Contains(err.Error(), test.message) {
			t.Fatalf("expected %q, got %v", test.message, err)
		}
	}
}

func TestFunctionOverloadMangledNamesCannotCollideWithSource(t *testing.T) {
	source := `fn pick(value:i32)->String {"integer"}
fn pick(value:String)->String {value}
fn pick__overload_0(value:i32)->String {"source-name"}
fn main(){print(pick(1));print(pick("text"));print(pick__overload_0(1))}`
	if got := runJar(t, graalJava(t), compileJar(t, "overload_names.able", source)); got != "integer\ntext\nsource-name\n" {
		t.Fatalf("overload method identity: %q", got)
	}
}

func TestNullableFinalArguments(t *testing.T) {
	source := `struct Thing
methods Thing {fn label(self:Self,tag:?String)->String {tag or {"method"}}}
interface Label {fn label(self:Self,tag:?String)->String}
struct Other
impl Label for Other {fn label(self:Self,tag:?String)->String {tag or {"interface"}}}
fn make()->(?String)->String {fn(tag:?String)->String {tag or {"value"}}}
fn main(){
 print(label(Thing));print(label(Thing,"explicit"));print(label(Thing))
 thing:=Thing;print(thing.label());print(thing.label("member"))
 other:Label:=Other;print(other.label());print(other.label("view"))
 print(make()());print(make()("function"))
}`
	want := "method\nexplicit\nmethod\nmethod\nmember\ninterface\nview\nvalue\nfunction\n"
	if got := runJar(t, graalJava(t), compileJar(t, "nullable_arguments.able", source)); got != want {
		t.Fatalf("nullable arguments: %q, want %q", got, want)
	}
}
