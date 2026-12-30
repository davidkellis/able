package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHashKernelCanonicalEncodingOracle(t *testing.T) {
	openJars(t)
	runRuntimeOracle(t, "HashStorageOracle", "hash oracle passed ")
}

func TestOwnedHashRegistryOracle(t *testing.T) {
	openJars(t)
	runRuntimeOracle(t, "OwnedHashOracle", "owned hash oracle passed ")
}

func TestFloatDisplayAgainstReference(t *testing.T) {
	openJars(t)
	runRuntimeOracle(t, "FloatDisplayOracle", "float display passed ")
}

func runRuntimeOracle(t *testing.T, name, expected string) {
	t.Helper()
	java := graalJava(t)
	jar := compileJar(t, "runtime_oracle.able", "fn main() {}")
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", classes, "testdata/"+name+".java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile %s: %v\n%s", name, err, output)
	}
	// With java.lang open, as the jar's manifest has it, and closed: the
	// runtime reads String storage only when it is open.
	for _, access := range []string{"--add-opens=java.base/java.lang=ALL-UNNAMED", "-Dable.java.lang=closed"} {
		cmd = exec.CommandContext(ctx, java, access, "-cp", jar+string(os.PathListSeparator)+classes, "able.prog."+name)
		output, err := cmd.CombinedOutput()
		if err != nil || !strings.HasPrefix(string(output), expected) {
			t.Fatalf("%s: %v\n%s", name, err, output)
		}
		t.Log(strings.TrimSpace(string(output)))
	}
}
