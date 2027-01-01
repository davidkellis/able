package moduleenv

import (
	"path/filepath"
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
		paths, err := finalSearchPaths(root, options)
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
	if _, err := finalSearchPaths(root, SearchPathOptions{}); err != nil {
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

func finalSearchPaths(base string, options SearchPathOptions) ([]driver.SearchPath, error) {
	paths, err := CollectSearchPaths(base, options)
	if err != nil {
		return nil, err
	}
	return FinalizeSearchPaths(paths, false)
}
