package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestDynamicNativeArgumentLinkOrder(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "dynamic_argument_order.able", "fn main() {}")
	dir, java := t.TempDir(), graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", dir,
		"testdata/DynamicArgumentOrderCheck.java", "testdata/FutureArgument_aaaaaaaaaaaaaaaaaaaaaaaa.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile native argument order oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-Xverify:all", "-cp", jar+string(os.PathListSeparator)+dir, "able.prog.DynamicArgumentOrderCheck")
	if output, err := cmd.CombinedOutput(); err != nil || string(output) != "native argument order checks passed\n" {
		t.Fatalf("native argument conversion order: %v\n%s", err, output)
	}
}
