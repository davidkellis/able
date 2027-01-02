package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A class of the library is the same in every program that can load other
// code: in a program, in a package it loads at run time and in code it defines,
// wherever the files lie and whatever generic methods each of them uses.
func TestLibraryClassesAreTheSameInEveryProgram(t *testing.T) {
	testCompilerEnvironment(t)
	const imports = `import able.std.*
import able.json
import able.cli
import able.log
import able.uuid
import able.numbers.decimal
import able.collections.deque.{Deque}
import able.collections.linked_list.{LinkedList}
`
	defer forgetCompilation()
	compile := func(name, source string, flags ...string) (string, []byte) {
		t.Helper()
		dir := filepath.Join(t.TempDir(), name) // another directory for each
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		input, output := filepath.Join(dir, "main.able"), filepath.Join(dir, "out.jar")
		if err := os.WriteFile(input, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		forgetCompilation() // as a new process or the compile server starts
		if code := Run(append(append([]string{"-quiet", "-o", output}, flags...), input)); code != 0 {
			t.Fatalf("%s: exit %d", name, code)
		}
		jar, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		return output, jar
	}
	_, jar := compile("program", imports+`fn main() {
  dyn.def_package("dd")!!
  print([1, 2, 3].iterator().map(fn(x: i32) -> i64 { x as i64 }).to_array())
  print([1, 2].iterator().join("-"))
  print(Deque.from([1, 2]).len())
}
`)
	want := nominalImages([]byte(jarEntry(t, jar, interfaceProofsPath)))
	compare := func(name string, jar []byte) {
		t.Helper()
		shared := 0
		for class, image := range nominalImages([]byte(jarEntry(t, jar, interfaceProofsPath))) {
			// A projection is code of its program, not the class of a value.
			if want[class] == "" || strings.HasPrefix(class, "able/prog/SemanticProject_") {
				continue
			}
			shared++
			if image != want[class] {
				t.Errorf("%s: %s differs", name, class)
			}
		}
		if shared < 200 {
			t.Errorf("%s: only %d classes compared", name, shared)
		}
	}
	// Code leaves out a library that the linked programs have completely
	// (unit_jar.go). This program lacks packages, so the code has its own copy
	// of what it imports, and links to the rest.
	partial, _ := compile("partial", "import able.std.*\nfn main() { dyn.def_package(\"dd\")!! }\n")
	const code = imports + `fn texts(it: Iterator i32) -> void {
  print(it.map(fn(x: i32) -> String { x.to_string() }).filter(fn(s: String) -> bool { s != "2" }).to_array())
}
fn queue(items: LinkedList u8) -> void { print(items.iterator().map(fn(x: u8) -> bool { x > 1 }).to_array()) }
`
	_, jar = compile("source", code, "-dynamic-source", "-linked-library", partial)
	compare("source", jar)
	if !strings.Contains(jarEntry(t, jar, lateBodiesPath), "\tlinked\n") {
		t.Error("the source links to nothing of the program")
	}
	for _, name := range []string{"able.json", "able.log", "able.collections.linked_list", "able.numbers.decimal", "able.core.iteration"} {
		// Each has variables of its own; some then cannot link (able.json).
		flags := []string{"-dynamic-package", name}
		if name != "able.core.iteration" { // partial has all of it
			flags = append(flags, "-linked-library", partial)
		}
		_, jar := compile("package", "fn main() {}\n", flags...)
		compare(name, jar)
	}
}

// What fails while a package is read at run time is part of the error that
// its missing methods give, not hidden by it.
func TestUnreadablePackageIsNamedInTheError(t *testing.T) {
	testCompilerEnvironment(t)
	compiler := os.Getenv("ABLEGRAAL")
	if compiler == "" {
		compiler = buildAblegraal(t)
	}
	dir := t.TempDir()
	broken := filepath.Join(dir, "compiler")
	script := "#!/bin/sh\ncase \" $* \" in *\" -dynamic-package \"*) echo disk full; exit 1;; esac\nexec '" + compiler + "' \"$@\"\n"
	if err := os.WriteFile(broken, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	entry, jar := filepath.Join(dir, "main.able"), filepath.Join(dir, "main.jar")
	source := `struct P { x: i32 }
methods P { fn twice(self: Self) -> i32 { self.x * 2 } }
fn main() {
  p := dyn.def_package("other")!!
  p.def("fn double(x) { x.twice() }")!!
  dynimport other.{double}
  do { print(double(P { x: 1 })) } rescue { case e: Error => print(e.message()) }
}
`
	if err := os.WriteFile(entry, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	forgetCompilation()
	defer forgetCompilation()
	if code := Run([]string{"-quiet", "-o", jar, entry}); code != 0 {
		t.Fatalf("exit %d", code)
	}
	t.Setenv("ABLE_GRAAL_SERVE", "off")
	t.Setenv("ABLEGRAAL", broken)
	if got := runJar(t, graalJava(t), jar); !strings.Contains(got, "missing field 'twice'") || !strings.Contains(got, "disk full") {
		t.Fatalf("output %q", got)
	}
}
