package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestRendezvousWaiterReuseCloseAndCancellation(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "rendezvous_reuse.able", "fn main()->void {}")
	java := graalJava(t)
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	compile := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar,
		"-d", classes, "testdata/RendezvousChannelCheck.java")
	if output, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("compile rendezvous check: %v\n%s", err, output)
	}
	run := exec.CommandContext(ctx, java, "-Djdk.virtualThreadScheduler.parallelism=1", "-Djdk.virtualThreadScheduler.maxPoolSize=1",
		"-cp", jar+string(os.PathListSeparator)+classes, "RendezvousChannelCheck")
	if output, err := run.CombinedOutput(); err != nil || string(output) != "rendezvous reuse, cancellation and close passed\n" {
		t.Fatalf("rendezvous check: %v (context %v)\n%s", err, ctx.Err(), output)
	}
}
