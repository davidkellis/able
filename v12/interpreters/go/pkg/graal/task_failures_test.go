package graal

import (
	"os/exec"
	"strings"
	"testing"
)

// Spec 12.2.5: failures of tasks that nobody asks. The fixtures have the
// messages; here are the cases whose text or moment they cannot fix.

func runTaskFailures(t *testing.T, name, source string) (stdout, stderr string) {
	t.Helper()
	cmd := exec.Command(graalJava(t), "-jar", compileJar(t, name, source))
	var out, errs strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errs
	if err := cmd.Run(); err != nil {
		t.Fatalf("run: %v\n%s", err, errs.String())
	}
	return out.String(), errs.String()
}

const taskFailureError = `struct Lost { at: String }
impl Error for Lost { fn message(self: Self) -> String { self.at } fn cause(self: Self) -> ?Error { nil } }
fn lose(at: String) -> i64 { raise Lost { at } }
`

// A task that only a finished function held can no longer be asked: it is
// reported when it is collected, before the program ends.
func TestUnaskedFailureOfCollectedTask(t *testing.T) {
	source := taskFailureError + `extern java fn collect() -> void {
  for (int i = 0; i < 20; i++) { System.gc(); Thread.sleep(20); }
  System.err.println("collected");
}
fn hold() -> void { task := spawn lose("held"); future_flush() }
fn main() -> void { hold(); collect() }`
	_, stderr := runTaskFailures(t, "collected_task.able", source)
	if reported, end := strings.Index(stderr, "Unhandled error in a task: held\n"), strings.Index(stderr, "collected\n"); reported < 0 || reported > end {
		t.Fatalf("want the failure before the end, got %q", stderr)
	}
	if strings.Count(stderr, "Unhandled") != 1 {
		t.Fatalf("want one report, got %q", stderr)
	}
}

// Tasks of code loaded at run time are reported with the places in that code.
func TestUnaskedFailureInLoadedCode(t *testing.T) {
	source := `fn main() -> void {
  p := dyn.def_package("plug")!!
  p.def("fn divide(n: i32) -> i32 { 1 // n }
fn start() -> void { spawn divide(0) }")!!
  dynimport plug.{start}
  start()
  future_flush()
  print("end")
}`
	stdout, stderr := runTaskFailures(t, "loaded_task.able", source)
	if stdout != "end\n" || !strings.HasPrefix(stderr, "Unhandled error in a task: division by zero\n  at plug:1:28\n") || !strings.Contains(stderr, "\n  task started at plug:2:22\n") {
		t.Fatalf("got %q and %q", stdout, stderr)
	}
}

// Of many failures at once none is reported twice, and none that somebody asks.
func TestUnaskedFailuresAreReportedOnce(t *testing.T) {
	source := taskFailureError + `fn main() -> void {
  asked: Array (Future i64) := []
  for i in 0...500 { spawn lose(` + "`alone ${i}`" + `); asked.push(spawn lose("asked")) }
  for task in asked { task.value() or { 0 } }
  future_flush()
}`
	_, stderr := runTaskFailures(t, "many_failures.able", source)
	seen := map[string]bool{}
	for _, line := range strings.Split(stderr, "\n") {
		failure, found := strings.CutPrefix(line, "Unhandled error in a task: ")
		if found && (seen[failure] || failure == "asked") {
			t.Fatalf("%q is reported again or was asked", failure)
		}
		seen[failure] = seen[failure] || found
	}
	if !seen["alone 0"] {
		t.Fatalf("no report: %q", stderr)
	}
}
