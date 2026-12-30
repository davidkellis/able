package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Races on buffered channels: delivery, order, close, cancellation, await and
// lost wake-ups, on several carriers and on one.
func TestBufferedChannelStress(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "channel_stress.able", "fn main()->void {}")
	java := graalJava(t)
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	compile := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar,
		"-d", classes, "testdata/BufferedChannelStress.java")
	if output, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("compile stress: %v\n%s", err, output)
	}
	for _, carriers := range []string{"4", "1"} {
		run := exec.CommandContext(ctx, java, "-Djdk.virtualThreadScheduler.parallelism="+carriers,
			"-Djdk.virtualThreadScheduler.maxPoolSize="+carriers,
			"-cp", jar+string(os.PathListSeparator)+classes, "able.prog.BufferedChannelStress", "3000")
		if output, err := run.CombinedOutput(); err != nil {
			t.Fatalf("%s carriers: %v (context %v)\n%s", carriers, err, ctx.Err(), output)
		}
	}
}
