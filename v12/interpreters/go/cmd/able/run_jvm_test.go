package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// `able run` uses the JVM unless --exec-mode names an interpreter. The
// program's arguments, output and exit code pass through, and it can compile
// runtime-defined code with the able that started it.
func TestRunDefaultsToTheJVM(t *testing.T) {
	requireJava(t)
	t.Setenv("ABLE_HOME", t.TempDir())
	t.Setenv("ABLE_MODULE_PATHS", repoStdlibPath(t)+string(os.PathListSeparator)+repoKernelPath(t))
	dir := t.TempDir()
	entry := filepath.Join(dir, "main.able")
	writeFile(t, entry, `
import able.os
import able.collections.hash_map.*

extern java fn host_name() -> String { return "jvm"; }

fn main() -> void {
  print(host_name())
  for arg in os.args() { print(arg) }
  counts: HashMap String i32 := HashMap.new()
  counts.set("a", 1)
  for entry in counts { print(entry.key) }
  os.exit(7)
}
`)
	stdout, _ := runCLIExpectFailureCode(t, 7, "run", entry, "one", "two words")
	if want := "jvm\none\ntwo words\na\n"; stdout != want {
		t.Fatalf("stdout %q, want %q", stdout, want)
	}
	stdout, _ = runCLIExpectFailureCode(t, 7, "--exec-mode=jvm", entry)
	if stdout != "jvm\na\n" {
		t.Fatalf("explicit mode stdout %q", stdout)
	}
}

func TestRunReportsMissingJava(t *testing.T) {
	dir := t.TempDir()
	entry := filepath.Join(dir, "main.able")
	writeFile(t, entry, "fn main() -> void {}")
	t.Setenv("ABLE_JAVA", filepath.Join(dir, "no-java"))
	for command, code := range map[string]int{"run": 1, "test": 2} {
		target := entry
		if command == "test" {
			target = filepath.Join(dir, "a.test.able")
			writeFile(t, target, "package a_tests")
		}
		_, stderr := runCLIExpectFailureCode(t, code, command, target)
		if !strings.Contains(stderr, "ABLE_JAVA") || !strings.Contains(stderr, "able "+command+":") {
			t.Fatalf("%s stderr %q", command, stderr)
		}
	}
}
