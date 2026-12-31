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
// lost wake-ups, on several carriers, on one and on the scheduler of Able
// programs. Also the memory layout, and that a waiting task uses no processor.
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
	for _, configuration := range [][]string{
		{"-Djdk.virtualThreadScheduler.parallelism=4", "-Djdk.virtualThreadScheduler.maxPoolSize=4"},
		{"-Djdk.virtualThreadScheduler.parallelism=1", "-Djdk.virtualThreadScheduler.maxPoolSize=1"},
		{"-Dscheduler=true", "--add-opens=java.base/java.lang=ALL-UNNAMED", "--add-exports=java.base/jdk.internal.misc=ALL-UNNAMED"},
	} {
		args := append(configuration, "-cp", jar+string(os.PathListSeparator)+classes, "able.prog.BufferedChannelStress", "3000")
		if output, err := exec.CommandContext(ctx, java, args...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %v (context %v)\n%s", configuration, err, ctx.Err(), output)
		}
	}
}
