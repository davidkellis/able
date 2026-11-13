package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// `able build` defaults to the JVM target: a jar, a launcher and the
// compiler link the program uses for dynamic compilation.
func TestBuildJVMTargetProducesRunnableLauncher(t *testing.T) {
	java := buildTimeJava()
	if _, err := exec.LookPath(java); err != nil {
		t.Skip("java not available")
	}
	dir := t.TempDir()
	entry := filepath.Join(dir, "hello.able")
	source := "fn main() -> void {\n  total := 0\n  for x in [1, 2, 3] { total += x }\n  print(`total ${total}`)\n}\n"
	if err := os.WriteFile(entry, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	launcher := filepath.Join(dir, "out", "hello")
	_ = runCLIExpectSuccess(t, "build", "--bin", launcher, entry)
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
	java := buildTimeJava()
	if _, err := exec.LookPath(java); err != nil {
		t.Skip("java not available")
	}
	projectDir := t.TempDir()
	writeFile(t, filepath.Join(projectDir, "package.yml"), "name: demo\ntargets:\n  app: main.able\n")
	writeFile(t, filepath.Join(projectDir, "main.able"), "fn main() -> void { print(\"from target\") }\n")
	enterWorkingDir(t, projectDir)
	_ = runCLIExpectSuccess(t, "build", "app")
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
