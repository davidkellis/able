package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestSizeLimitsWithoutAllocating(t *testing.T) {
	openJars(t)
	java := graalJava(t)
	jar := compileJar(t, "sizes_oracle.able", "fn main() {}")
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", classes, "testdata/SizesOracle.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile sizes oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+classes, "able.prog.SizesOracle")
	if output, err := cmd.CombinedOutput(); err != nil || string(output) != "sizes oracle passed\n" {
		t.Fatalf("sizes oracle: %v\n%s", err, output)
	}
}
