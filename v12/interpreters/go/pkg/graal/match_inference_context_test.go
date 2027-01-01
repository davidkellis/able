package graal

import "testing"

const matchFactoryContextSource = `
struct Box T {value:?T}
struct Source {items:Array i32,box:Box i32}
fn empty<T>()->Box T {print("box");Box {value:nil}}
fn arrays(source:Source,flag:bool)->Array i32 {
 result:=flag match {case true=>source.items,case _=>Array.with_capacity(1)}
 result
}
fn boxes(source:Source,flag:bool)->Box i32 {
 result:=flag match {case true=>source.box,case _=>empty()}
 result
}
fn main() {
 source:=Source {items:[7],box:Box i32 {value:8}}
 print(arrays(source,true).len());print(arrays(source,false).len())
 print(boxes(source,true).value or {-1});print(boxes(source,false).value or {-1})
}`

func TestMatchBoundSiblingsSupplyEmptyFactoryContexts(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "match_factory_context.able", matchFactoryContextSource)); got != "1\n0\n8\nbox\n-1\n" {
		t.Fatalf("match sibling contexts: %q", got)
	}
}

// A literal inside a nested call is as open as one alone (spec 7.1.4).
func TestMatchSiblingContextReachesNestedLiterals(t *testing.T) {
	source := `struct Source {value:f64}
fn identity<T>(value:T)->T {value}
fn main(){source:=Source {value:1.5};value:=false match {case true=>source.value,case _=>identity(1)};value match {case _:i32=>print("i32"),case _=>print("f64")}}`
	if got := runJar(t, graalJava(t), compileJar(t, "resolved_match_call.able", source)); got != "f64\n" {
		t.Fatalf("nested literal kept its own type: %q", got)
	}
}

func TestNestedChannelConstructorUsesDeclaredNominalFieldContext(t *testing.T) {
	source := `import able.kernel.{Channel}
struct Wrap T {channel:Channel T}
fn make<T>()->Wrap T {Wrap {channel:Channel.new(1)}}
fn main(){value:=make<String>();print(value.channel.try_send("ok"));print(value.channel.receive() or {"missing"})}`
	if got := runJar(t, graalJava(t), compileJar(t, "nested_channel_context.able", source)); got != "true\nok\n" {
		t.Fatalf("nested Channel field context: %q", got)
	}
}
