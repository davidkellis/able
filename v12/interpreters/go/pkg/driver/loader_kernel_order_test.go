package driver

import (
	"os"
	"path/filepath"
	"testing"
)

// Every package depends on the kernel without importing it, so the kernel
// must come first in load (evaluation) order even when another package's
// name sorts before "able.kernel".
func TestLoaderOrdersKernelBeforePackagesNamedBeforeIt(t *testing.T) {
	root := t.TempDir()
	kernelSrc := filepath.Join(root, "kernel", "src")
	if err := os.MkdirAll(kernelSrc, 0o755); err != nil {
		t.Fatalf("mkdir kernel src: %v", err)
	}
	writeFile(t, filepath.Join(root, "kernel", "package.yml"), "name: kernel\n")
	writeFile(t, filepath.Join(kernelSrc, "kernel.able"), "interface Marker for T {}\n")

	appDir := filepath.Join(root, "aaa")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		t.Fatalf("mkdir app dir: %v", err)
	}
	writeFile(t, filepath.Join(appDir, "package.yml"), "name: aaa\n")
	entryPath := filepath.Join(appDir, "main.able")
	writeFile(t, entryPath, "struct P {}\nimpl Marker for P {}\nfn main() -> void {}\n")

	loader, err := NewLoader([]SearchPath{{Path: kernelSrc, Kind: RootStdlib}})
	if err != nil {
		t.Fatalf("NewLoader: %v", err)
	}
	defer loader.Close()
	program, err := loader.Load(entryPath)
	if err != nil {
		t.Fatalf("loader.Load: %v", err)
	}
	kernelAt, entryAt := -1, -1
	for i, mod := range program.Modules {
		switch mod.Package {
		case "able.kernel":
			kernelAt = i
		case "aaa":
			entryAt = i
		}
	}
	if kernelAt < 0 || entryAt < 0 || kernelAt > entryAt {
		names := []string{}
		for _, mod := range program.Modules {
			names = append(names, mod.Package)
		}
		t.Fatalf("kernel must load before aaa; order %v", names)
	}
}
