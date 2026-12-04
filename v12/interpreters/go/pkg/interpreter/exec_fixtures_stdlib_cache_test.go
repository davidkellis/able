package interpreter

import (
	"os"
	"path/filepath"
	"testing"

	"able/interpreter-go/pkg/driver"
)

// TestBuildExecSearchPathsFindsDefaultCacheStdlib covers the fallback that
// finds the stdlib in the default ABLE_HOME/pkg/src/able/<version> layout when
// neither the environment, setup.lock nor an ancestor checkout supplies one.
func TestBuildExecSearchPathsFindsDefaultCacheStdlib(t *testing.T) {
	root := isolatedStdlibTempDir(t)
	fixtureDir := filepath.Join(root, "fixture")
	cacheDir := filepath.Join(root, "cache")
	cacheBase := filepath.Join(cacheDir, "pkg", "src", "able")
	olderRoot := filepath.Join(cacheBase, "0.1.0")
	newestRoot := filepath.Join(cacheBase, "0.2.0")
	entryPath := filepath.Join(fixtureDir, "main.able")

	for _, dir := range []string{fixtureDir, filepath.Join(olderRoot, "src"), filepath.Join(newestRoot, "src")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	for root, version := range map[string]string{olderRoot: "0.1.0", newestRoot: "0.2.0"} {
		manifest := []byte("name: able\nversion: " + version + "\n")
		if err := os.WriteFile(filepath.Join(root, "package.yml"), manifest, 0o600); err != nil {
			t.Fatalf("write cache package.yml: %v", err)
		}
	}

	t.Setenv("ABLE_HOME", cacheDir)
	t.Setenv("ABLE_STDLIB_ROOT", "")
	t.Setenv("ABLE_PATH", "")
	t.Setenv("ABLE_MODULE_PATHS", "")

	paths, err := buildExecSearchPaths(entryPath, fixtureDir, fixtureManifest{})
	if err != nil {
		t.Fatalf("buildExecSearchPaths: %v", err)
	}
	want := evalSymlinksOrSelf(filepath.Join(newestRoot, "src"))
	for _, path := range paths {
		if evalSymlinksOrSelf(path.Path) != want {
			continue
		}
		if path.Kind != driver.RootStdlib || path.StdlibSource != driver.StdlibSourceCache {
			t.Fatalf("cached stdlib root %s has kind %v source %v; want stdlib from cache", path.Path, path.Kind, path.StdlibSource)
		}
		return
	}
	t.Fatalf("search paths %+v do not include the newest cached stdlib %s", paths, want)
}

// isolatedStdlibTempDir returns a temporary directory with no ancestor stdlib
// checkout, so the upward stdlib search cannot preempt the cache fallback. A
// TMPDIR inside a workspace beside able-stdlib falls back to /tmp.
func isolatedStdlibTempDir(t *testing.T) string {
	t.Helper()
	for _, base := range []string{os.TempDir(), "/tmp"} {
		info, err := os.Stat(base)
		if err != nil || !info.IsDir() {
			continue
		}
		abs, err := filepath.Abs(base)
		if err != nil || len(findStdlibRootsAbove(abs)) > 0 {
			continue
		}
		t.Setenv("TMPDIR", abs)
		return t.TempDir()
	}
	t.Skip("every temporary directory has an ancestor stdlib checkout")
	return ""
}

func findStdlibRootsAbove(dir string) []string {
	var roots []string
	for {
		for _, name := range []string{"stdlib", "able-stdlib", "able_stdlib"} {
			candidate := filepath.Join(dir, name, "src")
			if info, err := os.Stat(candidate); err == nil && info.IsDir() {
				roots = append(roots, candidate)
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return roots
		}
		dir = parent
	}
}

func evalSymlinksOrSelf(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}
