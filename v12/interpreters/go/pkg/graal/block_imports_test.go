package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

const blockImportsLibrary = `package lib
fn label() -> String { "lib label" }
fn other() -> String { "lib other" }
`

const blockImportsMain = `package main
struct Holder { label: String }
fn label() -> String { "main label" }
fn main() {
  holder := Holder { label: "field" }
  do {
    import block_imports.lib.{label}
    print(label())
    print(holder.label)
    do {
      import block_imports.lib.{other::label}
      print(label())
    }
    print(label())
    do {
      label := "local"
      print(label)
    }
  }
  print(label())
  do {
    import block_imports.lib::library
    print(library.other())
  }
}`

const blockImportsWildcardMain = `package main
fn label() -> String { "main label" }
fn from_function() -> String {
  import block_imports.lib.*
  other()
}
fn main() {
  print(label())
  do {
    import block_imports.lib.*
    print(label())
    print(other())
    do {
      label := "local"
      print(label)
    }
    print(label())
  }
  print(label())
  print(from_function())
  do {
    import block_imports.lib.*
  }
  print(label())
}`

// Spec 13.4: an import inside a block binds its names for the rest of that
// block only. A nested import shadows an outer one, a local in a nested
// block shadows the import, and a field of the same name is not the import.
func TestBlockImportsBindNamesForTheRestOfTheirBlock(t *testing.T) {
	root := t.TempDir()
	for name, source := range map[string]string{"package.yml": "name: block_imports\n", "lib.able": blockImportsLibrary, "main.able": blockImportsMain} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	runImplementationEntry(t, filepath.Join(root, "main.able"), "lib label\nfield\nlib other\nlib label\nlocal\nmain label\nlib other\n")
}

func TestBlockImportsWildcardBindsNamesForTheRestOfItsBlock(t *testing.T) {
	root := t.TempDir()
	for name, source := range map[string]string{"package.yml": "name: block_imports\n", "lib.able": blockImportsLibrary, "main.able": blockImportsWildcardMain} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	runImplementationEntry(t, filepath.Join(root, "main.able"), "main label\nlib label\nlib other\nlocal\nlib label\nmain label\nlib other\nmain label\n")
}

func TestBlockImportsWildcardSelectsReferencedPublicDeclarations(t *testing.T) {
	resetCompileState()
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	library, err := p.ParseModule([]byte(`fn label() -> String { "public" }
private fn hidden() -> String { "private" }
fn unused() -> String { "unused" }
struct Thing { value: String }
union Choice = Thing | String
interface Readable for Self { fn read(self: Self) -> String }
type Alias = Thing
private type Hidden = Thing
methods Hidden {
  fn read(self: Self) -> String { self.value }
  fn #short() -> String { self.value }
  fn make() -> Self { Thing { value: "static" } }
  private fn secret(self: Self) -> String { self.value }
}
fn main() {}
extern java fn host() -> String { return "host"; }
`))
	if err != nil {
		t.Fatal(err)
	}
	module, err := p.ParseModule([]byte(`fn main() {
  import block_imports.lib.*
  print(label, hidden, Thing, Choice, Readable, Alias, Hidden, read, short, make, secret, host)
  print(holder.unused)
}`))
	if err != nil {
		t.Fatal(err)
	}
	scope, err := compilePackage("block_imports.lib", library, "", map[string]*pkgScope{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := hoistBlockImports(module, map[string]*pkgScope{"block_imports.lib": scope}); err != nil {
		t.Fatal(err)
	}
	if len(module.Imports) != 1 || module.Imports[0].IsWildcard {
		t.Fatalf("wildcard was not expanded: %v", module.Imports)
	}
	var selected []string
	for _, selector := range module.Imports[0].Selectors {
		selected = append(selected, selector.Name.Name)
		if selector.Alias == nil || !strings.HasPrefix(selector.Alias.Name, "$import_") {
			t.Fatalf("selector has no fresh alias: %v", selector)
		}
	}
	if got, want := strings.Join(selected, ","), "Alias,Choice,Readable,Thing,host,label,read,short"; got != want {
		t.Fatalf("wildcard selectors: %s, want %s", got, want)
	}
}

func TestBlockImportsWildcardRejectsUnloadedPackage(t *testing.T) {
	imp := ast.NewImportStatement([]*ast.Identifier{ast.ID("missing"), ast.ID("library")}, true, nil, nil)
	module := ast.NewModule([]ast.Statement{ast.Block(imp)}, nil, nil)
	if err := hoistBlockImports(module, nil); err == nil || !strings.Contains(err.Error(), "package missing.library is not loaded") {
		t.Fatalf("missing wildcard package: %v", err)
	}
}
