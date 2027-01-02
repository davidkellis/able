package graal

import (
	"strings"
	"testing"
)

const testTasksProlog = `import able.time.{sleep,Duration}
import able.concurrency.{on_task_failure}
fn save(n:i32)->!void {if n==0 {Failure{message:"disk full"}}}
`

// A failed task that nobody asks makes the test fail that started it (spec
// 12.2.5).
func TestGraalTestCommandTaskFailures(t *testing.T) {
	root := testCommandWorkspace(t, testTasksProlog+`
describe("tasks") { s =>
  s.before_each { _ => spawn {sleep(Duration.from_millis(10));void};void }
  s.it("returns an error") { _ => spawn save(0); void }
  s.it("raises one later") { _ => spawn {spawn {sleep(Duration.from_millis(200));save(0)!};void}; void }
  s.it("keeps the task") { _ => kept:=spawn save(0);expect(1).to(eq(1)) }
  s.it("fails itself as well") { _ => spawn save(0);expect(1).to(eq(2)) }
  s.it("asks") { _ => task:=spawn save(0);expect(task.value() match {case e:Error=>e.message(),case _=>""}).to(eq("disk full")) }
  s.it("has a handler") { _ => on_task_failure {_=>void};spawn save(0);void }
  s.it("has no handler any more") { _ => spawn save(0);void }
  s.it("cancels") { _ => task:=spawn {sleep(Duration.from_secs(20));save(0)!};task.cancel();void }
  s.it("leaves one alone") { _ => spawn {sleep(Duration.from_secs(60));save(0)!};void }
}`)
	out, stderr, code := executeTestCommand(t, root)
	for _, line := range []string{
		"tasks returns an error … FAIL: Unhandled error in a task: disk full\n  task started at ",
		"tasks raises one later … FAIL: Unhandled error in a task: disk full\n  at ",
		"tasks keeps the task … FAIL: Unhandled error in a task: disk full\n",
		"tasks fails itself as well … FAIL: expected values to be equal (expected 2, got 1)\nUnhandled error in a task: disk full\n",
		"tasks asks … ok\n", "tasks has a handler … ok\n", "tasks has no handler any more … FAIL: Unhandled",
		"tasks cancels … ok\n", "tasks leaves one alone … ok\n",
	} {
		if !strings.Contains(out, line) {
			t.Errorf("missing %q in\n%s", line, out)
		}
	}
	if code != 1 || stderr != "" {
		t.Errorf("exit %d, %q", code, stderr)
	}
}

// A task that fails after its test has ended makes the run fail.
func TestGraalTestCommandLateTaskFailure(t *testing.T) {
	root := testCommandWorkspace(t, testTasksProlog+`
describe("late") { s =>
  s.it("leaves a task alone") { _ => spawn {sleep(Duration.from_millis(1300));save(0)!};void }
  s.it("runs then") { _ => sleep(Duration.from_millis(900)) }
}`)
	out, stderr, code := executeTestCommand(t, root)
	if out != "late leaves a task alone … ok\nlate runs then … ok\n" || code != 1 ||
		!strings.HasPrefix(stderr, "Unhandled error in a task of the test \"late leaves a task alone\": disk full\n") {
		t.Errorf("exit %d\n%s\n%s", code, out, stderr)
	}
}
