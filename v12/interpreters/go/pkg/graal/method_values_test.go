package graal

import (
	"strings"
	"testing"
)

func TestUnboundGenericMethodValues(t *testing.T) {
	source := `struct Box T {value:T}
methods Box T {
 fn extract(self:Self)->T {self.value}
 fn copy(self:Self)->Self {self}
 fn choose<U>(self:Self,value:U)->U {value}
}

read:=extract
fn main() {
 alias:=read;print(alias(Box {value:7}));print(alias(Box {value:"word"}))
 held:=copy;print(held(Box {value:8}).value)
 pick:=choose;print(pick<String>(Box {value:4},"chosen"))
 narrow:(Box i32)->i32:=read;print(narrow(Box {value:9}))
 print(extract(Box {value:10}))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "unbound_generic_methods.able", source)); got != "7\nword\n8\nchosen\n9\n10\n" {
		t.Fatalf("unbound methods: %q", got)
	}
}

func TestUnboundMethodValuesShareInvariantCallableFamilies(t *testing.T) {
	source := `struct Box T {value:T}
methods Box T {
 fn first(self:Self)->T {self.value}
 fn second(self:Self)->T {print("second");self.value}
}
fn plain<U>(value:Box U)->U {print("plain");value.value}
fn main() {
 read:=first;print(read(Box {value:1}));read=second
 print(read(Box {value:"two"}));read=plain;print(read(Box {value:true}))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "unbound_method_families.able", source)); got != "1\nsecond\ntwo\nplain\ntrue\n" {
		t.Fatalf("method families: %q", got)
	}
}

func TestUnboundMethodValuesKeepOwnerAndMethodBindersSeparate(t *testing.T) {
	source := `interface Mark {fn mark(self:Self)->String}
impl Mark for String {fn mark(self:Self)->String {self}}
struct Box T {value:T}
methods Box T {
 fn show<T:Mark>(self:Self,other:T)->String {other.mark()}
 fn next<U>(self:Self)->Box U {raise "unused"}
}
fn main() {
 show_value:=show
 print(show_value(Box {value:4_i64},"method"))
 print(show_value<String>(Box {value:false},"explicit"))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "unbound_method_binder_scopes.able", source)); got != "method\nexplicit\n" {
		t.Fatalf("method binders: %q", got)
	}
}

func TestUnboundMethodValuesPreserveImportsAndPrivateDeclarationScope(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"values.able": `package values
struct Box T {value:T}
private fn label()->String {"home"}
methods Box T {
 fn extract(self:Self)->T {self.value}
 fn explain(self:Self)->String {label()}
 private fn hidden(self:Self)->T {self.value}
}
held:=extract`,
		"main.able": `import collisions.values.{Box,extract::read,explain,held}
import collisions.values::defs
fn main() {
 alias:=read;print(alias(Box {value:5}));qualified:=defs.extract
 print(qualified(Box {value:"qualified"}));describe:=explain
 print(describe(Box {value:true}));print(held(Box {value:6}))
 print(defs.held(Box {value:"export"}))
}`,
	})
	runImplementationEntry(t, entry, "5\nqualified\nhome\n6\nexport\n")
}

func TestUnboundMethodValuesRejectMissingEvidence(t *testing.T) {
	for _, source := range []string{
		`interface Mark {fn mark(self:Self)->String}
struct Box T {value:T}
methods Box T where T:Mark {fn show(self:Self)->String {self.value.mark()}}
held:=show
fn main(){print(held(Box {value:"missing"}))}`,
		`interface Mark {fn mark(self:Self)->String}
struct Box T {value:T}
methods Box T where Self:Mark {fn show(self:Self)->String {self.mark()}}
held:=show
fn main(){print(held(Box {value:"missing"}))}`,
	} {
		if _, err := compileSource("unbound_missing_evidence.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "does not implement") {
			t.Fatalf("missing method evidence: %v", err)
		}
	}
}

func TestUnboundConcreteMethodValuesAndOverloadProjection(t *testing.T) {
	source := `struct Left {value:i32}
struct Right {value:String}
methods Left {fn take(self:Self)->i32 {self.value}}
methods Right {fn take(self:Self)->String {self.value}}
methods Left {fn only(self:Self)->i32 {self.value}}
fn main() {
 read:=only;print(read(Left {value:4}))
 left:Left->i32:=take;right:Right->String:=take
 print(left(Left {value:7}));print(right(Right {value:"right"}))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "unbound_concrete_methods.able", source)); got != "4\n7\nright\n" {
		t.Fatalf("concrete methods: %q", got)
	}
}

