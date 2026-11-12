package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExplicitErrorExportsAndAliases(t *testing.T) {
	files := map[string]string{
		"package.yml": "name: errors\n",
		"main.able": `package main
import errors.protocol.{Error::Failure}
import errors.model.{Problem}
fn render_error(value:Failure)->String {value.message()}
fn main() {print(render_error(Problem {text:"visible"}))}`,
		"protocol.able": `package protocol
interface Error for T {fn message(self:Self)->String;fn cause(self:Self)->?Error}`,
		"model.able": `package model
import errors.protocol.{Error::Failure}
struct Problem {text:String}
impl Failure for Problem {
  fn message(self:Self)->String {self.text}
  fn cause(self:Self)->?Failure {nil}
}`,
	}
	root := t.TempDir()
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	jar, err := compileFile(filepath.Join(root, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "program.jar")
	if err := os.WriteFile(path, jar, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "visible\n" {
		t.Fatalf("Error export: %q", got)
	}
	if err := os.WriteFile(filepath.Join(root, "main.able"), []byte("package main\nimport errors.empty.{Error}\nfn main() {}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "empty.able"), []byte("package empty\nstruct Empty {}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := compileFile(filepath.Join(root, "main.able")); err == nil || !strings.Contains(err.Error(), "not exported") {
		t.Fatalf("ambient Error leaked into exports: %v", err)
	}
}
