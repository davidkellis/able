package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestValueViewPreservesChangingHostObservation(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "changing_host_view.able", "fn main(){}")
	dir, java := t.TempDir(), graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	compile := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", dir, "testdata/ViewHostControl.java")
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("host view oracle compile: %v\n%s", err, out)
	}
	run := exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "ViewHostControl")
	if out, err := run.CombinedOutput(); err != nil || string(out) != "host view contract passed\n" {
		t.Fatalf("host view oracle: %v\n%s", err, out)
	}
}
