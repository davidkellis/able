package graal

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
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
