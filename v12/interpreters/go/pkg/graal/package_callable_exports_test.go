package graal

import "testing"

func TestPackageExportsFreeFunctionAlongsideInherentMethod(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"main.able": `package main
import collisions.api
import collisions.api.{label::free_label}
fn main() {print(api.label("name"));print(free_label("renamed"));print(api.Item {value:7}.label())}`,
		"api.able": `package api
struct Item {value:i32}
methods Item {fn label(self:Self)->i32 {self.value}}
fn label(value:String)->String {value+"!"}`,
	})
	runImplementationEntry(t, entry, "name!\nrenamed!\n7\n")
}
