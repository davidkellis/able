package graal

import "testing"

func TestDependentMethodSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/10_34_dependent_method_bounds/main.able", "6\n8\nprojected\nprojected\n10\n20\n12\n17\n")
}

func TestDependentInterfaceMethodsKeepDeclarationAliasesAndCallerProofs(t *testing.T) {
	for _, order := range []string{"print(a());print(b());print(a());print(b())", "print(b());print(a());print(b());print(a())"} {
		files := map[string]string{
			"contracts.able": `package contracts
interface Merge Rhs Output {fn merge(self:Self,rhs:Rhs)->Output}
struct Projector {}`,
			"algorithm.able": `package algorithm
import collisions.contracts.{Merge::Need}
interface Calculator {fn project<T:Need U V,U,V>(self:Self,value:T,rhs:U)->V}
struct Worker {}
impl Calculator for Worker {fn project<A,B,C>(self:Self,value:A,rhs:B)->C {value.merge(rhs)}}`,
			"main.able": `package main
import collisions.a.{run::a}
import collisions.b.{run::b}
fn main(){` + order + `}`,
		}
		for _, name := range []string{"a", "b"} {
			files[name+".able"] = "package " + name + "\n" + `import collisions.contracts.{Merge,Projector}
import collisions.algorithm.{Calculator,Worker}
interface Need Rhs Output {fn unrelated(self:Self,rhs:Rhs)->Output}
private impl Merge i32 String for Projector {fn merge(self:Self,rhs:i32)->String {"` + name + `"}}
fn run()->String {calculator:Calculator:=Worker {};calculator.project(Projector {},7)}`
		}
		want := "a\nb\na\nb\n"
		if order[6] == 'b' {
			want = "b\na\nb\na\n"
		}
		runImplementationEntry(t, writeReexportPackage(t, files), want)
	}
}

func TestDependentMethodOwnerBoundsUseSharedTargetMatcher(t *testing.T) {
	source := dependentMethodValues + `struct Container T {value:T}
methods Container T where T:Add T T {fn twice(self:Self)->T {self.value+self.value}}
fn main(){print(Container Box {value:Box {value:10}}.twice().value)}`
	if got := runJar(t, graalJava(t), compileJar(t, "dependent_method_owner.able", source)); got != "20\n" {
		t.Fatalf("dependent owner bound: %q", got)
	}
}

func TestDependentStaticAndUnionMethodsUseSharedTargetMatcher(t *testing.T) {
	source := dependentMethodValues + `struct Factory {}
methods Factory {fn twice<T:Add T T>(value:T)->T {value+value}}
struct Empty {}
struct Present T {value:T}
union Choice T = Empty | Present T
methods Choice T {fn project<U:Add V W,V,W>(self:Self,value:U,rhs:V)->W {value+rhs}}
fn main(){print(Factory.twice(Box {value:7}).value)
 value:Choice i32:=Present i32 {value:1}
 print(value.project<Projector,i32,String>(Projector {},7))}`
	if got := runJar(t, graalJava(t), compileJar(t, "dependent_static_union_method.able", source)); got != "14\nprojected\n" {
		t.Fatalf("static/union dependent bounds: %q", got)
	}
}

func TestDependentMethodsRejectInvalidUnusedBounds(t *testing.T) {
	for _, declaration := range []string{
		`struct Tools {};methods Tools {fn use<T:Missing T>(self:Self,value:T)->T {value}}`,
		`interface Tools {fn use<T:Missing T>(self:Self,value:T)->T}`,
	} {
		if _, err := compileSource("invalid_unused_method_bound.able", []byte(declaration+"\nfn main(){}")); err == nil {
			t.Fatalf("invalid unused constraint accepted: %s", declaration)
		}
	}
}

func TestDependentInherentMethodBinderShadowsOwnerBinder(t *testing.T) {
	source := dependentMethodValues + `interface Marker {fn marker(self:Self)->bool}
impl Marker for i32 {fn marker(self:Self)->bool {true}}
struct Container T {value:T}
methods Container T where T:Marker {
 fn twice<T:Add T T>(self:Self,value:T)->T {value+value}
 fn owner(self:Self)->T {self.value}
}
fn main(){container:=Container i32 {value:17}
 print(container.twice(Box {value:6}).value);print(container.owner())}`
	if got := runJar(t, graalJava(t), compileJar(t, "shadowed_method_binder.able", source)); got != "12\n17\n" {
		t.Fatalf("method binder shadowing: %q", got)
	}
}

func TestDependentStaticMethodBinderShadowsOwnerBinder(t *testing.T) {
	source := dependentMethodValues + `struct Container T {value:T}
methods Container T {fn twice<T:Add T T>(value:T)->T {value+value}}
type IntContainer=Container i32
fn main(){print(Container.twice<i32,Box>(Box {value:8}).value)
 print(IntContainer.twice<Box>(Box {value:9}).value)
 print(IntContainer.twice(Box {value:10}).value)}`
	if got := runJar(t, graalJava(t), compileJar(t, "shadowed_static_method_binder.able", source)); got != "16\n18\n20\n" {
		t.Fatalf("static method binder shadowing: %q", got)
	}
}

func TestDependentStaticShadowCannotInferUnusedOwnerFromMethodArgument(t *testing.T) {
	source := dependentMethodValues + `struct Container T {value:T}
methods Container T {fn twice<T:Add T T>(value:T)->T {value+value}}
fn main(){Container.twice(Box {value:8})}`
	if _, err := compileSource("unbound_shadowed_owner.able", []byte(source)); err == nil {
		t.Fatal("the method's T incorrectly supplied the unused owner's T")
	}
}
