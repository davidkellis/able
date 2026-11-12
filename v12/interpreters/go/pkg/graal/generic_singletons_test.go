package graal

import (
	"strings"
	"testing"
)

func TestGenericSingletonConstructorsPreservePhantomArguments(t *testing.T) {
	source := `struct Tag T {}
type IntTag = Tag i32
fn classify(value:Tag i32 | Tag String)->String {
 value match {case _:Tag i32=>"integer",case _:Tag String=>"text"}
}
fn main() {
 first:=Tag i32 {};second:=Tag String {};alias:=IntTag {}
 print(classify(first));print(classify(second));print(classify(alias))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_singletons.able", source)); got != "integer\ntext\ninteger\n" {
		t.Fatalf("generic singleton identity: %q", got)
	}
}

func TestGenericSingletonMethodsAndInterfaces(t *testing.T) {
	source := `struct Tag T {}
interface Label {fn label(self:Self)->String}
impl<T> Label for Tag T {fn label(self:Self)->String {"tag"}}
methods Tag T {fn copy(self:Self)->Self {Tag T {}}}
fn main() {
 marker:=Tag i32 {};copied:=marker.copy();view:Label:=copied
 print(view.label());print(copied match {case _:Tag i32=>true,case _=>false})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_singleton_methods.able", source)); got != "tag\ntrue\n" {
		t.Fatalf("generic singleton methods: %q", got)
	}
}

func TestGenericSingletonBoundsAreNotErasedWithEmptyFields(t *testing.T) {
	source := `interface Mark {fn mark(self:Self)->String}
impl Mark for i32 {fn mark(self:Self)->String {"integer"}}
struct Tag T:Mark {}
fn main() {value:=Tag String {}}`
	if _, err := compileSource("generic_singleton_bound.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("missing phantom constraint evidence: %v", err)
	}
}
