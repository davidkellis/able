package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/driver"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// useTestStdlib names a small stdlib in the environment, so that resolving a
// project's dependencies fetches nothing.
func useTestStdlib(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "test-able")
	writeFile(t, filepath.Join(root, "src", "marker.able"), "MARKER := 1\n")
	writeFile(t, filepath.Join(root, "package.yml"), "name: able\nversion: "+defaultStdlibVersion+"\n")
	t.Setenv("ABLE_MODULE_PATHS", filepath.Join(root, "src"))
	return filepath.Join(root, "src")
}

// versionedRepository makes a repository whose package is named able_shapes
// with one commit and tag per version.
func versionedRepository(t *testing.T, versions ...string) string {
	t.Helper()
	dir := t.TempDir()
	repo, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range versions {
		tagVersion(t, repo, dir, version)
	}
	return dir
}

func tagVersion(t *testing.T, repo *git.Repository, dir, version string) {
	t.Helper()
	writeFile(t, filepath.Join(dir, "package.yml"), "name: able-shapes\nversion: "+strings.TrimPrefix(version, "v")+"\n")
	writeFile(t, filepath.Join(dir, "shapes.able"), "fn version() -> String { \""+version+"\" }\n")
	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if err := worktree.AddGlob("."); err != nil {
		t.Fatal(err)
	}
	commit, err := worktree.Commit(version, &git.CommitOptions{Author: &object.Signature{Name: "Able CLI", Email: "able@example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateTag(version, commit, nil); err != nil {
		t.Fatal(err)
	}
}

func projectWithDependency(t *testing.T, descriptor string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "package.yml"), "name: app\ndependencies:\n  collections:\n"+descriptor)
	enterWorkingDir(t, dir)
	return dir
}

func lockedShapes(t *testing.T, project string) *driver.LockedPackage {
	t.Helper()
	lock, err := driver.LoadLockfile(filepath.Join(project, "package.lock"))
	if err != nil {
		t.Fatal(err)
	}
	return requireLockedPackage(t, lock.Packages, "able_shapes")
}

// `git:` with `version:` picks the highest matching tag; the lockfile keeps
// it until `able deps update`.
func TestDepsGitVersionConstraint(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ABLE_HOME", home)
	useTestStdlib(t)
	repository := versionedRepository(t, "v0.15.0", "v0.16.0", "v0.16.9", "v0.16.10", "v0.17.0", "v0.16.11-rc.1", "nightly")
	project := projectWithDependency(t, "    git: "+repository+"\n    version: ~>0.16.0\n")
	runCLIExpectSuccessAllowingStderr(t, "deps", "install")
	locked := lockedShapes(t, project)
	if !strings.HasPrefix(locked.Version, "v0.16.10@") {
		t.Fatalf("locked %#v", locked)
	}
	// The package is found by its own name, not by the dependency's.
	source := filepath.Join(home, "pkg", "src", "able_shapes", sanitizePathSegment(locked.Version), "shapes.able")
	if text, err := os.ReadFile(source); err != nil || !strings.Contains(string(text), "v0.16.10") {
		t.Fatalf("%s: %q %v", source, text, err)
	}

	repo, err := git.PlainOpen(repository)
	if err != nil {
		t.Fatal(err)
	}
	tagVersion(t, repo, repository, "v0.16.12")
	runCLIExpectSuccessAllowingStderr(t, "deps", "install")
	if again := lockedShapes(t, project); again.Version != locked.Version {
		t.Fatalf("install moved the locked version to %s", again.Version)
	}
	runCLIExpectSuccessAllowingStderr(t, "deps", "update")
	if updated := lockedShapes(t, project); !strings.HasPrefix(updated.Version, "v0.16.12@") {
		t.Fatalf("update kept %s", updated.Version)
	}
}

func TestDepsGitVersionWithoutMatch(t *testing.T) {
	t.Setenv("ABLE_HOME", t.TempDir())
	useTestStdlib(t)
	projectWithDependency(t, "    git: "+versionedRepository(t, "v1.0.0")+"\n    version: ^2.0\n")
	_, _, stderr := runCLIExpectFailure(t, "deps", "install")
	assertTextContainsAll(t, stderr, "no tag satisfies version ^2.0", "v1.0.0")
}

// The spec's `github: owner/repository` form (13.3) names the repository's
// git URL; the override keeps this test off the network.
func TestDepsGitHubDependency(t *testing.T) {
	t.Setenv("ABLE_HOME", t.TempDir())
	useTestStdlib(t)
	runCLIExpectSuccessAllowingStderr(t, "override", "add", "https://github.com/owner/able-shapes.git", versionedRepository(t, "v0.16.3"))
	project := projectWithDependency(t, "    github: owner/able-shapes\n    version: ~>0.16.0\n")
	runCLIExpectSuccessAllowingStderr(t, "deps", "install")
	if locked := lockedShapes(t, project); locked.Version != "0.16.3" {
		t.Fatalf("locked %#v", locked)
	}
}

func TestManifestRejectsBadDependencies(t *testing.T) {
	for descriptor, want := range map[string]string{
		"    github: shapes\n    version: 1.0.0\n":        "owner/repository",
		"    github: a/b\n    git: x\n":                   "github or git, not both",
		"    gihub: a/b\n    version: 1.0.0\n":            `unknown key "gihub"`,
		"    git: x\n    version: 1.0.0\n    tag: v1.0\n": "not both",
	} {
		path := filepath.Join(t.TempDir(), "package.yml")
		writeFile(t, path, "name: app\ndependencies:\n  shapes:\n"+descriptor)
		if _, err := driver.LoadManifest(path); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", descriptor, err, want)
		}
	}
}

// Two different stdlib roots in the environment are a collision (13.6.4), and
// one that does not satisfy an explicit constraint is refused.
func TestDepsStdlibFromEnvironment(t *testing.T) {
	t.Setenv("ABLE_HOME", t.TempDir())
	first := useTestStdlib(t)
	project := t.TempDir()
	writeFile(t, filepath.Join(project, "package.yml"), "name: app\ndependencies:\n  able: ~>7.0\n")
	enterWorkingDir(t, project)
	_, _, stderr := runCLIExpectFailure(t, "deps", "install")
	assertTextContainsAll(t, stderr, "does not satisfy version ~>7.0")
	second := useTestStdlib(t)
	t.Setenv("ABLE_MODULE_PATHS", first+string(os.PathListSeparator)+second)
	_, _, stderr = runCLIExpectFailure(t, "deps", "install")
	assertTextContainsAll(t, stderr, "collision", first, second)
}
