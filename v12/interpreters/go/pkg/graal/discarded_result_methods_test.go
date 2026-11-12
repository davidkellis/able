package graal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiscardedUnitResultPreservesValuesCleanupAndCallables(t *testing.T) {
	source := `fn visit(n:i64) {
 if n==0 {return}
 do {if n==1 {return}} ensure {print(n)}
 if n>1 {visit(n-1)}
}

fn empty()->?i64 {nil}
fn guarded(flag:bool) {
 if flag {return}
 empty()!
 if flag {nil}
}
fn main() {
 visit(3_i64)
 print(visit(0_i64));print(visit(-1_i64))
 callback:(i64 -> (nil | void)):=visit
 print(callback(0_i64));print(callback(-1_i64))
 guarded(false);print("continued");print(guarded(false))
}`
	jar := compileJar(t, "discarded_unit.able", source)
	if got := runJar(t, graalJava(t), jar); got != "3\n2\n1\nvoid\n-1\nnil\nvoid\n-1\nnil\ncontinued\nnil\n" {
		t.Fatalf("discarded result semantics: %q", got)
	}
	javap := filepath.Join(filepath.Dir(graalJava(t)), "javap")
	dump, err := exec.Command(javap, "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil {
		t.Fatalf("javap: %v\n%s", err, dump)
	}
	if !strings.Contains(string(dump), "visit$discard:(J)V") || strings.Contains(string(dump), "guarded$discard") {
		t.Fatalf("missing discarded-result entry or unsafe propagation optimization:\n%s", dump)
	}
}

func TestDiscardedUnitResultPreservesErrorDiagnostics(t *testing.T) {
	source := `fn visit(n:i64) {
 if n==0 {return}
 print(1_i64 // 0_i64)
 if n>1 {visit(n-1)}
}
fn main() {visit(2_i64)}`
	message := jarFailure(t, compileJar(t, "discarded_error.able", source))
	if !strings.Contains(message, "discarded_error.able:3:8 division by zero") || strings.Contains(message, "$discard") {
		t.Fatalf("discarded call changed source error: %q", message)
	}
}

func TestDiscardedUnitResultSharesImportedAliasEntry(t *testing.T) {
	files := map[string]string{
		"package.yml": "name: discarded_aliases\n",
		"main.able": `package main
import discarded_aliases.provider.{visit::first,visit::second}
fn main() {first(false);second(false);print(first(true))}`,
		"provider.able": `package provider
fn visit(flag:bool) {print("visit");if flag {return};if flag {visit(false)}}`,
	}
	root := t.TempDir()
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	runImplementationEntry(t, filepath.Join(root, "main.able"), "visit\nvisit\nvisit\nvoid\n")
}
