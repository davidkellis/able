package graal

import (
	"strings"
	"testing"
)

func TestNamedGenericValuesRetainPolymorphism(t *testing.T) {
	source := `fn identity<T>(value:T)->T {value}
fn reverse<U>(value:U)->U {print("changed");value}
copy:=identity
fn main() {
 alias:=copy;print(alias(3));print(alias("text"))
 alias=reverse;print(alias(4_i64));print(alias(true))
 narrow:i32->i32:=alias;print(narrow(8))
 print(identity("direct"));print(copy(false))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "named_polymorphic_values.able", source)); got != "3\ntext\nchanged\n4\nchanged\ntrue\nchanged\n8\ndirect\nfalse\n" {
		t.Fatalf("named generic values: %q", got)
	}
}

func TestNamedGenericValuesKeepDeclarationScopeAndExports(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"values.able": `package values
private fn label()->String {"declaration"}
fn identity<T>(value:T)->T {value}
fn describe<T>(value:T)->String {label()}
forwarded:=identity`,
		"main.able": `import collisions.values.{identity::renamed,describe,forwarded}
import collisions.values::defs
fn main() {
 alias:=renamed;print(alias(5));print(alias("alias"))
 qualified:=defs.identity;print(qualified(true))
 explanation:=describe;print(explanation(9))
 print(forwarded("export"));print(defs.forwarded(11))
}`,
	})
	runImplementationEntry(t, entry, "5\nalias\ntrue\ndeclaration\nexport\n11\n")
}

func TestNamedGenericValuesRespectCallerPrivateEvidence(t *testing.T) {
	for _, order := range []string{"print(first.run());print(second.run())", "print(second.run());print(first.run())"} {
		entry := writeReexportPackage(t, map[string]string{
			"contracts.able": `package contracts
interface Mark {fn mark(self:Self)->String}
fn render<T:Mark>(value:T)->String {value.mark()}`,
			"first.able": `package first
import collisions.contracts.{Mark,render}
private impl Mark for i32 {fn mark(self:Self)->String {"first"}}
copy:=render
fn run()->String {copy(1_i32)}`,
			"second.able": `package second
import collisions.contracts.{Mark,render}
private impl Mark for i32 {fn mark(self:Self)->String {"second"}}
copy:=render
fn run()->String {copy(1_i32)}`,
			"main.able": `import collisions.first
import collisions.second
fn main(){` + order + `}`,
		})
		want := "first\nsecond\n"
		if order[6:12] == "second" {
			want = "second\nfirst\n"
		}
		runImplementationEntry(t, entry, want)
	}
}

func TestNamedGenericValuesInferResultsAndInferredSignatures(t *testing.T) {
	source := `struct Tag T {}
fn fresh<U>()->Tag U {Tag {}}
fn identity<T>(value:T) {value}
fn main() {
 factory:=fresh;value:Tag i32:=factory()
 print(value match {case _:Tag i32=>true,case _=>false})
 copy:=identity;print(copy(5));print(copy("inferred"))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "named_contextual_result.able", source)); got != "true\n5\ninferred\n" {
		t.Fatalf("named result inference: %q", got)
	}
}

func TestNamedGenericValuesKeepRequiredBounds(t *testing.T) {
	source := `interface Mark {fn mark(self:Self)->String}
impl Mark for i32 {fn mark(self:Self)->String {"marked"}}
fn render<T:Mark>(value:T)->String {value.mark()}
copy:=render
fn main(){print(copy("missing"))}`
	if _, err := compileSource("named_required_bound.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("missing named-value evidence: %v", err)
	}
}

func TestNamedGenericValuesReadLiveGlobalState(t *testing.T) {
	source := `state:=0
fn next<T>(value:T)->i32 {state+=1;state}
fn main() {
 call:=next;print(state);print(call("x"));state=10
 fresh:=next;print(state);print(fresh(1_i32));print(call(true))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "named_live_state.able", source)); got != "0\n1\n10\n11\n12\n" {
		t.Fatalf("named callable live state: %q", got)
	}
}
