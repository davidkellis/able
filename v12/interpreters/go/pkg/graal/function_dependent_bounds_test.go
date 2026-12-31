package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFunctionDependentBoundsUseAllInferredArguments(t *testing.T) {
	source := `interface Add Rhs Output {fn add(self:Self,rhs:Rhs)->Output}
struct Box {value:i32}
impl Add Box Box for Box {fn add(self:Self,rhs:Box)->Box {Box {value:self.value+rhs.value}}}
impl Add i32 String for Box {fn add(self:Self,rhs:i32)->String {"mixed"}}
type T=String
fn combine<T:Add T T>(lhs:T,rhs:T)->T {lhs+rhs}
fn forward<T:Add U V,U,V>(lhs:T,rhs:U)->V {lhs+rhs}
fn where_bound<T,U,V>(lhs:T,rhs:U)->V where T:Add U V {lhs+rhs}
fn main() {
 print(combine(Box {value:3},Box {value:4}).value)
 print(forward<Box,i32,String>(Box {value:3},4))
 result:String:=where_bound(Box {value:3},4)
 print(result)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "function_dependent_bounds.able", source)); got != "7\nmixed\nmixed\n" {
		t.Fatalf("dependent function bounds: %q", got)
	}
}

func TestFunctionDependentBoundsRejectMissingAndWrongEvidence(t *testing.T) {
	for _, item := range []struct{ declaration, call, want string }{
		{`fn use<T:Missing T>(value:T)->T {value}`, "", "unknown bound interface"},
		{`fn use<T:Add T T>(value:T)->T {value}`, "use(Box {})", "does not implement"},
		{`fn use<T:Add i32 T>(value:T)->T {value}`, "use(Other {})", "does not implement"},
	} {
		source := `interface Add Rhs Output {fn add(self:Self,rhs:Rhs)->Output}
struct Box {}
struct Other {}
impl Add i32 Box for Box {fn add(self:Self,rhs:i32)->Box {self}}
` + item.declaration + "\nfn main(){" + item.call + "}"
		if _, err := compileSource("invalid_dependent_bounds.able", []byte(source)); err == nil || !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s / %s: %v, want %s", item.declaration, item.call, err, item.want)
		}
	}
}

func TestFunctionDependentBoundsFilterShapedOverloads(t *testing.T) {
	source := `interface Add Rhs Output {fn add(self:Self,rhs:Rhs)->Output}
struct Box {}
struct Other {}
struct Wrapper Item {value:Item}
impl Add Box Box for Box {fn add(self:Self,rhs:Box)->Box {self}}
fn choose<T>(value:T)->String {"plain"}
fn choose<U:Add U U>(value:Wrapper U)->String {"bounded"}
fn main() {print(choose(Wrapper {value:Box {}}));print(choose(Other {}));print(choose(Wrapper {value:Other {}}))}`
	if got := runJar(t, graalJava(t), compileJar(t, "dependent_bound_overload.able", source)); got != "bounded\nplain\nplain\n" {
		t.Fatalf("dependent overload specificity: %q", got)
	}
}

func TestFunctionDependentBoundsKeepDeclarationNamesAndCallerEvidence(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contracts.able": `package contracts
interface Merge Rhs Output {fn merge(self:Self,rhs:Rhs)->Output}
struct Box {value:i32}`,
		"algorithm.able": `package algorithm
import collisions.contracts.{Merge::Need}
fn transform<T:Need U V,U,V>(value:T,rhs:U)->V {value.merge(rhs)}
fn same<T:Need T T>(value:T)->T {value.merge(value)}`,
		"provider.able": `package provider
import collisions.contracts.{Merge,Box}
impl Merge i32 String for Box {fn merge(self:Self,rhs:i32)->String {"selected"}}
impl Merge Box Box for Box {fn merge(self:Self,rhs:Box)->Box {Box {value:self.value+rhs.value}}}`,
		"main.able": `package main
import collisions.algorithm.{transform,same}
import collisions.contracts.{Box}
import collisions.provider.*
interface Need Rhs Output {fn wrong(self:Self,rhs:Rhs)->Output}
fn main(){result:String:=transform(Box {value:2},7);print(result);print(same(Box {value:9}).value)}`,
	})
	compiled, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "dependent_bound_scope.jar")
	if err := os.WriteFile(path, compiled, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "selected\n18\n" {
		t.Fatalf("dependent bound scope: %q", got)
	}
}
