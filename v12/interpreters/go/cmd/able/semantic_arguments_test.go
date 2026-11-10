package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSemanticBytecodeSelectsWithProgramArgumentsAndKeepsCacheIndependent(t *testing.T) {
	dir := t.TempDir()
	configureSemanticArgumentTestEnv(t)
	enterWorkingDir(t, dir)
	t.Setenv(semanticSelectionTraceEnv, "1")
	t.Setenv(semanticImageCacheDirEnv, filepath.Join(t.TempDir(), "semantic-cache"))
	writeFile(t, filepath.Join(dir, "main.able"), "\nimport able.os\n\nfn main() {\n"+
		"  values := os.args()\n"+
		"  print(`arguments ${values.len()}:${values.get(0)!}`)\n"+
		"}\n")

	code, stdout, stderr := captureCLI(t, []string{
		"--exec-mode=semantic-bytecode", "run", "main.able", "first launch",
	})
	if code != 0 {
		t.Fatalf("semantic argument cache miss returned %d: %s", code, stderr)
	}
	assertOutputContainsAll(t, stdout, "arguments 1:first launch")
	assertTextContainsAll(t, stderr, "image cache miss", "selected before program evaluation")
	if strings.Contains(stderr, "fresh legacy bytecode instance") {
		t.Fatalf("argument launch crossed to legacy execution: %s", stderr)
	}

	code, stdout, stderr = captureCLI(t, []string{
		"--exec-mode=semantic-bytecode", "run", "main.able", "second launch",
	})
	if code != 0 {
		t.Fatalf("semantic argument cache hit returned %d: %s", code, stderr)
	}
	assertOutputContainsAll(t, stdout, "arguments 1:second launch")
	assertTextContainsAll(t, stderr, "image cache hit", "selected before program evaluation")
}

func configureSemanticArgumentTestEnv(t *testing.T) {
	t.Helper()
	t.Setenv("ABLE_HOME", filepath.Join(t.TempDir(), "home"))
	t.Setenv("ABLE_MODULE_PATHS", repoStdlibPath(t))
	t.Setenv("ABLE_PATH", repoKernelPath(t))
}
