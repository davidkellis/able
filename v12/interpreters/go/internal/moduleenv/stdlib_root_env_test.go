package moduleenv

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"able/interpreter-go/pkg/driver"
)

// ABLE_STDLIB_ROOT selects the stdlib for every frontend (able, ablegraal and
// the dynamic compiles a program starts), as an environment root: it wins
// over the pinned release without installing it, and it is the same root as
// an override that names the same checkout.
func TestStdlibRootEnvironmentSelectsTheStdlib(t *testing.T) {
	root := isolateEnvironment(t)
	pkg := filepath.Join(root, "checkout")
	envFile(t, filepath.Join(pkg, "package.yml"), "name: able\nversion: 0.1.0\n")
	envFile(t, filepath.Join(pkg, "src", "ready.able"), "fn ready()->bool {true}\n")
	for _, spelling := range []string{pkg, filepath.Join(pkg, "src")} {
		t.Setenv("ABLE_STDLIB_ROOT", spelling)
		options := SearchPathOptions{EnsureStdlib: func() (string, error) {
			t.Fatal("ABLE_STDLIB_ROOT must not fall back to the release stdlib")
			return "", nil
		}}
		paths, err := FinalizeSearchPaths(CollectSearchPaths(root, options), false)
		if err != nil {
			t.Fatalf("%s: %v", spelling, err)
		}
		if !hasStdlibRoot(paths, filepath.Join(pkg, "src"), driver.StdlibSourceEnv) {
			t.Fatalf("%s: stdlib root missing from %#v", spelling, paths)
		}
	}
	// ablegraal and the dynamic compiles resolve an entry through
	// EntrySearchPaths; an entry outside any project sees the same root.
	entry := filepath.Join(root, "elsewhere", "main.able")
	envFile(t, entry, "fn main() -> void {}\n")
	paths, err := EntrySearchPaths(entry)
	if err != nil {
		t.Fatal(err)
	}
	if !hasStdlibRoot(paths, filepath.Join(pkg, "src"), driver.StdlibSourceEnv) {
		t.Fatalf("entry search paths miss the stdlib root: %#v", paths)
	}
	envFile(t, filepath.Join(root, "home", "overrides.yml"), DefaultStdlibGitURL+": "+pkg+"\n")
	if _, err := FinalizeSearchPaths(CollectSearchPaths(root, SearchPathOptions{}), false); err != nil {
		t.Fatalf("an override naming the same checkout: %v", err)
	}
}

func hasStdlibRoot(paths []driver.SearchPath, want string, source driver.StdlibSourceClass) bool {
	for _, path := range paths {
		if path.Path == want && path.Kind == driver.RootStdlib && path.StdlibSource == source {
			return true
		}
	}
	return false
}

// A development build that finds no configured stdlib falls back to the
// pinned release, which is usually older than the build; it says so once.
func TestReleaseStdlibFallbackIsReported(t *testing.T) {
	root := isolateEnvironment(t)
	cached := filepath.Join(root, "home", "pkg", "src", "able", DefaultStdlibVersion)
	envFile(t, filepath.Join(cached, "package.yml"), "name: able\nversion: "+DefaultStdlibVersion+"\n")
	envFile(t, filepath.Join(cached, "src", "ready.able"), "fn ready()->bool {false}\n")
	var out bytes.Buffer
	saved := ReleaseStdlibFallbackOutput
	ReleaseStdlibFallbackOutput = &out
	releaseStdlibFallbackOnce = sync.Once{}
	t.Cleanup(func() { ReleaseStdlibFallbackOutput = saved; releaseStdlibFallbackOnce = sync.Once{} })
	noFetch := func(string, string, *driver.DependencySpec) (string, string, error) {
		return "", "", fmt.Errorf("the cached release must be reused")
	}
	for range 2 {
		if _, err := ensureCachedStdlib(noFetch); err != nil {
			t.Fatal(err)
		}
	}
	note := out.String()
	if strings.Count(note, "\n") != 1 || !strings.Contains(note, "release stdlib v"+DefaultStdlibVersion) || !strings.Contains(note, filepath.Join(cached, "src")) {
		t.Fatalf("fallback note = %q", note)
	}

	out.Reset()
	releaseStdlibFallbackOnce = sync.Once{}
	envFile(t, filepath.Join(root, "home", "overrides.yml"), DefaultStdlibGitURL+": "+cached+"\n")
	if _, err := ensureCachedStdlib(noFetch); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Fatalf("an override is configured, yet: %q", out.String())
	}
}
