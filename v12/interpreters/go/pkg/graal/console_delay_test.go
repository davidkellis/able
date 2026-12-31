package graal

import (
	"io"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Output to a pipe is shown soon after it was written, though the program goes
// on without printing more: whole lines, and text without a line end. A second
// piece must appear too, after the flusher found nothing to do for a while.
func TestPipedOutputDoesNotWaitForTheProgram(t *testing.T) {
	jar := compileJar(t, "console_delay", `
extern java fn pause(ms: i64) -> void { try { Thread.sleep(ms); } catch (InterruptedException e) {} }
extern java fn put(text: String) -> void { System.out.write(text.getBytes(), 0, text.length()); }

fn main() -> void {
  print("listening")
  pause(1500)
  put("part")
  pause(60000)
}
`)
	cmd := exec.Command(graalJava(t), "-jar", jar)
	cmd.Env = testCompilerEnvironment(t)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	stop := time.AfterFunc(20*time.Second, func() { _ = cmd.Process.Kill() })
	defer func() {
		stop.Stop()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	for _, want := range []string{"listening\n", "part"} {
		got := make([]byte, len(want))
		if _, err := io.ReadFull(stdout, got); err != nil || string(got) != want {
			t.Fatalf("read %q (%v) while the program waits, want %q", got, err, want)
		}
	}
}

// The flusher leaves a stream of many short lines whole and in order.
func TestPipedOutputStaysWholeWhileFlushed(t *testing.T) {
	jar := compileJar(t, "console_order", `
extern java fn pause(ms: i64) -> void { try { Thread.sleep(ms); } catch (InterruptedException e) {} }

fn main() -> void {
  for i in 0..2000 {
    print(i)
    print("line")
    if i % 100 == 0 { pause(30) }
  }
}
`)
	lines := strings.Split(strings.TrimSuffix(runJar(t, graalJava(t), jar), "\n"), "\n")
	if len(lines) != 4000 && len(lines) != 4002 {
		t.Fatalf("%d lines", len(lines))
	}
	for i := 1; i < len(lines); i += 2 {
		if lines[i] != "line" {
			t.Fatalf("line %d is %q", i, lines[i])
		}
	}
}
