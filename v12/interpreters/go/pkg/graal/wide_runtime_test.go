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

func TestWideIntegerRuntimeAgainstIndependentOracle(t *testing.T) {
	openJars(t)
	java := graalJava(t)
	jar := compileJar(t, "wide_oracle.able", "fn main() {}")
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	javac := filepath.Join(filepath.Dir(java), "javac")
	cmd := exec.CommandContext(ctx, javac, "--release", "21", "-cp", jar, "-d", classes, "testdata/WideIntegerOracle.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile wide oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+classes, "able.prog.WideIntegerOracle")
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.HasPrefix(string(output), "wide oracle passed ") {
		t.Fatalf("wide runtime oracle: %v\n%s", err, output)
	}
	t.Log(strings.TrimSpace(string(output)))
}
