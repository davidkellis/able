package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A project without targets: `target/`-less package.yml, two programs, a
// library package and a nested project of its own.
func untargetedProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"package.yml":          "name: demo-app\n",
		"main.able":            "import demo_app.lib.{answer}\nfn main() -> i32 { answer() }\n",
		"lib/answer.able":      "fn answer() -> i32 { 3 }\nprivate fn main() -> void {}\n",
		"tools/count.able":     "package count\nfn main() -> i32 { 4 }\n",
		"inner/package.yml":    "name: inner\n",
		"inner/main.able":      "fn main() -> i32 { 5 }\n",
		"lib/answer.test.able": "x: i32 := \"tests are not checked by default\"\n",
	} {
		writeFile(t, filepath.Join(dir, name), text)
	}
	return dir
}

func TestCheckProjectAndDirectories(t *testing.T) {
	useMinimalStdlibEnv(t)
	dir := untargetedProject(t)
	enterWorkingDir(t, dir)
	for _, args := range [][]string{{}, {"."}, {"lib"}, {"demo_app.lib"}, {"tools.count"}, {"tools/count.able"}} {
		if out := runCLIExpectSuccess(t, append([]string{"check"}, args...)...); out != "typecheck: ok\n" {
			t.Errorf("check %v: %q", args, out)
		}
	}
	if out := runCLIExpectSuccess(t, "check", "--exports", "lib"); !strings.Contains(out, "package demo_app.lib exports: structs=-; interfaces=-; functions=answer") {
		t.Errorf("exports: %s", out)
	}
	// Every package of the directory is checked, also those nothing imports,
	// but not a project in it.
	writeFile(t, filepath.Join(dir, "tools", "count.able"), "package count\nfn broken() -> i32 { missing_one }\n")
	writeFile(t, filepath.Join(dir, "inner", "main.able"), "fn broken() -> i32 { missing_two }\n")
	_, _, stderr := runCLIExpectFailure(t, "check", ".")
	assertTextContainsAll(t, stderr, "count.able:2:22", "missing_one")
	if strings.Contains(stderr, "missing_two") {
		t.Errorf("checked a nested project: %s", stderr)
	}
	for _, args := range [][]string{{"check", "inner"}, {"check", filepath.Join("inner", "main.able")}} {
		_, _, stderr := runCLIExpectFailure(t, args...)
		assertTextContainsAll(t, stderr, "main.able:1:22", "missing_two")
	}
	if strings.Contains(stderr, "exports:") {
		t.Errorf("unrequested export summary: %s", stderr)
	}
	runCLIExpectSuccess(t, "check", "lib")
	_, _, stderr = runCLIExpectFailure(t, "check", "--with-tests", "lib")
	assertTextContainsAll(t, stderr, "answer.test.able:1")
	_, _, stderr = runCLIExpectFailure(t, "check", "nothing")
	assertTextContainsAll(t, stderr, `"nothing" is not a target, package, file or directory`)
}

// A directory that holds nothing but projects says so, and a command on it
// resolves none of their dependencies.
func TestNestedProjectsAreLeftAlone(t *testing.T) {
	useMinimalStdlibEnv(t)
	dir := t.TempDir()
	for name, text := range map[string]string{
		"app/package.yml":    "name: app\ndependencies:\n  helper:\n    path: ../helper\n",
		"app/main.able":      "import helper.{help}\nfn main() -> i32 { help() }\n",
		"app/some.test.able": "x := 1\n",
		"helper/package.yml": "name: helper\n",
		"helper/help.able":   "fn help() -> i32 { 5 }\n",
	} {
		writeFile(t, filepath.Join(dir, name), text)
	}
	enterWorkingDir(t, dir)
	lock := filepath.Join(dir, "app", "package.lock")
	_, _, stderr := runCLIExpectFailure(t, "check", ".")
	assertTextContainsAll(t, stderr, "no Able source files in", "app, helper are projects of their own, name one instead")
	_, _, stderr = runCLIExpectFailure(t, "test")
	assertTextContainsAll(t, stderr, "no test files found", "; app, helper are projects of their own, name one instead")
	writeFile(t, filepath.Join(dir, "main.able"), "fn main() -> i32 { 1 }\n")
	runCLIExpectSuccess(t, "check", ".")
	if _, err := os.Stat(lock); err == nil {
		t.Error("wrote the lockfile of a nested project")
	}
	runCLIExpectSuccessAllowingStderr(t, "check", "app")
	if _, err := os.Stat(lock); err != nil {
		t.Errorf("named project: %v", err)
	}
}

func TestCheckRejectsPrivateMain(t *testing.T) {
	useMinimalStdlibEnv(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "main.able"), "private fn main() -> void {}\n")
	_, _, stderr := runCLIExpectFailure(t, "check", filepath.Join(dir, "main.able"))
	assertTextContainsAll(t, stderr, "main.able:1:1", "main must not be private")
}

func TestResolvePrograms(t *testing.T) {
	dir := untargetedProject(t)
	enterWorkingDir(t, dir)
	manifest, err := loadManifestFrom(".")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resolveRunEntry(manifest, ""); err == nil || !strings.Contains(err.Error(), "name one of: demo_app, demo_app.tools.count") {
		t.Errorf("ambiguous run: %v", err)
	}
	for candidate, want := range map[string]string{
		"demo_app": "main.able", "tools.count": "tools/count.able", "demo_app.tools.count": "tools/count.able",
		"tools": "tools/count.able", "inner": "inner/main.able", "lib/answer.able": "lib/answer.able",
	} {
		entry, err := resolveRunEntry(manifest, candidate)
		if rel, _ := filepath.Rel(dir, entry); err != nil || filepath.ToSlash(rel) != want {
			t.Errorf("run %s: %s %v, want %s", candidate, entry, err, want)
		}
	}
	for _, candidate := range []string{"lib", "nothing"} {
		if entry, err := resolveRunEntry(manifest, candidate); err == nil {
			t.Errorf("run %s: %s", candidate, entry)
		}
	}
	for candidate, want := range map[string]string{"": "demo_app demo_app.tools.count", "tools/count.able": "demo_app.tools.count", "inner": "inner"} {
		var args, names []string
		if candidate != "" {
			args = []string{candidate}
		}
		programs, err := resolveBuildPrograms(args)
		for _, program := range programs {
			names = append(names, program.pkg)
		}
		if got := strings.Join(names, " "); err != nil || got != want {
			t.Errorf("build %q: %q %v, want %q", candidate, got, err, want)
		}
	}
}

func TestBuildNamesProgramsAfterTheirPackages(t *testing.T) {
	requireJava(t)
	useJVMTestHome(t)
	dir := untargetedProject(t)
	enterWorkingDir(t, dir)
	_, _, stderr := runCLIExpectFailure(t, "build", "--bin", "x")
	assertTextContainsAll(t, stderr, "--bin names one program", "demo_app.tools.count")
	runCLIExpectSuccessAllowingStderr(t, "build")
	for name, want := range map[string]int{"demo_app": 3, "demo_app.tools.count": 4} {
		command := exec.Command(filepath.Join(dir, "target", "jvm", name))
		if err := command.Run(); command.ProcessState == nil || command.ProcessState.ExitCode() != want {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// useMinimalStdlibEnv checks against the repository's stdlib and kernel
// without touching the user's ABLE_HOME.
func useMinimalStdlibEnv(t *testing.T) {
	t.Helper()
	t.Setenv("ABLE_HOME", t.TempDir())
	t.Setenv("ABLE_MODULE_PATHS", repoStdlibPath(t)+string(os.PathListSeparator)+repoKernelPath(t))
}
