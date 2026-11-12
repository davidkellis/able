package graal

import "testing"

func TestNamespaceNominalConstructorsUseTheirDeclaration(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"api.able": `package api
struct Item {value:i32}
methods Item {fn new(value:i32)->Self {Item {value}}}
struct Box T {value:T}
methods Box T {fn new(value:T)->Box T {Box {value}}}
type Alias = Item`,
		"other.able": `package other
struct Item {value:i32}
methods Item {fn new(value:i32)->Self {Item {value:value+100}}}`,
		"main.able": `package main
import collisions.api
import collisions.other::secondary
struct Local {}
methods Local {fn new(self:Self,value:i32)->i32 {value+200}}
fn main() {
 print(api.Item.new(7).value);print(secondary.Item.new(8).value)
 print(api.Alias.new(9).value);print(api.Box.new("generic").value)
 api:=Local {};print(api.new(10))
}`,
	})
	runImplementationEntry(t, entry, "7\n108\n9\ngeneric\n210\n")
}

func TestKernelInstanceMethodsRemainImportableFunctions(t *testing.T) {
	source := `import able.kernel.{Array,pop::take,push::append,len::count}
fn main() {
 values:Array i32:=[1,2];append(values,3)
 print(count(values));print(take(values));print(values.pop());print(count(values))
 take:=fn(value:i32)->i32 {value+10};print(take(7))
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "3\n3\n2\n1\n17\n" {
		t.Fatalf("kernel method exports: %q", got)
	}
}
