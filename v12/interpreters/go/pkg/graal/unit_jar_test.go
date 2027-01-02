package graal

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The jar of loaded code leaves out library packages that loaded programs have
// (unit_jar.go).
func TestUnitJarLeavesOutTheLibrary(t *testing.T) {
	testCompilerEnvironment(t)
	dir := t.TempDir()
	compile := func(name, source string, flags ...string) (string, []byte) {
		t.Helper()
		input, output := filepath.Join(dir, name+".able"), filepath.Join(dir, name+".jar")
		if err := os.WriteFile(input, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		if code := Run(append(append([]string{"-quiet", "-o", output}, flags...), input)); code != 0 {
			t.Fatalf("%s: exit %d", name, code)
		}
		jar, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		return output, jar
	}
	main, _ := compile("main", "import able.std\nfn main() { p := dyn.def_package(\"p\")!!\n p.def(\"fn one() -> i32 { 1 }\")!! }\n")
	dynamic := []string{"-dynamic-source", "-context-entry", filepath.Join(dir, "main.able"), "-linked-library", main}
	classes := func(jar []byte) (count int, list string) {
		archive, err := zip.NewReader(bytes.NewReader(jar), int64(len(jar)))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range archive.File {
			if strings.HasSuffix(file.Name, ".class") {
				count, list = count+1, list+file.Name+"\n"
			}
		}
		return
	}
	contents := func(jar []byte) string { return jarEntry(t, jar, linkedLibraryPath) }

	// main has the library: only what the code itself is remains.
	_, small := compile("small", "import able.std\nstruct Mine { n: i32 }\nfn two() -> i32 { [Mine { n: 1 }].map { m => m.n }.len() }\n", dynamic...)
	if count, list := classes(small); count > 60 || !strings.Contains(list, "Mine") {
		t.Errorf("a unit has %d classes:\n%s", count, list)
	}
	if strings.Contains(contents(small), "W\t") {
		t.Error("a unit without the library says that it has it")
	}

	// No loaded program has this package: the unit has it whole.
	const list = "import able.collections.linked_list.{LinkedList}\n"
	first, whole := compile("first", list+"fn three() -> i32 { l: LinkedList i32 = LinkedList.new(); l.push_back(1); l.len() }\n", dynamic...)
	if rows := contents(whole); !strings.Contains(rows, "W\table.collections.linked_list\t") || !strings.Contains(rows, "U\n") && !strings.Contains(rows, "U\t") {
		t.Errorf("the first unit with a package does not offer it:\n%s", rows)
	}
	_, next := compile("next", list+"fn four() -> i32 { l: LinkedList i64 = LinkedList.new(); l.push_front(1); l.len() }\n", append(dynamic, "-linked-library", first)...)
	wholeCount, _ := classes(whole)
	if count, names := classes(next); count*3 > wholeCount {
		t.Errorf("the next unit has %d classes, the first had %d:\n%s", count, wholeCount, names)
	}
}

// A value that loaded code turns into an interface of the program is compared
// with the types of the library. That leaves their classes out of the jar, and
// the next jar can link to it.
func TestUnitJarOnlyComparesWithLibraryTypes(t *testing.T) {
	testCompilerEnvironment(t)
	dir, units := t.TempDir(), t.TempDir()
	write := func(dir, name, text string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	compile := func(name, input string, flags ...string) string {
		t.Helper()
		output := filepath.Join(units, name+".jar")
		if code := Run(append(append([]string{"-quiet", "-o", output}, flags...), input)); code != 0 {
			t.Fatalf("%s: exit %d", name, code)
		}
		return output
	}
	write(dir, "package.yml", "name: shop\n")
	main := write(dir, "main.able", "import able.std\ninterface Rule for T { fn apply(self: Self, n: i64) -> i64 }\nstruct Base { add: i64 }\nimpl Rule for Base { fn apply(self, n) { n + self.add } }\nfn main() { p := dyn.def_package(\"p\")!!\n p.def(\"fn one() -> i32 { 1 }\")!! }\n")
	flags := []string{"-dynamic-source", "-context-entry", main, "-linked-library", compile("main", main)}
	source := "import able.std\nimport shop.{Rule, Base}\nstruct Twice { inner: Rule }\nimpl Rule for Twice { fn apply(self, n) { self.inner.apply(n) * 2 } }\nfn make(k: i64) { Twice { inner: Base { add: k } } }\nfn rule(r: Rule, n: i64) -> i64 { r.apply(n) }\nfn words(s: String) { s.split(\" \").len() + %d }\n"
	for i, name := range []string{"first", "second"} {
		jar := compile(name, write(units, name+".able", strings.Replace(source, "%d", strconv.Itoa(i), 1)), flags...)
		body, err := os.ReadFile(jar)
		if err != nil {
			t.Fatal(err)
		}
		archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
		if err != nil {
			t.Fatal(err)
		}
		tests := false
		for _, file := range archive.File {
			tests = tests || strings.HasPrefix(file.Name, interfaceMissClass)
			if strings.Contains(file.Name, "_Partition_") || strings.Contains(file.Name, "_DateTime.") {
				t.Errorf("the %s unit has %s", name, file.Name)
			}
		}
		if !tests {
			t.Errorf("the %s unit compares with no types, so it no longer tests this", name)
		}
		flags = append(flags, "-linked-library", jar)
	}
}
