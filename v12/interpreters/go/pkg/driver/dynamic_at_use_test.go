package driver

import (
	"path/filepath"
	"testing"
)

func TestLoaderCanDeferDynamicSourcesWithoutChangingStaticImports(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "package.yml"), "name: deferred\n")
	entry := filepath.Join(root, "main.able")
	writeFile(t, entry, "package main\nimport deferred.fixed\ndynimport deferred.late\nfn main() {}")
	writeFile(t, filepath.Join(root, "fixed.able"), "package fixed\nfn value()->i64 {1}")
	late := filepath.Join(root, "late.able")
	writeFile(t, late, "package late\nfn value()->i64 {2}")
	loader, err := NewLoader(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	for _, deferred := range []bool{false, true} {
		program, err := loader.LoadWithOptions(entry, LoadOptions{KernelProvided: true, ResolveDynamicAtUse: deferred})
		if err != nil {
			t.Fatal(err)
		}
		found := map[string]bool{}
		for _, module := range program.Modules {
			found[module.Package] = true
		}
		if !found["deferred.fixed"] || found["deferred.late"] == deferred {
			t.Fatalf("deferred=%v packages=%v", deferred, found)
		}
	}
	writeFile(t, late, "package late\nfn broken(")
	if _, err := loader.LoadWithOptions(entry, LoadOptions{KernelProvided: true, ResolveDynamicAtUse: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := loader.LoadWithOptions(entry, LoadOptions{KernelProvided: true}); err == nil {
		t.Fatal("default loader ignored malformed dynamic source")
	}
}
