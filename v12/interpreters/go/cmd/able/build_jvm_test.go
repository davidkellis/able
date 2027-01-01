package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// jvmTestHome is one ABLE_HOME per test process, so the JVM build tests
// share one runtime instead of each making its own (about 150 MB).
var jvmTestHome struct {
	once sync.Once
	dir  string
	err  error
}

// TestMain gives the process its own ABLE_HOME, whose override names the
// checked-out stdlib: no test writes to the developer's home, fetches the
// release's stdlib or prints the note about it.
func TestMain(m *testing.M) {
	// A program that a test runs calls its compiler, which is this binary.
	if len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "__") {
		os.Exit(runAs(os.Args))
	}
	// ABLE_STDLIB_ROOT selects a stdlib root, and these tests build their
	// own stdlib layouts; a developer's or harness's setting must not leak in.
	_ = os.Unsetenv("ABLE_STDLIB_ROOT")
	os.Exit(runInTestHome(m))
}

func runInTestHome(m *testing.M) int {
	home, err := os.MkdirTemp("", "able-test-home-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(home)
	_ = os.Setenv("ABLE_HOME", home)
	if stdlib := checkedOutStdlib(); stdlib != "" {
		if err := saveGlobalOverrides(map[string]string{normalizeGitURL(defaultStdlibGitURL): filepath.Dir(stdlib)}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	defer func() {
		if jvmTestHome.dir != "" {
			_ = os.RemoveAll(jvmTestHome.dir)
		}
	}()
	return m.Run()
}

func useJVMTestHome(t *testing.T) string {
	t.Helper()
	jvmTestHome.once.Do(func() {
		jvmTestHome.dir, jvmTestHome.err = os.MkdirTemp("", "able-jvm-home-")
	})
	if jvmTestHome.err != nil {
		t.Fatal(jvmTestHome.err)
	}
	t.Setenv("ABLE_HOME", jvmTestHome.dir)
	// Without a stdlib in the environment, able would fetch the release's.
	t.Setenv("ABLE_MODULE_PATHS", repoStdlibPath(t))
	return jvmTestHome.dir
}

func requireJava(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath(buildTimeJava()); err != nil {
		t.Skip("java not available")
	}
}

// `able build` defaults to the JVM target: a jar, a launcher and the
// compiler link the program uses for dynamic compilation.
func TestBuildJVMTargetProducesRunnableLauncher(t *testing.T) {
	requireJava(t)
	useJVMTestHome(t)
	dir := t.TempDir()
	entry := filepath.Join(dir, "hello.able")
	source := "fn main() -> void {\n  total := 0\n  for x in [1, 2, 3] { total += x }\n  print(`total ${total}`)\n}\n"
	if err := os.WriteFile(entry, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	launcher := filepath.Join(dir, "out", "hello")
	runCLIExpectSuccessAllowingStderr(t, "build", "--bin", launcher, entry)
	for _, name := range []string{"hello", "hello.jar", "ablegraal"} {
		if _, err := os.Lstat(filepath.Join(dir, "out", name)); err != nil {
			t.Fatalf("expected %s in build output: %v", name, err)
		}
	}
	output, err := exec.Command(launcher).CombinedOutput()
	if err != nil {
		t.Fatalf("run launcher: %v\n%s", err, output)
	}
	if strings.TrimSpace(string(output)) != "total 6" {
		t.Fatalf("launcher output %q", output)
	}
}

func TestBuildRejectsUnknownTarget(t *testing.T) {
	enterTempWorkingDir(t)
	entry := filepath.Join(t.TempDir(), "main.able")
	if err := os.WriteFile(entry, []byte("fn main() -> void {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, stderr := runCLIExpectFailure(t, "build", "--target", "wasm", entry)
	assertTextContainsAll(t, stderr, "unknown target")
}

// A manifest target builds to ./target/jvm/<target>/<target>.
func TestBuildJVMTargetFromManifest(t *testing.T) {
	requireJava(t)
	useJVMTestHome(t)
	projectDir := t.TempDir()
	writeFile(t, filepath.Join(projectDir, "package.yml"), "name: demo\ntargets:\n  app: main.able\n")
	writeFile(t, filepath.Join(projectDir, "main.able"), "fn main() -> void { print(\"from target\") }\n")
	enterWorkingDir(t, projectDir)
	runCLIExpectSuccessAllowingStderr(t, "build", "app")
	launcher := filepath.Join(projectDir, "target", "jvm", "app", "app")
	output, err := exec.Command(launcher).CombinedOutput()
	if err != nil {
		t.Fatalf("run launcher: %v\n%s", err, output)
	}
	if strings.TrimSpace(string(output)) != "from target" {
		t.Fatalf("launcher output %q", output)
	}
}

func TestBuildGoTargetIsArchived(t *testing.T) {
	enterTempWorkingDir(t)
	entry := filepath.Join(t.TempDir(), "main.able")
	if err := os.WriteFile(entry, []byte("fn main() -> void {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, stderr := runCLIExpectFailure(t, "build", "--target", "go", entry)
	assertTextContainsAll(t, stderr, "archived")
}

// The launcher runs on the shared trimmed runtime under ABLE_HOME/runtime;
// with --bundle-runtime it carries its own and still runs after a move.
func TestBuildJVMRuntimes(t *testing.T) {
	requireJava(t)
	if _, err := buildJDKHome(); err != nil {
		t.Skip(err)
	}
	home := useJVMTestHome(t)
	dir := t.TempDir()
	entry := filepath.Join(dir, "rt.able")
	writeFile(t, entry, "fn main() -> void { print([1, 2] == [1, 2]) }\n")
	shared := filepath.Join(dir, "shared", "rt")
	runCLIExpectSuccessAllowingStderr(t, "build", "--bin", shared, entry)
	script, err := os.ReadFile(shared)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(script), filepath.Join(home, "runtime")) {
		t.Fatalf("launcher does not name the shared runtime:\n%s", script)
	}
	bundled := filepath.Join(dir, "bundled", "rt")
	runCLIExpectSuccessAllowingStderr(t, "build", "--bundle-runtime", "--bin", bundled, entry)
	moved := filepath.Join(dir, "moved")
	if err := os.Rename(filepath.Dir(bundled), moved); err != nil {
		t.Fatal(err)
	}
	for _, launcher := range []string{shared, filepath.Join(moved, "rt")} {
		cmd := exec.Command(launcher)
		cmd.Env = append(os.Environ(), "JAVA_HOME=/nonexistent", "ABLE_JAVA=")
		output, err := cmd.CombinedOutput()
		if err != nil || strings.TrimSpace(string(output)) != "true" {
			t.Fatalf("%s: %v %q", launcher, err, output)
		}
	}
}
