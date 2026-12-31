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
	runImplementationEntry(t, "../../../../fixtures/exec/07_04_deep_mutual_recursion/main.able",
		"true\ntrue\n30000\n20000\nfalse\n")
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

// Stack exhaustion ends the program with the shared one-line diagnostic and
// exit code 1, in the entrypoint, in a task and inside a rescue, without a
// Java trace.
func TestStackOverflowEndsProgramWithDiagnostic(t *testing.T) {
	for _, body := range []string{
		`print(forever(0))`,
		`task := spawn forever(0)
  print(task.value())`,
		`print(do { forever(0) } rescue { case _: Error => 0 })`,
	} {
		source := "fn forever(n: i64) -> i64 { if n < 0 { 0 } else { 1 + forever(n + 1) } }\nfn main() {\n  " + body + "\n}\n"
		got := smallStackFailure(t, compileJar(t, "overflow.able", source))
		if got != "stack overflow: recursion too deep\n" {
			t.Fatalf("overflow diagnostic %q for %s", got, body)
		}
		if strings.Contains(got, "java.") {
			t.Fatalf("java trace in %q", got)
		}
	}
}

// Mutual recursion (f calls g calls f), through functions, methods or a
// callback, ends with the diagnostic at once rather than after unwinding
// every frame.
func TestMutualRecursionOverflowEndsWithDiagnostic(t *testing.T) {
	for _, call := range []string{`ping(0)`, `Walker { step: 1 }.down(0)`, `countdown(0)`} {
		source := `fn ping(n: i64) -> i64 { if n < 0 { 0 } else { 1 + pong(n + 1) } }
fn pong(n: i64) -> i64 { 1 + ping(n + 1) }
struct Walker { step: i64 }
methods Walker {
  fn #down(n: i64) -> i64 { if n < 0 { 0 } else { #across(n + 1) + #step } }
  fn #across(n: i64) -> i64 { #down(n + 1) + 1 }
}
fn twice(f: i64 -> i64, n: i64) -> i64 { f(n) }
fn countdown(n: i64) -> i64 { 1 + twice(countdown, n + 1) }
fn main() {
  print(` + call + `)
}
`
		started := time.Now()
		got := smallStackFailure(t, compileJar(t, "mutual_overflow.able", source))
		if got != "stack overflow: recursion too deep\n" {
			t.Fatalf("overflow diagnostic %q for %s", got, call)
		}
		if elapsed := time.Since(started); elapsed > 20*time.Second {
			t.Fatalf("overflow of %s took %s", call, elapsed)
		}
	}
}

// Recursion through lambdas, which the call graph cannot name, ends at once
// too: two lambdas calling each other, a lambda calling itself through its
// variable, and a lambda called back by a named function.
func TestLambdaRecursionOverflowEndsWithDiagnostic(t *testing.T) {
	for _, body := range []string{
		`ping: (i64) -> i64 := fn(n: i64) -> i64 { n }
  pong := fn(n: i64) -> i64 { ping(n + 1) + 1 }
  ping = fn(n: i64) -> i64 { pong(n + 1) + 1 }
  print(ping(0))`,
		`f: (i64) -> i64 := fn(n: i64) -> i64 { n }
  f = fn(n: i64) -> i64 { f(n + 1) + 1 }
  print(f(0))`,
		`f: (i64) -> i64 := fn(n: i64) -> i64 { n }
  f = fn(n: i64) -> i64 { 1 + twice(f, n + 1) }
  print(f(0))`,
	} {
		source := "fn twice(f: i64 -> i64, n: i64) -> i64 { f(n) }\nfn main() {\n  " + body + "\n}\n"
		started := time.Now()
		got := smallStackFailure(t, compileJar(t, "lambda_overflow.able", source))
		if got != "stack overflow: recursion too deep\n" {
			t.Fatalf("overflow diagnostic %q for %s", got, body)
		}
		if elapsed := time.Since(started); elapsed > 20*time.Second {
			t.Fatalf("overflow of %s took %s", body, elapsed)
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
