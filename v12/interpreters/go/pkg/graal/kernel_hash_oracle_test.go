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
	runHashStorageOracle(t, "HashStorageOracle", "hash oracle passed ")
}

func TestOwnedHashRegistryOracle(t *testing.T) {
	runHashStorageOracle(t, "OwnedHashOracle", "owned hash oracle passed ")
}

func runHashStorageOracle(t *testing.T, name, expected string) {
	t.Helper()
	java := graalJava(t)
	jar := compileJar(t, "hash_oracle.able", "fn main() {}")
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", classes, "testdata/"+name+".java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile hash oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+classes, "able.prog."+name)
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.HasPrefix(string(output), expected) {
		t.Fatalf("hash oracle: %v\n%s", err, output)
	}
	t.Log(strings.TrimSpace(string(output)))
}
