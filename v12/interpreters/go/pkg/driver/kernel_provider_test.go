package driver

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackendKernelProviderPreservesExplicitImports(t *testing.T) {
	root := t.TempDir()
	kernel := filepath.Join(root, "kernel", "src")
	if err := os.MkdirAll(kernel, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "kernel", "package.yml"), "name: kernel\n")
	writeFile(t, filepath.Join(kernel, "boot.able"), "package boot\nfn ready()->bool {true}\n")
	entry := filepath.Join(root, "main.able")
	writeFile(t, entry, "package main\nfn main() {}\n")
	loader, err := NewLoader([]SearchPath{{Path: kernel, Kind: RootStdlib}})
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	program, err := loader.LoadWithOptions(entry, LoadOptions{KernelProvided: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(program.Modules) != 1 {
		t.Fatalf("backend-provided kernel loaded source modules: %d", len(program.Modules))
	}
	writeFile(t, entry, "package main\nimport able.kernel.boot\nfn main() {}\n")
	program, err = loader.LoadWithOptions(entry, LoadOptions{KernelProvided: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(program.Modules) != 2 || program.Modules[0].Package != "able.kernel.boot" {
		t.Fatalf("explicit kernel import was lost: %#v", program.Modules)
	}
}

func TestDirectoryBasenameDoesNotDeclareCanonicalStdlib(t *testing.T) {
	root := t.TempDir()
	workspace := filepath.Join(root, "able")
	stdlib := filepath.Join(root, "stdlib")
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(stdlib, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(stdlib, "package.yml"), "name: able\n")
	paths := []SearchPath{{Path: workspace, Kind: RootUser, StdlibSource: StdlibSourceWorkspace}, {Path: stdlib, Kind: RootStdlib, StdlibSource: StdlibSourceCache}}
	if _, err := ResolveCanonicalStdlibSearchPaths(paths, false); err != nil {
		t.Fatalf("directory spelling created a stdlib declaration: %v", err)
	}
}
