package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestDynamicAbsenceLinkPublicationAndEffects(t *testing.T) {
	openJars(t)
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	jar := compileJar(t, "dynamic_absence_link.able", "fn main() {}")
	dir, java := t.TempDir(), graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", dir, "testdata/DynamicAbsenceLinkCheck.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile dynamic absence oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "DynamicAbsenceLinkCheck")
	if output, err := cmd.CombinedOutput(); err != nil || string(output) != "dynamic absence link checks passed\n" {
		t.Fatalf("dynamic absence publication: %v\n%s", err, output)
	}
}
