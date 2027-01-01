package graal

import (
	"os"
	"path/filepath"
	"testing"
)

// A process that compiles several definitions checks the library once: the
// second definition takes the facts about library functions that the first one
// left, and compiles to the same classes as without them.
func TestLibraryIsCheckedOncePerProcess(t *testing.T) {
	t.Setenv("ABLE_MODULE_PATHS", "")
	path := filepath.Join(t.TempDir(), "dyn.able")
	source := "import able.std\nfn g(n: i64) -> i64 { [n, 2].map { x => x * 2 }.sum() }\n"
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	keptLibraryFacts.source, keptLibraryFacts.facts = "", nil
	var bodies [2][]byte
	var facts [2]*libraryFacts
	for i := range bodies {
		forgetCompilation()
		body, err := compileFileWithContext(path, path, true)
		if err != nil {
			t.Fatal(err)
		}
		bodies[i], facts[i] = body, keptLibraryFacts.facts
	}
	forgetCompilation()
	if facts[0] == nil || len(facts[0].files) == 0 {
		t.Fatal("no facts are kept, so the program no longer tests them")
	}
	if facts[1] != facts[0] {
		t.Error("the second definition checked the library again")
	}
	if string(bodies[0]) != string(bodies[1]) {
		t.Error("the second definition differs: " + differingEntries(bodies[1], bodies[0]))
	}
}
