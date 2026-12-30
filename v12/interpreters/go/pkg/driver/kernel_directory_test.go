package driver

import (
	"os"
	"path/filepath"
	"testing"
)

// A directory that is only called kernel, or that holds a project of another
// name, is an ordinary one: its package is not the kernel's.
func TestDirectoryCalledKernelIsOrdinary(t *testing.T) {
	for _, test := range []struct{ name, manifest, pkg string }{
		{"without a manifest", "", "kernel"},
		{"project of another name", "name: app\n", "app"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			real := filepath.Join(root, "installed", "kernel", "src")
			dir := filepath.Join(root, "work", "kernel")
			for _, path := range []string{real, filepath.Join(dir, "tools")} {
				if err := os.MkdirAll(path, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			writeFile(t, filepath.Join(real, "boot.able"), "fn ready() -> bool { true }\n")
			writeFile(t, filepath.Join(root, "installed", "kernel", "package.yml"), "name: kernel\n")
			writeFile(t, filepath.Join(dir, "tools", "tools.able"), "fn answer() -> i32 { 42 }\n")
			if test.manifest != "" {
				writeFile(t, filepath.Join(dir, "package.yml"), test.manifest)
			}
			entry := filepath.Join(dir, "hello.able")
			writeFile(t, entry, "import "+test.pkg+".tools.{answer}\nfn main() -> void { answer() }\n")
			loader, err := NewLoader([]SearchPath{{Path: real, Kind: RootStdlib}, {Path: dir, Kind: RootUser}})
			if err != nil {
				t.Fatal(err)
			}
			defer loader.Close()
			program, err := loader.Load(entry)
			if err != nil {
				t.Fatal(err)
			}
			if program.Entry.Package != test.pkg {
				t.Fatalf("entry package is %q, want %q", program.Entry.Package, test.pkg)
			}
		})
	}
}
