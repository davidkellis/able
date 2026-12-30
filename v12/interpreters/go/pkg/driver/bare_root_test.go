package driver

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeSources(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, source := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func loadNames(t *testing.T, entry string, paths ...SearchPath) ([]string, error) {
	t.Helper()
	loader, err := NewLoader(paths)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	program, err := loader.LoadWithOptions(entry, LoadOptions{KernelProvided: true})
	if err != nil {
		return nil, err
	}
	var names []string
	for _, module := range program.Modules {
		names = append(names, module.Package)
	}
	slices.Sort(names)
	return names, nil
}

// A script in a directory without package.yml, such as a home directory,
// reads only the directories its imports name. Broken sources and unreadable
// directories elsewhere below it do not matter.
func TestBareRootReadsOnlyImportedDirectories(t *testing.T) {
	root := filepath.Join(t.TempDir(), "home")
	writeSources(t, root, map[string]string{
		"main.able":             "import home.tools.text_kit\nimport home.tools.extra\nfn main() -> void {}\n",
		"tools/text-kit/a.able": "import home.deep.er.{three}\nfn one() -> i32 { 1 }\n",
		"tools/more.able":       "package extra\nfn two() -> i32 { 2 }\n",
		"tools/broken.able":     "package text_kit\nfn four() -> i32 { 4 }\n",
		"deep/er/b.able":        "fn three() -> i32 { 3 }\n",
		"other/broken.able":     "package a.b.c\n",
		"locked/x.able":         "fn x() -> i32 { 1 }\n",
	})
	locked := filepath.Join(root, "locked")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	want := []string{"home", "home.deep.er", "home.tools.extra", "home.tools.text_kit"}

	names, err := loadNames(t, filepath.Join(root, "main.able"))
	if err != nil || !slices.Equal(names, want) {
		t.Fatalf("beside the entry: %v, %v", names, err)
	}

	// The same directory as the working directory of a script elsewhere.
	script := filepath.Join(t.TempDir(), "scripts")
	writeSources(t, script, map[string]string{"run.able": "import home.tools.extra\nfn main() -> void {}\n"})
	names, err = loadNames(t, filepath.Join(script, "run.able"), SearchPath{Path: root, Kind: RootUser})
	if err != nil || !slices.Equal(names, []string{"home.tools.extra", "scripts"}) {
		t.Fatalf("as a search path: %v, %v", names, err)
	}

	writeSources(t, script, map[string]string{"run.able": "import home.tools.missing\nfn main() -> void {}\n"})
	if _, err = loadNames(t, filepath.Join(script, "run.able"), SearchPath{Path: root, Kind: RootUser}); err == nil || !strings.Contains(err.Error(), "home.tools.missing") {
		t.Fatalf("missing package: %v", err)
	}
}

func TestBareRootsWithTheSamePackageCollide(t *testing.T) {
	base := t.TempDir()
	for _, parent := range []string{"a", "b"} {
		writeSources(t, filepath.Join(base, parent, "home"), map[string]string{"util/u.able": "fn u() -> i32 { 1 }\n"})
	}
	script := filepath.Join(base, "scripts", "run.able")
	writeSources(t, filepath.Dir(script), map[string]string{"run.able": "import home.util\nfn main() -> void {}\n"})
	_, err := loadNames(t, script, SearchPath{Path: filepath.Join(base, "a", "home")}, SearchPath{Path: filepath.Join(base, "b", "home")})
	if err == nil || !strings.Contains(err.Error(), "found in multiple roots") {
		t.Fatalf("collision: %v", err)
	}
}

func TestSourceFingerprintOfBareRoots(t *testing.T) {
	base := t.TempDir()
	home, other := filepath.Join(base, "home"), filepath.Join(base, "other")
	writeSources(t, home, map[string]string{
		"main.able":     "import home.used\nimport other.lib\nfn main() -> void {}\n",
		"used/a.able":   "fn a() -> i32 { 1 }\n",
		"unused/b.able": "fn b() -> i32 { 1 }\n",
	})
	writeSources(t, other, map[string]string{"lib/l.able": "import home . late\nfn l() -> i32 { 1 }\n"})
	entry := filepath.Join(home, "main.able")
	fingerprint := func() []byte {
		t.Helper()
		sum, err := SourceFingerprint(entry, []SearchPath{{Path: other, Kind: RootUser}})
		if err != nil {
			t.Fatal(err)
		}
		return sum
	}
	last := fingerprint()
	for _, step := range []struct {
		root, name string
		changes    bool
	}{
		{home, "unused/b.able", false},
		{home, "used/a.able", true},
		{home, "used/new.able", true},
		{home, "used.able", true}, // may declare a package that is imported
		{other, "lib/l2.able", true},
		{home, "late/z.able", true}, // imported from the other root
		{home, "package.yml", true},
	} {
		writeSources(t, step.root, map[string]string{step.name: "name: home\n# changed\n"})
		if next := fingerprint(); bytes.Equal(next, last) == step.changes {
			t.Errorf("after writing %s: changed = %v", step.name, !step.changes)
		} else {
			last = next
		}
	}
}
