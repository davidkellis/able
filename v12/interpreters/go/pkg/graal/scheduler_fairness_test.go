package graal

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func TestBusyFutureAllowsOtherTasksOnOneCarrier(t *testing.T) {
	sources := map[string]string{
		"worker_loop": `fn main() {
  ready:=Channel.new(1)
  ready.send("seed"); ready.receive()
  task:=spawn {
    ready.send("ready")
    while !future_cancelled() {}
    7_i64
  }
  ready.receive()
  print("ready")
  task.cancel()
  future_flush()
  print("finished")
}`,
		"entry_loop": `fn main() {
  ready:=Channel.new(1)
  ready.send("seed"); ready.receive()
  task:=spawn {ready.send("ready"); 7_i64}
  while !ready.is_closed() {
    item:=ready.try_receive()
    if item {print("ready"); ready.close()}
  }
  print(task.value())
}`,
	}
	java := graalJava(t)
	for name, source := range sources {
		t.Run(name, func(t *testing.T) {
			jar := compileJar(t, name+".able", source)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			out, err := exec.CommandContext(ctx, java,
				"-Djdk.virtualThreadScheduler.parallelism=1", "-Djdk.virtualThreadScheduler.maxPoolSize=1",
				"-jar", jar).CombinedOutput()
			want := "ready\nfinished\n"
			if name == "entry_loop" {
				want = "ready\n7\n"
			}
			if err != nil || string(out) != want {
				t.Fatalf("one-carrier progress: %v (context %v)\n%s", err, ctx.Err(), out)
			}
		})
	}
}
