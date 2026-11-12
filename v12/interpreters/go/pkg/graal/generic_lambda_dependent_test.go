package graal

import (
	"strings"
	"testing"
)

func TestGenericClosureDependentSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/07_19_dependent_closure_bounds/main.able", "6\n8\n10\n21\n12\nprojected\nprojected\n")
}

func TestGenericClosureDependentBoundsAndInvariantFamilies(t *testing.T) {
	source := `interface Add Rhs Output {fn add(self:Self,rhs:Rhs)->Output}
struct Box {value:i32}
impl Add Box Box for Box {fn add(self:Self,rhs:Box)->Box {Box {value:self.value+rhs.value}}}
struct Projector {}
impl Add i32 String for Projector {fn add(self:Self,rhs:i32)->String {"projected"}}
type T=String
fn make<T>(outer:T) {return fn<T:Add T T>(x:T)->T {x+x}}
fn main(){
 count:=0
 f:=fn<T:Add T T>(x:T)->T {count+=1;x+x}
 original:=f
 print(f(Box {value:3}).value)
 f=fn<U>(value:U)->U where U:Add U U {count+=10;value+value}
 print(f(Box {value:4}).value)
 held:(Box)->Box:=f
 f=original
 print(held(Box {value:5}).value)
 print(count)
 print(f(Box {value:6}).value)
 print(make(0_i32)(Box {value:7}).value)
 forward:=fn<T:Add U V,U,V>(lhs:T,rhs:U)->V {lhs+rhs}
 print(forward<Projector,i32,String>(Projector {},9))
 forward=fn<A,B,C>(lhs:A,rhs:B)->C where A:Add B C {lhs+rhs}
 answer:String:=forward(Projector {},10)
 print(answer)
}`
	want := "6\n8\n10\n21\n12\n14\nprojected\nprojected\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dependent_closure_values.able", source)); got != want {
		t.Fatalf("dependent closure values %q, want %q", got, want)
	}
}

func TestGenericClosureDependentRequirementsDoNotCollapse(t *testing.T) {
	for _, replacement := range []string{
		`fn<U>(value:U)->U {value}`,
		`fn<U:Add i32 U>(value:U)->U {value}`,
		`fn<U:Add U i32>(value:U)->U {value}`,
	} {
		source := `interface Add Rhs Output {fn add(self:Self,rhs:Rhs)->Output}
fn main(){f:=fn<T:Add T T>(x:T)->T {x};f=` + replacement + `}`
		if _, err := compileSource("invariant_dependent_closure.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("different dependent schemes accepted: %s: %v", replacement, err)
		}
	}
}

func TestGenericClosureDependentAliasesKeepCallerEvidence(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contract.able": `package contract
struct Box {value:i32}
interface Merge Rhs Output {fn merge(self:Self,rhs:Rhs)->Output}`,
		"first.able": `package first
import collisions.contract.{Merge::Need}
fn make(offset:i32) {return fn<T:Need T T>(value:T)->T {print(offset);value.merge(value)}}`,
		"second.able": `package second
import collisions.contract.{Merge::Combine}
fn make(offset:i32) {return fn<U>(value:U)->U where U:Combine U U {print(offset);value.merge(value)}}`,
		"main.able": `import collisions.contract.{Box,Merge}
import collisions.first
import collisions.second
interface Need A B {fn unrelated(self:Self,rhs:A)->B}
private impl Merge Box Box for Box {fn merge(self:Self,rhs:Box)->Box {Box {value:self.value+rhs.value}}}
fn main(){f:=first.make(1);print(f(Box {value:3}).value);f=second.make(2);print(f(Box {value:4}).value)}`,
	})
	runImplementationEntry(t, entry, "1\n6\n2\n8\n")
}
