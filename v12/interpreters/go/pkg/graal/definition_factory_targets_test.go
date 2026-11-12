package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopiedGenericDefinitionsKeepFactoryIdentity(t *testing.T) {
	source := `package main
import factory_contexts.defs.{Vessel::Crate,Selection::Choice}
import factory_contexts.other.{Vessel::Other}
Builder:=Crate
fn main() {
 factory:=Builder;value:Crate u8:=factory.empty();value.items.push(255_u8);print(value.items[0])
 explicit:=factory.empty<i64>();print(explicit.items.len())
 inferred:=factory.from(7_i64);print(inferred.items[0])
 selection:=Choice;absent:Choice u8:=selection.none();print(absent)
 present:=selection.some<u8>(42_u8);print(present)
}`
	body, err := compileFile(genericFactoryEntry(t, source))
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "definitions.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "255\n0\n7\nnil\n42\n" {
		t.Fatalf("copied definition factories: %q", got)
	}
}
