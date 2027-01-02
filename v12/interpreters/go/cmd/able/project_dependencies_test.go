package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// dependencyProject makes a directory with files for a test and a small
// standard library, and enters its project `app`.
func dependencyProject(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("ABLE_HOME", filepath.Join(root, "home"))
	useTestStdlib(t)
	writeProject(t, root, files)
	enterWorkingDir(t, filepath.Join(root, "app"))
	return root
}

func writeProject(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		writeFile(t, filepath.Join(root, filepath.FromSlash(name)), text)
	}
}

func readText(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// commitAll commits a repository's files on a branch and returns the commit.
func commitAll(t *testing.T, dir, branch string) string {
	t.Helper()
	repo, err := git.PlainOpen(dir)
	if err != nil {
		if repo, err = git.PlainInitWithOptions(dir, &git.PlainInitOptions{InitOptions: git.InitOptions{DefaultBranch: "refs/heads/main"}}); err != nil {
			t.Fatal(err)
		}
	}
	tree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Head(); err == nil {
		reference := plumbing.NewBranchReferenceName(branch)
		_, missing := repo.Reference(reference, true)
		if err := tree.Checkout(&git.CheckoutOptions{Branch: reference, Create: missing != nil, Keep: true}); err != nil {
			t.Fatal(err)
		}
	}
	if err := tree.AddGlob("."); err != nil {
		t.Fatal(err)
	}
	commit, err := tree.Commit(branch, &git.CommitOptions{Author: &object.Signature{Name: "Able CLI", Email: "able@example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	return commit.String()
}

// A dependency in a directory of the project is a package of its own, and it
// is imported by its key whatever its package.yml says. In its own files it
// keeps its own name, and so does what it depends on.
func TestDependencyInsideProjectByItsKey(t *testing.T) {
	root := dependencyProject(t, map[string]string{
		"app/package.yml": "name: app\ndependencies:\n  forms:\n    path: lib/shapes\n  money:\n    path: lib/money\n",
		"app/main.able": `import forms
import forms.round.{circle}
import money.{price}

fn main() { print(` + "`${forms.area(2)} ${circle()} ${price()}`" + `) }
`,
		"app/lib/shapes/package.yml":      "name: shapes\ndependencies:\n  cash:\n    path: ../money\n",
		"app/lib/shapes/area.able":        "import cash.{price}\n\nfn area(n: i32) -> i32 { n * price() }\n",
		"app/lib/shapes/round/round.able": "import shapes\n\nfn circle() -> i32 { shapes.area(3) }\n",
		"app/lib/money/package.yml":       "name: money\n",
		"app/lib/money/price.able":        "fn price() -> i32 { 7 }\n",
	})
	runCLIExpectSuccess(t, "deps", "install")
	assertOutputContainsAll(t, runCLIExpectSuccess(t, "--exec-mode=treewalker", "run", "--locked"), "14 21 7")
	// The package inside is a project itself: it is checked when it is named.
	lock := filepath.Join("lib", "shapes", "package.lock")
	assertOutputContainsAll(t, runCLIExpectSuccess(t, "check", "--locked"), "typecheck: ok")
	if _, err := os.Stat(lock); err == nil {
		t.Errorf("wrote %s", lock)
	}
	_, _, stderr := runCLIExpectFailure(t, "check", "--locked", "lib/shapes")
	assertTextContainsAll(t, stderr, lock+" does not fit package.yml: there was none")
	stdout, stderr := runCLIExpectSuccessAllowingStderr(t, "check", "lib/shapes")
	assertOutputContainsAll(t, stdout, "typecheck: ok")
	assertTextContainsAll(t, stderr, "able: wrote "+lock)

	// By its own name it is not known.
	writeFile(t, filepath.Join(root, "app", "main.able"), "import shapes.{area}\nfn main() { print(area(1)) }\n")
	_, _, stderr = runCLIExpectFailure(t, "check")
	assertTextContainsAll(t, stderr, "main.able:1:1 shapes is not listed in package.yml; add it under dependencies")
}

// What a file imports is listed in the package.yml of its own project, also
// when another dependency brings the package (spec 13.3).
func TestImportsAreListed(t *testing.T) {
	root := dependencyProject(t, map[string]string{
		"app/package.yml":       "name: app\ndependencies:\n  greetings:\n    path: ../greetings\n",
		"app/main.able":         "import greetings.{hello}\nimport colors.{red}\n\nfn main() { print(red(hello())) }\n",
		"greetings/package.yml": "name: greetings\ndependencies:\n  colors:\n    path: ../colors\n",
		"greetings/hello.able":  "import colors.{red}\n\nfn hello() -> String { red(\"hello\") }\n",
		"colors/package.yml":    "name: colors\n",
		"colors/red.able":       "fn red(text: String) -> String { text + \"!\" }\n",
	})
	own := "main.able:2:1 colors is not listed in package.yml; add it under dependencies"
	for _, command := range [][]string{{"check"}, {"run"}, {"build"}} {
		_, _, stderr := runCLIExpectFailure(t, command...)
		assertTextContainsAll(t, stderr, own)
	}

	app := func(name, text string) { writeFile(t, filepath.Join(root, "app", name), text) }
	app("main.able", "import greetings.{hello}\n\nfn main() { print(hello()) }\n")
	app("main.test.able", "import colors.{red}\n\nfn expected() -> String { red(\"hello\") }\n")
	_, _, stderr := runCLIExpectFailure(t, "check", "--with-tests")
	assertTextContainsAll(t, stderr, "main.test.able:1:1 colors is not listed in package.yml; add it under dev_dependencies")
	stdout, _ := runCLIExpectSuccessAllowingStderr(t, "check")
	assertOutputContainsAll(t, stdout, "typecheck: ok")

	// The rule holds for the files of a dependency and its own package.yml,
	// also where the program itself lists the package.
	app("package.yml", "name: app\ndependencies:\n  greetings:\n    path: ../greetings\n  colors:\n    path: ../colors\n")
	writeFile(t, filepath.Join(root, "greetings", "package.yml"), "name: greetings\n")
	_, _, stderr = runCLIExpectFailure(t, "check")
	assertTextContainsAll(t, stderr, "hello.able:1:1 colors is not listed in "+filepath.Join("..", "greetings", "package.yml")+"; add it under dependencies")
}

// dev_dependencies are for the tests of the project (spec 13.3).
func TestDevDependencies(t *testing.T) {
	root := dependencyProject(t, map[string]string{
		"app/package.yml":           "name: app\ndev_dependencies:\n  helpers:\n    path: ../helpers\n",
		"app/main.able":             "fn main() {}\n",
		"app/sum.test.able":         "import helpers.{value}\n\nfn expected() -> i32 { value() }\n",
		"app/tests/support/it.able": "import helpers.{value}\n\nfn twice() -> i32 { value() * 2 }\n",
		"helpers/package.yml":       "name: helpers\n",
		"helpers/value.able":        "fn value() -> i32 { 1 }\n",
	})
	stdout, stderr := runCLIExpectSuccessAllowingStderr(t, "check", "--with-tests")
	assertOutputContainsAll(t, stdout, "typecheck: ok")
	assertTextContainsAll(t, stderr, "able: wrote package.lock: there was none")
	assertTextContainsAll(t, readText(t, filepath.Join(root, "app", "package.lock")), "dev: true", "source: path:../helpers")

	writeFile(t, filepath.Join(root, "app", "main.able"), "import helpers.{value}\n\nfn main() { print(value()) }\n")
	_, _, stderr = runCLIExpectFailure(t, "check")
	assertTextContainsAll(t, stderr, "main.able:1:1", "helpers is listed under dev_dependencies, which only tests may import")
}

// Any branch can be named, two keys may mean one repository, and a second
// project uses the cached commit without the repository.
func TestGitBranchesAndCachedCommits(t *testing.T) {
	root := dependencyProject(t, map[string]string{
		"app/main.able":     "import shapes.{which}\n\nfn main() { print(which()) }\n",
		"repo/package.yml":  "name: able-shapes\n",
		"repo/which.able":   "fn which() -> String { \"main\" }\n",
		"other/main.able":   "import forms.{which}\n\nfn main() { print(which()) }\n",
		"other/package.yml": "name: other\ndependencies:\n  forms:\n    git: ../repo\n    branch: next\n",
	})
	repository := filepath.Join(root, "repo")
	commitAll(t, repository, "main")
	writeFile(t, filepath.Join(repository, "which.able"), "fn which() -> String { \"next\" }\n")
	commitAll(t, repository, "next")
	manifest := func(key, branch string) string {
		return "  " + key + ":\n    git: " + repository + "\n    branch: " + branch + "\n"
	}
	writeFile(t, filepath.Join(root, "app", "package.yml"), "name: app\ndependencies:\n"+manifest("shapes", "next"))
	runCLIExpectSuccessAllowingStderr(t, "deps", "install")
	assertOutputContainsAll(t, runCLIExpectSuccess(t, "--exec-mode=treewalker", "run"), "next")

	writeFile(t, filepath.Join(root, "app", "package.yml"), "name: app\ndependencies:\n"+manifest("shapes", "main"))
	_, _, stderr := runCLIExpectFailure(t, "run", "--locked")
	assertTextContainsAll(t, stderr, "package.yml asks for shapes at branch main, and next was locked", "able deps install")
	stdout, stderr := runCLIExpectSuccessAllowingStderr(t, "--exec-mode=treewalker", "run")
	assertOutputContainsAll(t, stdout, "main")
	assertTextContainsAll(t, stderr, "able: wrote package.lock: package.yml asks for shapes at branch main")

	writeFile(t, filepath.Join(root, "app", "package.yml"), "name: app\ndependencies:\n"+manifest("shapes", "gone"))
	_, _, stderr = runCLIExpectFailure(t, "deps", "install")
	assertTextContainsAll(t, stderr, "has no branch gone")

	writeFile(t, filepath.Join(root, "other", "package.yml"), "name: other\ndependencies:\n"+manifest("forms", "next")+manifest("shapes", "next"))
	enterWorkingDir(t, filepath.Join(root, "other"))
	runCLIExpectSuccessAllowingStderr(t, "deps", "install")
	if err := os.Rename(repository, repository+"-gone"); err != nil {
		t.Fatal(err)
	}
	runCLIExpectSuccessAllowingStderr(t, "deps", "install")
	assertOutputContainsAll(t, runCLIExpectSuccess(t, "--exec-mode=treewalker", "run", "--locked"), "next")
}

// A lockfile whose versions still fit stays; otherwise the commands resolve
// again and say so, or fail with --locked.
func TestLockfileOlderThanManifest(t *testing.T) {
	root := dependencyProject(t, map[string]string{"app/main.able": "import shapes.{version}\n\nfn main() { print(version()) }\n"})
	repository := versionedRepository(t, "v1.0.0", "v1.1.0")
	manifest := filepath.Join(root, "app", "package.yml")
	lockfile := filepath.Join(root, "app", "package.lock")
	require := func(constraint string) {
		writeFile(t, manifest, "name: app\ndependencies:\n  shapes:\n    git: "+repository+"\n    version: \""+constraint+"\"\n")
	}
	require("~>1.0.0")
	runCLIExpectSuccessAllowingStderr(t, "deps", "install")
	before := readText(t, lockfile)
	require(">=1.0.0")
	assertOutputContainsAll(t, runCLIExpectSuccess(t, "--exec-mode=treewalker", "run", "--locked"), "v1.0.0")
	if readText(t, lockfile) != before {
		t.Fatal("a lockfile that fits was rewritten")
	}
	require("~>1.1.0")
	_, _, stderr := runCLIExpectFailure(t, "check", "--locked")
	assertTextContainsAll(t, stderr, "asks for shapes ~>1.1.0, and v1.0.0 was locked")
	stdout, stderr := runCLIExpectSuccessAllowingStderr(t, "--exec-mode=treewalker", "run")
	assertOutputContainsAll(t, stdout, "v1.1.0")
	if strings.Count(stderr, "\n") != 1 || !strings.Contains(stderr, "able: wrote package.lock: package.yml asks for shapes ~>1.1.0") {
		t.Fatalf("stderr: %q", stderr)
	}
	runCLIExpectSuccess(t, "check")
	writeFile(t, manifest, "name: app\n")
	_, _, stderr = runCLIExpectFailure(t, "check", "--locked")
	assertTextContainsAll(t, stderr, "package.yml no longer has the dependency shapes")
}

// A project can be copied to another machine with its lockfile: nothing in
// the file is about the machine it was written on.
func TestLockfileIsPortable(t *testing.T) {
	repository := t.TempDir()
	writeProject(t, repository, map[string]string{
		"package.yml":             "name: shapes\ndependencies:\n  inner:\n    path: parts/inner\n",
		"area.able":               "import inner.{one}\n\nfn area() -> i32 { one() + 1 }\n",
		"parts/inner/package.yml": "name: inner\n",
		"parts/inner/one.able":    "fn one() -> i32 { 1 }\n",
	})
	commitAll(t, repository, "main")
	files := map[string]string{
		"app/package.yml":   "name: app\ndependencies:\n  money:\n    path: ../money\n  shapes:\n    git: " + repository + "\n    branch: main\n",
		"app/main.able":     "import shapes.{area}\nimport money.{price}\n\nfn main() { print(area() * price()) }\n",
		"money/package.yml": "name: money\n",
		"money/price.able":  "fn price() -> i32 { 5 }\n",
	}
	first := dependencyProject(t, files)
	runCLIExpectSuccessAllowingStderr(t, "deps", "install")
	lock := readText(t, filepath.Join(first, "app", "package.lock"))
	if strings.Contains(lock, first) || strings.Contains(lock, "generated") || strings.Contains(lock, "able\n") || strings.Contains(lock, "kernel") {
		t.Fatalf("the lockfile tells where it was written:\n%s", lock)
	}
	assertTextContainsAll(t, lock, "path:../money", "in:shapes/parts/inner")

	files["app/package.lock"] = lock
	second := dependencyProject(t, files)
	stdout, stderr := runCLIExpectSuccessAllowingStderr(t, "--exec-mode=treewalker", "run", "--locked")
	assertOutputContainsAll(t, stdout, "10")
	assertTextContainsAll(t, stderr, "able: fetching inner 0.0.0-dev, shapes main, as package.lock says")
	runCLIExpectSuccessAllowingStderr(t, "deps", "install")
	if again := readText(t, filepath.Join(second, "app", "package.lock")); again != lock {
		t.Fatalf("another machine writes another lockfile:\n%s\n%s", lock, again)
	}
}
