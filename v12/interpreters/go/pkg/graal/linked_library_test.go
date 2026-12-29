package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The second definition that imports a package links to the functions the
// first one lowered.
func TestLinkedLibraryIsNotLoweredAgain(t *testing.T) {
	testCompilerEnvironment(t)
	dir := t.TempDir()
	entry := filepath.Join(dir, "main.able")
	if err := os.WriteFile(entry, []byte("fn main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	compile := func(name, source string, flags ...string) (string, []byte) {
		t.Helper()
		input, output := filepath.Join(dir, name+".able"), filepath.Join(dir, name+".jar")
		if err := os.WriteFile(input, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		args := append([]string{"-quiet", "-dynamic-source", "-context-entry", entry, "-o", output}, flags...)
		if code := Run(append(args, input)); code != 0 {
			t.Fatalf("%s: exit %d", name, code)
		}
		jar, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		return output, jar
	}
	const imports = "import able.collections.linked_list.{LinkedList}\n"
	first, jar := compile("first", imports+"fn one() -> i32 { l: LinkedList i32 = LinkedList.new(); l.push_back(1); l.len() }\n")
	if !strings.Contains(jarEntry(t, jar, linkedLibraryPath), "P\table.collections.linked_list\t") {
		t.Fatal("the first definition does not offer its library functions")
	}
	second := imports + "fn two(l: LinkedList i32) -> i32 { l.push_back(2); l.push_front(3); l.len() }\n"
	rows := func(jar []byte, source string) (linked, late bool) {
		for _, line := range strings.Split(jarEntry(t, jar, lateBodiesPath), "\n") {
			row := strings.Split(line, "\t")
			if len(row) == 4 && row[1] == source && strings.Contains(row[0], "i32") && strings.Contains(row[0], "LinkedList_i32") {
				linked, late = linked || row[3] == "linked", true
			}
		}
		return
	}
	_, alone := compile("alone", second)
	if _, late := rows(alone, "push_back"); late {
		t.Error("push_back is not lowered without a linked library")
	}
	_, linked := compile("second", second, "-linked-library", first)
	if link, _ := rows(linked, "push_back"); !link {
		t.Error("push_back is lowered again")
	}
	if _, late := rows(linked, "push_front"); late {
		t.Error("push_front, which the first definition does not have, is left out")
	}
}