func TestUnboundMethodValuesKeepCallerEvidenceForReceiverRequirements(t *testing.T) {
	for _, order := range []string{"print(first.run());print(second.run())", "print(second.run());print(first.run())"} {
		entry := writeReexportPackage(t, map[string]string{
			"contracts.able": `package contracts
interface Mark {fn mark(self:Self)->String}
struct Box T {value:T}
methods Box T where Self:Mark {
 fn render(self:Self)->String {self.mark()}
 fn indirect(self:Self)->String {call:=render;call(self)}
}`,
			"first.able": `package first
import collisions.contracts.{Mark,Box,render,indirect}
private impl Mark for Box i32 {fn mark(self:Self)->String {"first"}}
held:=render
fn run()->String {box:=Box {value:1};a:=held(box);if a!=box.indirect(){raise "proof"};a}`,
			"second.able": `package second
import collisions.contracts.{Mark,Box,render,indirect}
private impl Mark for Box i32 {fn mark(self:Self)->String {"second"}}
held:=render
fn run()->String {box:=Box {value:2};a:=held(box);if a!=box.indirect(){raise "proof"};a}`,
			"main.able": `import collisions.first
import collisions.second
fn main(){` + order + `}`,
		})
		want := "first\nsecond\n"
		if strings.HasPrefix(order, "print(second") {
			want = "second\nfirst\n"
		}
		runImplementationEntry(t, entry, want)
	}
}

func TestUnboundMethodValuesRejectPrivateExports(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"values.able": `package values
struct Box T {value:T}
methods Box T {private fn hidden(self:Self)->T {self.value}}`,
		"main.able": `import collisions.values::defs
fn main(){held:=defs.hidden}`,
	})
	if _, err := compileFile(entry); err == nil {
		t.Fatal("private method value was exported")
	}
}

func TestUnboundMethodValuesInferResultContextsAndPartialCalls(t *testing.T) {
	source := `struct Box T {value:T}
struct Tag T {}
methods Box T {
 fn fresh<U>(self:Self)->Tag U {Tag {}}
 fn choose<U>(self:Self,value:U)->U {value}
}
fn main() {
 factory:=fresh;value:Tag String:=factory(Box {value:7})
 print(value match {case _:Tag String=>true,case _=>false})
 choose_value:=choose
 partial:String->String:=choose_value(Box {value:4})
 print(partial("partial"))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "unbound_context_partial.able", source)); got != "true\npartial\n" {
		t.Fatalf("method context/partial: %q", got)
	}
}

func TestUnboundMethodValuesDoNotChangeOtherCallablesExplicitBinders(t *testing.T) {
	source := `struct Box T {value:T}
methods Box T {fn extract(self:Self)->T {self.value}}
fn plain<T>(value:Box T)->T {value.value}
fn main(){method:=extract;copy:=plain;print(method(Box {value:3}));print(copy<i32>(Box {value:7}))}`
	if got := runJar(t, graalJava(t), compileJar(t, "independent_callable_binders.able", source)); got != "3\n7\n" {
		t.Fatalf("callable binder ownership: %q", got)
	}
}

func TestGenericCallableProjectionsKeepCallerEvidence(t *testing.T) {
	for _, order := range []string{"print(first.run());print(second.run())", "print(second.run());print(first.run())"} {
		entry := writeReexportPackage(t, map[string]string{
			"contracts.able": `package contracts
interface Mark {fn mark(self:Self)->String}
fn render<T:Mark>(value:T)->String {value.mark()}`,
			"first.able": `package first
import collisions.contracts.{Mark,render}
private impl Mark for i32 {fn mark(self:Self)->String {"first"}}
held:=render
fn run()->String {projected:i32->String:=held;projected(1_i32)}`,
			"second.able": `package second
import collisions.contracts.{Mark,render}
private impl Mark for i32 {fn mark(self:Self)->String {"second"}}
held:=render
fn run()->String {projected:i32->String:=held;projected(2_i32)}`,
			"main.able": `import collisions.first
import collisions.second
fn main(){` + order + `}`,
		})
		want := "first\nsecond\n"
		if strings.HasPrefix(order, "print(second") {
			want = "second\nfirst\n"
		}
		runImplementationEntry(t, entry, want)
	}
}
