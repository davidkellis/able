package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReexportedSingletonKeepsTypeQualifiedFunction(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"base.able": `package base
struct Factory {}
struct Product T {value:T}
methods Factory {
 fn make<T>(value:T)->Product T {print("made");Product T {value}}
 fn marker(self:Self)->String {"instance"}
}`,
		"facade.able": `package facade
import collisions.base.{Factory::Original}
type Maker=Original
Maker:=Original`,
		"main.able": `package main
import collisions.facade.{Maker}
import collisions.base.{marker}
fn main() {print(Maker.make(7).value);copy:=Maker;print(copy.marker())}`,
	})
	jar, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "singleton_static.jar")
	if err := os.WriteFile(path, jar, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "made\n7\ninstance\n" {
		t.Fatalf("reexported static/instance use: %q", got)
	}
}

func TestSingletonTypeFunctionDoesNotOverrideLexicalReceiver(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"base.able": `package base
struct Factory {}
methods Factory {fn make(value:i32)->i32 {value}}`,
		"facade.able": `package facade
import collisions.base.{Factory::Original}
type Maker=Original
Maker:=Original`,
		"main.able": `package main
import collisions.facade.{Maker}
fn shadow(Maker:i32)->i32 {Maker.make(7)}
fn main() {print(shadow(1))}`,
	})
	if _, err := compileFile(entry); err == nil {
		t.Fatal("type-qualified function ignored a lexical receiver")
	}
}
