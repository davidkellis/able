package moduleenv

import (
	"os"
	"path/filepath"
	"testing"

	"able/interpreter-go/pkg/driver"
)

// Checking a file of the stdlib that the environment names must not look for
// another stdlib: the entry's own root is the configured one.
func TestEntryInsideEnvironmentStdlib(t *testing.T) {
	src := filepath.Join(t.TempDir(), "able-stdlib", "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "package.yml"), []byte("name: able\nversion: 0.1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ABLE_PATH", "ABLE_MODULE_PATHS"} {
		t.Setenv(name, "")
	}
	t.Setenv("ABLE_HOME", t.TempDir())
	t.Setenv("ABLE_STDLIB_ROOT", filepath.Dir(src))
	paths, err := CollectSearchPaths(src, SearchPathOptions{EnsureStdlib: func() (string, error) {
		t.Error("looked for a release stdlib")
		return "", os.ErrNotExist
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		if path.Path == src && path.StdlibSource != driver.StdlibSourceEnv {
			t.Errorf("source class %v", path.StdlibSource)
		}
	}
}
