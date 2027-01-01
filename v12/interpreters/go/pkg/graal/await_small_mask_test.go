package graal

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestAwaitSmallSelectionPreservesProtocolAndWideFallback(t *testing.T) {
	source := `interface Awaitable T {
 fn is_ready(self:Self)->bool
 fn is_default(self:Self)->bool {false}
 fn register(self:Self,waker:AwaitWaker)->AwaitRegistration
 fn commit(self:Self)->T
 }
 struct AwaitWaker {wake:fn()->void}
 struct AwaitRegistration {cancel:fn()->void}
 struct Ready {value:i64}
 impl Awaitable i64 for Ready {
  fn is_ready(self:Self)->bool {true}
  fn register(self:Self,waker:AwaitWaker)->AwaitRegistration {raise "ready arm registered"}
  fn commit(self:Self)->i64 {self.value}
 }
 fn main() {task:=spawn {await([Ready {value:7_i64}])};print(task.value())}`
	jar := compileJar(t, "await_small_mask.able", source)
	java := graalJava(t)
	work := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, "-d", work, filepath.Join("testdata", "AwaitSmallMaskCheck.java"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile await oracle: %v\n%s", err, out)
	}
	cmd = exec.CommandContext(ctx, java, "-Xverify:all", "-cp", jar+string(filepath.ListSeparator)+work, "AwaitSmallMaskCheck")
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != "ok\n" {
		t.Fatalf("await protocol oracle: %v\n%s", err, out)
	}
}
