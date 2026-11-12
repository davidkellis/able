package graal

import (
	"os"
	"path/filepath"
	"testing"
)

var importedSingletonSources = map[string]string{
	"package.yml": "name: singleton_scope\n",
	"defs.able": `package defs
struct Red {}
struct Blue {}
union Color = Red|Blue`,
	"facade.able": `package facade
import singleton_scope.defs.{Red,Blue,Color::ColorType}
type Color = ColorType
type First = Red
type Second = Blue
First := Red
Second := Blue`,
	"main.able": `package main
import singleton_scope.facade.{Color,First,Second}
fn label(value:Color)->String {value match {case First=>"red",case Second=>"blue"}}
fn shadow(value:Color,First:i32)->String {value match {case First=>"bound"}}
fn main() {print(label(First));print(label(Second));print(shadow(First,0));print(shadow(Second,0))}`,
}

func TestImportedSingletonAliasesRemainValuePatterns(t *testing.T) {
	root := t.TempDir()
	for name, source := range importedSingletonSources {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	body, err := compileFile(filepath.Join(root, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "singletons.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "red\nblue\nbound\nbound\n" {
		t.Fatalf("singleton patterns: %q", got)
	}
}
