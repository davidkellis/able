package driver

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
)

func TestLoaderRecordsParsedSourceAndIndexedDirectorySnapshots(t *testing.T) {
	root := t.TempDir()
	entry := filepath.Join(root, "main.able")
	sibling := filepath.Join(root, "sibling.able")
	source := []byte("fn main() { value := 1 }\n")
	if err := os.WriteFile(filepath.Join(root, "package.yml"), []byte("name: snapshot\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, source, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sibling, []byte("package sibling\nfn value() -> i32 { 2 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loader, err := NewLoader([]SearchPath{{Path: root}})
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	program, err := loader.Load(entry)
	if err != nil {
		t.Fatal(err)
	}
	if len(program.Entry.SourceFiles) != 1 {
		t.Fatalf("entry source snapshots = %d", len(program.Entry.SourceFiles))
	}
	snapshot := program.Entry.SourceFiles[0]
	if snapshot.Path != entry || snapshot.Bytes != int64(len(source)) ||
		snapshot.SHA256 != sha256.Sum256(source) {
		t.Fatalf("entry source snapshot = %#v", snapshot)
	}
	inventory := program.DirectoryInventories[root]
	if len(inventory) != 2 || inventory[0] != entry || inventory[1] != sibling {
		t.Fatalf("root inventory = %v", inventory)
	}
}
