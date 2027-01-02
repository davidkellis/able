package driver

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadTakesKeptModulesWhileTheirSourceIsTheSame(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("package.yml", "name: kept\n")
	write("one/one.able", "import kept.two\nfn one() -> i32 { two.two() }\n")
	write("two/two.able", "fn two() -> i32 { 2 }\n")
	write("main.able", "import kept.one\nfn main() { one.one() }\n")
	load := func(kept []*Module) map[string]*Module {
		t.Helper()
		loader, err := NewLoader([]SearchPath{{Path: root}})
		if err != nil {
			t.Fatal(err)
		}
		defer loader.Close()
		program, err := loader.LoadWithOptions(filepath.Join(root, "main.able"), LoadOptions{Kept: kept})
		if err != nil {
			t.Fatal(err)
		}
		modules := map[string]*Module{}
		for _, module := range program.Modules {
			modules[module.Package] = module
		}
		return modules
	}
	first := load(nil)
	kept := []*Module{first["kept.one"], first["kept.two"]}
	if kept[0] == nil || kept[1] == nil {
		t.Fatalf("modules: %v", first)
	}
	same := load(kept)
	if same["kept.one"] != kept[0] || same["kept.two"] != kept[1] || same["kept"] == first["kept"] {
		t.Error("the kept modules were not taken, or others too")
	}
	write("two/two.able", "fn two() -> i32 { 3 }\n")
	changed := load(kept)
	if changed["kept.one"] != kept[0] || changed["kept.two"] == kept[1] {
		t.Error("a changed file did not replace its module alone")
	}
	write("two/two.able", "fn two() -> i32 { 2 }\n")
	write("two/more.able", "fn more() -> i32 { 1 }\n")
	if added := load(kept); added["kept.two"] == kept[1] || len(added["kept.two"].Files) != 2 {
		t.Error("another file of a package was not seen")
	}
}
