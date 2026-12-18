package moduleenv

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"able/interpreter-go/pkg/driver"
)

func envFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func isolateEnvironment(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("ABLE_HOME", filepath.Join(root, "home"))
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	t.Setenv("ABLE_PATH", "")
	t.Setenv("ABLE_MODULE_PATHS", "")
	t.Setenv("ABLE_STDLIB_ROOT", "")
	return root
}

func TestPinnedStdlibInstallationIsAtomicAndReused(t *testing.T) {
	root := isolateEnvironment(t)
	checkout := filepath.Join(root, "home", "pkg", "src", "able", "pinned-checkout")
	envFile(t, filepath.Join(checkout, "package.yml"), "name: able\nversion: "+DefaultStdlibVersion+"\n")
	envFile(t, filepath.Join(checkout, "src", "core", "ready.able"), "fn ready()->bool {true}\n")
	fetch := func(base, url string, spec *driver.DependencySpec) (string, string, error) {
		if url != DefaultStdlibGitURL || spec.Tag != "v"+DefaultStdlibVersion {
			return "", "", fmt.Errorf("unversioned stdlib request: %s %#v", url, spec)
		}
		return "pinned-checkout", "commit", nil
	}
	var wg sync.WaitGroup
	errors := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := ensureCachedStdlib(fetch); errors <- err }()
	}
	wg.Wait()
	for range 2 {
		if err := <-errors; err != nil {
			t.Fatal(err)
		}
	}
	path, err := ensureCachedStdlib(func(string, string, *driver.DependencySpec) (string, string, error) {
		return "", "", fmt.Errorf("cache was not reused")
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(path, "core", "ready.able"))
	if err != nil || string(data) != "fn ready()->bool {true}\n" {
		t.Fatalf("cached sources: %q %v", data, err)
	}
	leftovers, err := filepath.Glob(filepath.Join(root, "home", "pkg", "src", "able", "stdlib-install-*"))
	if err != nil || len(leftovers) != 0 {
		t.Fatalf("partial installs remain: %v %v", leftovers, err)
	}
}

func TestPinnedStdlibRejectsWrongTagContents(t *testing.T) {
	root := isolateEnvironment(t)
	checkout := filepath.Join(root, "home", "pkg", "src", "able", "wrong")
	envFile(t, filepath.Join(checkout, "package.yml"), "name: able\nversion: 99.0.0\n")
	_, err := ensureCachedStdlib(func(string, string, *driver.DependencySpec) (string, string, error) { return "wrong", "commit", nil })
	if err == nil || !strings.Contains(err.Error(), "contains package able version 99.0.0") {
		t.Fatalf("wrong stdlib pin: %v", err)
	}
}

func TestEnvironmentStdlibSelectionAndCacheCollision(t *testing.T) {
	root := isolateEnvironment(t)
	src := filepath.Join(root, "external", "src")
	envFile(t, filepath.Join(root, "external", "package.yml"), "name: able\nversion: 9.0.0\n")
	envFile(t, filepath.Join(src, "ready.able"), "fn ready()->bool {true}\n")
	t.Setenv("ABLE_MODULE_PATHS", src+string(os.PathListSeparator)+filepath.Dir(src))
	options := SearchPathOptions{EnsureStdlib: func() (string, error) {
		t.Fatal("an explicit env stdlib must not trigger an unrelated install")
		return "", nil
	}}
	paths := CollectSearchPaths(root, options)
	if _, err := FinalizeSearchPaths(paths, false); err != nil {
		t.Fatalf("duplicate canonical env roots: %v", err)
	}
	cached := filepath.Join(root, "home", "pkg", "src", "able", DefaultStdlibVersion)
	envFile(t, filepath.Join(cached, "package.yml"), "name: able\nversion: "+DefaultStdlibVersion+"\n")
	envFile(t, filepath.Join(cached, "src", "ready.able"), "fn ready()->bool {false}\n")
	_, err := FinalizeSearchPaths(CollectSearchPaths(root, options), false)
	if err == nil || !strings.Contains(err.Error(), "stdlib collision") || !strings.Contains(err.Error(), "env") || !strings.Contains(err.Error(), "cache") {
		t.Fatalf("distinct stdlib roots: %v", err)
	}
}

func TestEntrySearchPathsValidatesProjectLock(t *testing.T) {
	root := isolateEnvironment(t)
	entry := filepath.Join(root, "project", "main.able")
	envFile(t, entry, "fn main() {}\n")
	envFile(t, filepath.Join(root, "project", "package.yml"), "name: demo\ndependencies:\n  dep:\n    path: ../dep\n")
	if _, err := EntrySearchPaths(entry); err == nil || !strings.Contains(err.Error(), "package.lock missing") {
		t.Fatalf("missing project lock: %v", err)
	}
	lock := driver.NewLockfile("other", "test")
	if err := driver.WriteLockfile(lock, filepath.Join(root, "project", "package.lock")); err != nil {
		t.Fatal(err)
	}
	if _, err := EntrySearchPaths(entry); err == nil || !strings.Contains(err.Error(), "does not match manifest") {
		t.Fatalf("wrong lock root: %v", err)
	}
}
