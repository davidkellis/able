package driver

import (
	"path/filepath"
	"testing"
)

// An example inside the library's checkout, run in a directory that holds the
// installed kernel (a home directory with .able), still finds that kernel.
func TestLibraryExampleFindsKernelBelowWorkingDirectory(t *testing.T) {
	work := t.TempDir()
	kernel := filepath.Join("home", "kernel", "0.0.0", "src")
	writeSources(t, work, map[string]string{
		"able-stdlib/package.yml":            "name: able\n",
		"able-stdlib/src/text.able":          "fn text() { 1 }\n",
		"able-stdlib/examples/package.yml":   "name: examples\n",
		"able-stdlib/examples/main.able":     "package main\nfn main() {}\n",
		"home/kernel/0.0.0/package.yml":      "name: kernel\n",
		filepath.Join(kernel, "kernel.able"): "fn kernel() { 1 }\n",
	})
	at := func(parts ...string) string { return filepath.Join(append([]string{work}, parts...)...) }
	loader, err := NewLoader([]SearchPath{
		{Path: at("able-stdlib", "examples")}, {Path: at("home")},
		{Path: at("able-stdlib", "src"), Kind: RootStdlib, StdlibSource: StdlibSourceEnv},
		{Path: at(kernel), Kind: RootStdlib},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	program, err := loader.Load(at("able-stdlib", "examples", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	for _, module := range program.Modules {
		if module.Package == "able.kernel" || module.Package == "kernel" {
			return
		}
	}
	t.Fatal("the kernel is not loaded")
}
