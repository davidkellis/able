package graal

import (
	"os"
	"path/filepath"
	"testing"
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
