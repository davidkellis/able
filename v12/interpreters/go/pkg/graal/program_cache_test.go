package graal

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestProgramCacheFollowsItsSources(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("ABLEGRAAL_RUNTIME_CACHE", cache)
	t.Setenv("ABLE_RUN_CACHE", "")
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	entry := filepath.Join(dir, "main.able")
	java := graalJava(t)
	run := func(want string, wantCached bool) {
		t.Helper()
		out := t.TempDir()
		jar, code := CompileProgram(entry, out, []string{"-typecheck", "strict"})
		if code != 0 {
			t.Fatalf("compile exited with %d", code)
		}
		if cached := filepath.Dir(jar) != out; cached != wantCached {
			t.Errorf("cached = %v, want %v", cached, wantCached)
		}
		output, err := exec.Command(java, "-jar", jar).CombinedOutput()
		if err != nil || string(output) != want {
			t.Fatalf("got %q (%v), want %q", output, err, want)
		}
	}
	write("package.yml", "name: app\n")
	write("main.able", "import app.lib.{one}\nfn main() -> void { print(one()) }\n")
	write("lib/one.able", "fn one() -> i32 { 1 }\n")
	run("1\n", false)
	run("1\n", true)
	write("lib/one.able", "fn one() -> i32 { two() }\n")
	write("lib/two.able", "fn two() -> i32 { 2 }\n")
	run("2\n", false)
	run("2\n", true)
	write("lib/one.able", "fn one() -> i32 { 1 }\n")
	write("lib/two.able", "fn two() -> i32 { \"x\" }\n")
	for range 2 {
		if _, code := CompileProgram(entry, t.TempDir(), []string{"-typecheck", "strict"}); code == 0 {
			t.Fatal("a rejected program ran")
		}
	}
	t.Setenv("ABLE_RUN_CACHE", "off")
	write("lib/two.able", "fn two() -> i32 { 2 }\n")
	run("1\n", false)
	run("1\n", false)
}
