package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestDynamicArgumentHelpersBelongToProducer(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "dynamic_argument_owner.able", "fn main() {}")
	dir, java := t.TempDir(), graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", dir,
		"testdata/DynamicArgumentOwnerCheck.java", "testdata/DynArgument_bbbbbbbbbbbbbbbbbbbbbbbb.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile producer owner oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-Xverify:all", "-cp", jar+string(os.PathListSeparator)+dir,
		"able.prog.DynamicArgumentOwnerCheck", jar, filepath.Join(dir, "producer.jar"))
	if output, err := cmd.CombinedOutput(); err != nil || string(output) != "argument owner checks passed\n" {
		t.Fatalf("producer argument helper ownership: %v\n%s", err, output)
	}
}
