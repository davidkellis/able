package graal

import (
	"strings"
	"testing"
)

const dependentMethodValues = `interface Add Rhs Output {fn add(self:Self,rhs:Rhs)->Output}
struct Box {value:i32}
impl Add Box Box for Box {fn add(self:Self,rhs:Box)->Box {Box {value:self.value+rhs.value}}}
struct Projector {}
impl Add i32 String for Projector {fn add(self:Self,rhs:i32)->String {"projected"}}
`

func TestDependentInherentMethodsUseAllBinders(t *testing.T) {
	source := dependentMethodValues + `struct Calculator {}
methods Calculator {
 fn same<T:Add T T>(self:Self,value:T)->T {value+value}
 fn forward<T:Add U V,U,V>(self:Self,value:T,rhs:U)->V {value+rhs}
 fn constrained<T,U,V>(self:Self,value:T,rhs:U)->V where T:Add U V {value+rhs}
}
fn main(){calculator:=Calculator {}
 print(calculator.same(Box {value:4}).value)
 print(calculator.forward<Projector,i32,String>(Projector {},7))
 value:String:=calculator.constrained(Projector {},7);print(value)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dependent_inherent_methods.able", source)); got != "8\nprojected\nprojected\n" {
		t.Fatalf("inherent dependent bounds: %q", got)
	}
}

func TestDependentInterfaceMethodsDirectAndExistential(t *testing.T) {
	source := dependentMethodValues + `interface Calculator {
 fn same<T:Add T T>(self:Self,value:T)->T
 fn forward<T:Add U V,U,V>(self:Self,value:T,rhs:U)->V
 fn constrained<T,U,V>(self:Self,value:T,rhs:U)->V where T:Add U V {value+rhs}
}
struct Worker {}
impl Calculator for Worker {
 fn same<X:Add X X>(self:Self,value:X)->X {value+value}
 fn forward<A:Add B C,B,C>(self:Self,value:A,rhs:B)->C {value+rhs}
}
fn use(calculator:Calculator) {
 print(calculator.same(Box {value:4}).value)
 print(calculator.forward<Projector,i32,String>(Projector {},7))
 value:String:=calculator.constrained(Projector {},7);print(value)
}
fn main(){print(Worker {}.same(Box {value:3}).value);use(Worker {})}`
	if got := runJar(t, graalJava(t), compileJar(t, "dependent_interface_methods.able", source)); got != "6\n8\nprojected\nprojected\n" {
		t.Fatalf("interface dependent bounds: %q", got)
	}
}

func TestDependentMethodRejectsMissingEvidence(t *testing.T) {
	source := dependentMethodValues + `interface Calculator {fn same<T:Add T T>(self:Self,value:T)->T}
struct Worker {};impl Calculator for Worker {fn same<T>(self:Self,value:T)->T {value}}
fn main(){calculator:Calculator:=Worker {};calculator.same(Projector {})}`
	_, err := compileSource("missing_dependent_method_evidence.able", []byte(source))
	if err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("missing dependent evidence: %v", err)
	}
}

func TestDependentInterfaceOverrideCanRenameAndWeakenBounds(t *testing.T) {
	source := dependentMethodValues + `type T=String
interface Calculator T {
 fn same<T:Add T T>(self:Self,value:T)->T
 fn project<T:Add U V,U,V>(self:Self,value:T,rhs:U)->V
}
struct Worker {}
impl Calculator bool for Worker {
 fn same<X>(self:Self,value:X)->X {value+value}
 fn project<A,B,C>(self:Self,value:A,rhs:B)->C where A:Add B C {value+rhs}
}
fn main(){calculator:Calculator bool:=Worker {}
 print(calculator.same(Box {value:6}).value)
 value:String:=calculator.project(Projector {},7);print(value)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "renamed_dependent_method_bounds.able", source)); got != "12\nprojected\n" {
		t.Fatalf("renamed method bounds: %q", got)
	}
}

func TestDependentInterfaceOverridesCannotStrengthenBounds(t *testing.T) {
	for _, override := range []string{
		`fn use<X:Add X String>(self:Self,value:X)->X {value}`,
		`fn use<X>(self:Self,value:X)->X where X:Add X String {value}`,
	} {
		source := dependentMethodValues + `interface Calculator {fn use<T:Add T T>(self:Self,value:T)->T}
struct Worker {};impl Calculator for Worker {` + override + `};fn main(){}`
		_, err := compileSource("strengthened_dependent_method_bounds.able", []byte(source))
		if err == nil || !strings.Contains(err.Error(), "does not match the interface") {
			t.Fatalf("strengthened dependent requirement: %s: %v", override, err)
		}
	}
}

func TestDependentInterfaceImplementationKeepsPermutedBinderNames(t *testing.T) {
	source := dependentMethodValues + `interface Calculator {fn project<A:Add B C,B,C>(self:Self,value:A,rhs:B)->C}
struct Worker {};impl Calculator for Worker {
 fn project<B:Add C A,C,A>(self:Self,value:B,rhs:C)->A {value+rhs}
}
fn main(){calculator:Calculator:=Worker {};print(calculator.project<Projector,i32,String>(Projector {},7))}`
	if got := runJar(t, graalJava(t), compileJar(t, "permuted_method_bounds.able", source)); got != "projected\n" {
		t.Fatalf("permuted method binders: %q", got)
	}
}

func TestDependentInterfaceOverrideMayRequireAnImpliedBase(t *testing.T) {
	source := `interface Base Rhs {fn combine(self:Self,rhs:Rhs)->String}
interface Derived Rhs for Self:Base Rhs {fn marker(self:Self)->bool}
struct Box {}
impl Derived i32 for Box {fn combine(self:Self,rhs:i32)->String {"base"};fn marker(self:Self)->bool {true}}
interface Calculator {fn project<T:Derived U,U>(self:Self,value:T,rhs:U)->String}
struct Worker {}
impl Calculator for Worker {fn project<A:Base B,B>(self:Self,value:A,rhs:B)->String {value.combine(rhs)}}
fn main(){calculator:Calculator:=Worker {};print(calculator.project(Box {},7))}`
	if got := runJar(t, graalJava(t), compileJar(t, "implied_method_bounds.able", source)); got != "base\n" {
		t.Fatalf("implied base bound: %q", got)
	}
}
