package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestDynamicScalarLinkPublicationAndEffects(t *testing.T) {
	openJars(t)
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	jar := compileJar(t, "dynamic_scalar_link.able", "fn main() {}")
	dir, java := t.TempDir(), graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", dir, "testdata/DynamicScalarLinkCheck.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile dynamic scalar oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "DynamicScalarLinkCheck")
	if output, err := cmd.CombinedOutput(); err != nil || string(output) != "dynamic scalar link checks passed\n" {
		t.Fatalf("dynamic scalar publication: %v\n%s", err, output)
	}
}
