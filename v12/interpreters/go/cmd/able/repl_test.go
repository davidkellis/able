package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The REPL of a development build runs on the JVM, with the library that the
// environment names and without installing another one.
func TestReplUsesTheLibraryAtHand(t *testing.T) {
	requireJava(t)
	home := t.TempDir()
	t.Setenv("ABLE_HOME", home)
	t.Setenv("ABLE_PATH", "")
	t.Setenv("ABLE_MODULE_PATHS", "")
	t.Setenv("ABLE_STDLIB_ROOT", repoStdlibPath(t))
	enterWorkingDir(t, t.TempDir())
	typed := filepath.Join(t.TempDir(), "typed")
	writeFile(t, typed, "n := 40\nn + 2\nimport able.std\n[3, 1].map { x => x * 2 }\nif true {\n  \"many lines\"\n}\n:quit\n")
	input, err := os.Open(typed)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	stdin := os.Stdin
	os.Stdin = input
	defer func() { os.Stdin = stdin }()

	stdout := runCLIExpectSuccess(t, "repl")
	assertTextContainsAll(t, stdout, "42\n", "[6, 2]\n", "many lines\n")
	if _, err := os.Stat(filepath.Join(home, "pkg", "src", "able")); err == nil {
		t.Fatal("the REPL installed a library although one was named")
	}
}
