package parser

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"able/interpreter-go/internal/reporoot"
	"able/interpreter-go/pkg/ast"
)

// Every source file of the kernel and of the fixtures reads back as parsed.
func TestStoredModulesEqualParsedOnes(t *testing.T) {
	root := filepath.Join(reporoot.Path(), "v12")
	fixtures, _ := filepath.Glob(filepath.Join(root, "fixtures", "exec", "*", "*.able"))
	kernel, _ := filepath.Glob(filepath.Join(root, "kernel", "src", "*.able"))
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	modules := 0
	for _, path := range append(kernel, fixtures...) {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		module, err := p.ParseModule(source)
		if err != nil {
			continue
		}
		modules++
		read, err := ast.Decode(ast.Encode(module))
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if !reflect.DeepEqual(ast.Node(module), read) || ast.IsTree(module) != ast.IsTree(read) {
			t.Fatalf("%s: the stored tree differs", path)
		}
	}
	if modules < 1000 || len(kernel) == 0 {
		t.Fatalf("only %d modules", modules)
	}
}

func TestDamagedStoredModuleIsParsedAgain(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "compiler")
	StoreModules(func() string { return directory })
	defer func() { moduleStore.directory = nil }()
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	source := []byte("fn answer() -> i32 { 42 }\n")
	want, err := p.ParseLibraryModule(source)
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(directory, "*.ast"))
	if len(files) != 1 {
		t.Fatalf("stored %d modules", len(files))
	}
	whole, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, damaged := range [][]byte{nil, whole[:len(whole)/2], append([]byte{whole[0] ^ 1}, whole[1:]...), whole} {
		if err := os.WriteFile(files[0], damaged, 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := p.ParseLibraryModule(source)
		if err != nil || !reflect.DeepEqual(want, got) {
			t.Fatalf("read %v, %v", got, err)
		}
	}
	if _, err := p.ParseLibraryModule([]byte("fn (")); err == nil {
		t.Fatal("a wrong module was accepted")
	}
}
