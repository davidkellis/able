package graal

import (
	"os"
	"path/filepath"
	"testing"
)

var genericFactorySources = map[string]string{
	"package.yml": "name: factory_contexts\n",
	"defs.able": `package defs
struct Vessel T {items:Array T}
methods Vessel T {
 fn empty()->Self {Vessel {items:[]}}
 fn from(value:T)->Vessel T {Vessel {items:[value]}}
 fn map<U>(value:T,apply:(T)->U)->Vessel U {Vessel U {items:[apply(value)]}}
 private fn secret()->Self {Vessel {items:[]}}
}
union Selection T = nil|T
methods Selection T {
 fn some(value:T)->Selection T {value}
 fn none()->Selection T {nil}
}`,
	"other.able": `package other
struct Vessel T {content:T}
methods Vessel T {fn empty()->Self {raise "wrong owner"}}`,
	"main.able": `package main
import factory_contexts.defs.{Vessel::Crate,Selection::Choice}
import factory_contexts.other.{Vessel::Other}
fn make()->Crate u8 {Crate.empty()}
fn main() {
 value:Crate u8:=Crate.empty();value.items.push(255_u8);print(value.items[0]);print(make().items.len())
 inferred:=Crate.from(7_i64);print(inferred.items[0]);explicit:=Crate.empty<u8>();print(explicit.items.len())
 mapped:Crate u8:=Crate.map(1_i64,{n=>255});print(mapped.items[0])
 selected:Choice u8:=Choice.some(42);print(selected);absent:Choice u8:=Choice.none();print(absent)
}`,
}

func genericFactoryEntry(t *testing.T, source string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range genericFactorySources {
		if name == "main.able" && source != "" {
			body = source
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	return filepath.Join(root, "main.able")
}

func TestImportedGenericStaticTargetsInferOwnersAndResults(t *testing.T) {
	body, err := compileFile(genericFactoryEntry(t, ""))
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "factories.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "255\n0\n7\n0\n255\n42\nnil\n" {
		t.Fatalf("imported static factories: %q", got)
	}
}

func TestGenericStaticTargetsPreservePrivateAndConcreteTypes(t *testing.T) {
	for _, expression := range []string{"Crate.empty<i64>()", "Crate.from(1_i64)", "Crate.secret()"} {
		source := `package main
import factory_contexts.defs.{Vessel::Crate}
fn make()->Crate u8 {` + expression + `};fn main() {}`
		if _, err := compileFile(genericFactoryEntry(t, source)); err == nil {
			t.Fatalf("invalid factory accepted: %s", expression)
		}
	}
}
