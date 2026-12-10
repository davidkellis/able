package graal

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestDeepRecursionSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/07_04_deep_recursion/main.able",
		"20000\n20000\n15001\n200010000\n")
}

// The entrypoint and spawned tasks run on 1 GiB stacks: a million simple
// frames fit, as they do in a Go goroutine.
func TestMillionFrameRecursionInMainAndTasks(t *testing.T) {
	source := `fn depth(n: i64) -> i64 { if n == 0 { 0 } else { 1 + depth(n - 1) } }
fn main() {
  print(depth(1000000))
  task := spawn depth(1000000)
  print(task.value())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "million_frames.able", source)); got != "1000000\n1000000\n" {
		t.Fatalf("deep recursion output %q", got)
	}
}

// Stack exhaustion ends the program with an Able diagnostic and exit code 1,
// in the entrypoint, in a task and inside a rescue, without a Java trace.
func TestStackOverflowEndsProgramWithDiagnostic(t *testing.T) {
	for _, body := range []string{
		`print(forever(0))`,
		`task := spawn forever(0)
  print(task.value())`,
		`print(do { forever(0) } rescue { case _: Error => 0 })`,
	} {
		source := "fn forever(n: i64) -> i64 { 1 + forever(n + 1) }\nfn main() {\n  " + body + "\n}\n"
		got := smallStackFailure(t, compileJar(t, "overflow.able", source))
		if got != "runtime: overflow.able:1:33 stack overflow: recursion exceeded the 64 MiB stack\n" {
			t.Fatalf("overflow diagnostic %q for %s", got, body)
		}
		if strings.Contains(got, "java.") {
			t.Fatalf("java trace in %q", got)
		}
	}
}

// smallStackFailure runs a jar whose stacks are 64 MiB, so that exhausting
// them is quick and cheap, and returns its stderr after exit code 1.
func smallStackFailure(t *testing.T, jar string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, graalJava(t), "-Dable.stackMiB=64", "-jar", jar)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
		t.Fatalf("expected exit 1: %v\nstdout: %s\nstderr: %s", err, &stdout, &stderr)
	}
	return stderr.String()
}
