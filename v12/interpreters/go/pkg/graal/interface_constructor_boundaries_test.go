package graal

import (
	"strings"
	"testing"
)

func TestConstructorInterfaceMultipleParameters(t *testing.T) {
	source := `interface Swap A B for F _ _ {
 fn swap(self:F A B)->Self B A
}
struct Pair X Y {left:X,right:Y}
impl Swap A B for Pair {
 fn swap(self:Self)->Self B A {Pair B A {left:self.right,right:self.left}}
}
fn main() {x:=Pair i64 String {left:4_i64,right:"text"};y:=x.swap();print(y.left);print(y.right)}`
	if got := runJar(t, graalJava(t), compileJar(t, "constructor_multi.able", source)); got != "text\n4\n" {
		t.Fatalf("multi-parameter constructor: %q", got)
	}
}

func TestConstructorInterfaceUnionAndKernelTargets(t *testing.T) {
	for name, body := range map[string]string{
		"union": `union Choice T = nil | T
impl First A for Choice {fn first(self:Self)->?A {self match {case nil=>nil,case value:A=>value}}}
fn main() {chosen:Choice i64=7_i64;missing:Choice i64=nil;print(chosen.first());print(missing.first())}`,
		"array": `impl First A for Array {fn first(self:Self)->?A {self.get(0)}}
fn main() {values:Array String=["array"];print(values.first());empty:Array String=[];print(empty.first())}`,
	} {
		t.Run(name, func(t *testing.T) {
			source := "interface First A for F _ {fn first(self:F A)->?A}\n" + body
			expected := "7\nnil\n"
			if name == "array" {
				expected = "array\nnil\n"
			}
			if got := runJar(t, graalJava(t), compileJar(t, "constructor_targets_"+name+".able", source)); got != expected {
				t.Fatalf("shared union/kernel target: %q", got)
			}
		})
	}
}

func TestConstructorInterfaceConstraintsBelongToSelectedReceiver(t *testing.T) {
	declarations := `interface Duplicate for Self {fn duplicate(self:Self)->Self}
interface Cloneable A for F _ {
 fn copy(self:F A)->F A where F A:Duplicate {self.duplicate()}
}
struct Good T {value:T}
struct Bad T {value:T}
impl Cloneable A for Good {}
impl Cloneable A for Bad {}
impl Duplicate for Good T {fn duplicate(self:Self)->Self {Good T {value:self.value}}}
`
	valid := declarations + `fn main() {unused:=Bad i64 {value:2_i64};good:=Good i64 {value:9_i64};print(good.copy().value)}`
	if got := runJar(t, graalJava(t), compileJar(t, "constructor_obligation.able", valid)); got != "9\n" {
		t.Fatalf("selected constructor obligation: %q", got)
	}
	invalid := declarations + `fn main() {good:=Good i64 {value:9_i64};good.copy();bad:=Bad i64 {value:2_i64};bad.copy()}`
	if _, err := compileSource("constructor_missing_obligation.able", []byte(invalid)); err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("missing constructor obligation: %v", err)
	}
}

func TestConstructorInterfaceDoesNotLendConstructorToOrdinaryParameter(t *testing.T) {
	source := `interface Operation A for M _ {fn run(self:M A)->i64}
struct Box T {value:T}
fn illegal<F>(value:F)->F i64 {value}
impl Operation A for Box {fn run(self:Self)->i64 {illegal(self);0_i64}}
fn main() {box:=Box i64 {value:7_i64};box.run()}`
	if _, err := compileSource("constructor_generic_leak.able", []byte(source)); err == nil {
		t.Fatal("ordinary generic parameter acquired the receiver constructor")
	}
}

func TestConstructorInterfaceFixedFamilyRejectsUnrelatedNominal(t *testing.T) {
	source := `interface First A for Array _ {fn first(self:Self A)->A}
struct Box T {value:T}
impl First A for Box {fn first(self:Self)->A {self.value}}
fn main() {box:=Box i64 {value:7_i64};print(box.first())}`
	if _, err := compileSource("constructor_wrong_family.able", []byte(source)); err == nil {
		t.Fatal("a fixed Array constructor accepted an unrelated nominal family")
	}
}
