package moduleenv

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"able/interpreter-go/internal/releaseassets"
	"able/interpreter-go/pkg/driver"
)

// EnsureCachedStdlib uses the same pinned source and cache for every frontend.
// Installation is cold; successful builds only read the canonical source tree.
func EnsureCachedStdlib() (string, error) { return ensureCachedStdlib(EnsureGitCheckout) }

// BundledStdlib returns the release's pinned source tree.
func BundledStdlib() (string, error) {
	root, err := ReleaseRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "stdlib", "src"), nil
}

// ReleaseRoot installs and returns the source and JVM assets of this release.
func ReleaseRoot() (string, error) {
	home, err := ResolveAbleHome()
	if err != nil {
		return "", err
	}
	return releaseassets.Install(home)
}

func InstalledStdlib() (string, error) {
	if releaseassets.Available() {
		return BundledStdlib()
	}
	home, err := ResolveAbleHome()
	if err != nil {
		return "", err
	}
	src := filepath.Join(home, "pkg", "src", "able", DefaultStdlibVersion, "src")
	info, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("stdlib source %s is not a directory", src)
	}
	return src, nil
}

// EnvironmentStdlib returns the stdlib source directory named by
// ABLE_MODULE_PATHS, ABLE_PATH or ABLE_STDLIB_ROOT, or "" when none is. Two
// different ones are a collision (spec 13.6.4).
func EnvironmentStdlib() (string, error) {
	entries := append(SplitPathListEnv(os.Getenv("ABLE_MODULE_PATHS")), SplitPathListEnv(os.Getenv("ABLE_PATH"))...)
	entries = append(entries, strings.TrimSpace(os.Getenv("ABLE_STDLIB_ROOT")))
	var roots []driver.SearchPath
	for _, entry := range entries {
		if info, err := os.Stat(entry); entry == "" || err != nil || !info.IsDir() {
			continue
		}
		manifest, err := LoadManifestFrom(entry)
		if err != nil || manifest.Name != "able" {
			continue
		}
		roots = append(roots, driver.SearchPath{Path: entry, Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceEnv})
	}
	if len(roots) == 0 {
		return "", nil
	}
	if _, err := driver.ResolveCanonicalStdlibSearchPaths(roots, true); err != nil {
		return "", err
	}
	return driver.CanonicalizeStdlibCandidateRoot(roots[0].Path)
}

func ensureCachedStdlib(fetch func(string, string, *driver.DependencySpec) (string, string, error)) (string, error) {
	if releaseassets.Available() {
		if override := LoadGlobalOverrides()[NormalizeGitURL(DefaultStdlibGitURL)]; override != "" {
			return ResolvePackageSrcPath(override), nil
		}
		return BundledStdlib()
	}
	home, err := ResolveAbleHome()
	if err != nil {
		return "", err
	}
	base := filepath.Join(home, "pkg", "src", "able")
	target := filepath.Join(base, DefaultStdlibVersion)
	if override := LoadGlobalOverrides()[NormalizeGitURL(DefaultStdlibGitURL)]; override != "" {
		return ResolvePackageSrcPath(override), nil
	}
	if info, err := os.Stat(filepath.Join(target, "src")); err == nil && info.IsDir() {
		noteReleaseStdlibFallback(filepath.Join(target, "src"))
		return filepath.Join(target, "src"), nil
	}
	version, _, err := fetch(base, DefaultStdlibGitURL, &driver.DependencySpec{Git: DefaultStdlibGitURL, Tag: "v" + DefaultStdlibVersion})
	if err != nil {
		return "", fmt.Errorf("auto-install stdlib %s: %w", DefaultStdlibVersion, err)
	}
	checkout := filepath.Join(base, SanitizePathSegment(version))
	manifest, err := driver.LoadManifest(filepath.Join(checkout, "package.yml"))
	if err != nil {
		return "", err
	}
	if manifest.Name != "able" || manifest.Version != DefaultStdlibVersion {
		return "", fmt.Errorf("stdlib tag v%s contains package %s version %s", DefaultStdlibVersion, manifest.Name, manifest.Version)
	}
	staging, err := os.MkdirTemp(base, "stdlib-install-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)
	if err := copySourceFile(filepath.Join(checkout, "package.yml"), filepath.Join(staging, "package.yml")); err != nil {
		return "", err
	}
	if err := filepath.WalkDir(filepath.Join(checkout, "src"), func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(checkout, path)
		if err != nil {
			return err
		}
		dst := filepath.Join(staging, rel)
		if entry.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		return copySourceFile(path, dst)
	}); err != nil {
		return "", err
	}
	if err := os.Rename(staging, target); err != nil {
		// A concurrent frontend may have completed the identical pinned install.
		if info, statErr := os.Stat(filepath.Join(target, "src")); statErr != nil || !info.IsDir() {
			return "", err
		}
	}
	noteReleaseStdlibFallback(filepath.Join(target, "src"))
	return filepath.Join(target, "src"), nil
}

// releaseStdlibFallbackOutput receives the note a development build prints
// when nothing names a stdlib and it falls back to the pinned release; nil is
// the standard error of the moment.
var releaseStdlibFallbackOutput io.Writer

var releaseStdlibFallbackOnce sync.Once

// noteReleaseStdlibFallback says, once per process, that a development build
// (one without bundled release assets) is using the pinned release stdlib.
// That release is usually older than the compiler and kernel being developed,
// and its failures otherwise look like compiler bugs.
func noteReleaseStdlibFallback(src string) {
	releaseStdlibFallbackOnce.Do(func() {
		out := releaseStdlibFallbackOutput
		if out == nil {
			out = os.Stderr
		}
		fmt.Fprintf(out,
			"able: no stdlib is configured (ABLE_STDLIB_ROOT, ABLE_PATH, ABLE_MODULE_PATHS or an able-stdlib override in $ABLE_HOME/overrides.yml); falling back to the release stdlib v%s at %s, which may be older than this development build expects\n",
			DefaultStdlibVersion, src)
	})
}

// RepeatNotes makes what is said once per process be said again: a process that
// serves several compilations says it in each.
func RepeatNotes() { releaseStdlibFallbackOnce = sync.Once{} }

func copySourceFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
