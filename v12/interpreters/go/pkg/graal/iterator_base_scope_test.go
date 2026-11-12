package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDerivedIteratorUsesBaseArgumentsAndDeclaringSentinel(t *testing.T) {
	root := t.TempDir()
	for name, source := range iteratorScopeSources {
		switch name {
		case "contracts.able":
			source += "\ninterface Read K V for Self : Iterator V {}"
		case "collection.able":
			source = strings.Replace(source, "{Iterator,Iterable,IteratorEnd}", "{Iterator,Iterable,IteratorEnd,Read}", 1)
			source = strings.Replace(source, "impl Iterator i32 for Cursor", "impl Read String i32 for Cursor", 1)
			source += "\nfn read(closes:Array i32)->Read String i32 {Cursor {next_value:0,closes}}"
		case "main.able":
			source = strings.Replace(source, "{Sequence,Cursor}", "{Sequence,Cursor,read}", 1)
			source = strings.Replace(source, "for value in Cursor {next_value:0,closes}", "for value in read(closes)", 1)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	jar, err := compileFile(filepath.Join(root, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "derived_iterator.jar")
	if err := os.WriteFile(path, jar, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "3\n1\n0\n2\n" {
		t.Fatalf("derived iterator sentinel/element/cleanup: %q", got)
	}
}

func TestGeneratorDoesNotInventDerivedIteratorRequirements(t *testing.T) {
	source := `struct IteratorEnd {}
interface Iterator T {fn next(self:Self)->T|IteratorEnd;fn close(self:Self)->void}
interface Sized T for Self : Iterator T {fn size(self:Self)->u64}
fn accept(value:Sized i32) {}
fn main() {accept(Iterator i32 {gen=>gen.yield(1)})}`
	valid := strings.Replace(source, "fn accept(value:Sized i32)", "fn accept(value:Iterator i32)", 1)
	if _, err := compileSource("generator_base_obligation.able", []byte(valid)); err != nil {
		t.Fatalf("ordinary generator protocol rejected: %v", err)
	}
	if _, err := compileSource("generator_size_obligation.able", []byte(source)); err == nil {
		t.Fatal("generator acquired an undeclared size implementation")
	}
}
