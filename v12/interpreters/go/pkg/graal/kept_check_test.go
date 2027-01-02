package graal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The checker that a server keeps after the packages a unit imports gives the
// facts that one for the whole program does, after any other units.
func TestKeptCheckerMatchesWholeCheck(t *testing.T) {
	t.Setenv("ABLE_MODULE_PATHS", "")
	path := filepath.Join(t.TempDir(), "dyn.able")
	units := []string{
		"fn g(n: i64) -> i64 { [n, 2].map { x => x * 2 }.sum() }",
		"struct Twice { n: i64 }\nimpl Display for Twice { fn to_string(self: Self) -> String { `${self.n.pow(2) * 2}` } }\nfn twice(x) { Twice { n: x } }\nfn t() { twice(3).to_string() }",
		"items := Array.new()\nfn add(x: String) { items.push(x) }\nfn k() { { a => a.len() * 2 } }\nfn u() { k()(\"abc\") }",
		"fn wrong(n: i64) -> String { [n].missing() * 2 }",
		"fn g(n: i64) -> i64 { [n, 2].map { x => x * 2 }.sum() }",
	}
	compile := func(keep bool, source string) []byte {
		t.Helper()
		if err := os.WriteFile(path, []byte("import able.std\n"+source+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		previous := keepsLibraries
		keepsLibraries = keep
		defer func() { keepsLibraries = previous }()
		keptLibraryFacts.source, keptLibraryFacts.facts = "", nil
		forgetCompilation()
		defer forgetCompilation()
		body, err := compileFileWithContext(path, path, true)
		if err != nil {
			return []byte(err.Error())
		}
		return body
	}
	keptChecks = nil
	defer func() { keptChecks, keptLibraries = nil, nil }()
	var first *keptCheck
	for i, source := range units {
		got, want := compile(true, source), compile(false, source)
		if string(got) != string(want) {
			what := fmt.Sprintf("%.300q, not %.300q", got, want)
			if strings.HasPrefix(string(want), "PK") {
				what = differingEntries(got, want)
			}
			t.Errorf("unit %d differs: %s", i, what)
		}
		if first == nil && len(keptChecks) == 1 {
			first = keptChecks[0]
		}
	}
	if first == nil {
		t.Fatal("no checked packages are kept")
	}
	if len(keptChecks) != 1 || keptChecks[0] != first {
		t.Errorf("%d kept checkers; the packages were checked again", len(keptChecks))
	}
}
