package interpreter

import (
	"reflect"
	"testing"
)

const futureUFCSHandleSource = `import able.kernel.{Channel}
type Job=Future i64
fn keep(task:Job)->Job {task}
fn main()->void {
 gate:Channel i64:=Channel.new(0)
 task:=spawn {gate.receive() or{e=>raise e}}
 bound:=task.keep
 retained:=bound()
 print(task.status() match{case Pending{}=>true,case _=>false})
 print(retained.status() match{case Pending{}=>true,case _=>false})
 gate.send(7_i64)
 print(retained.value() or{e=>raise e})
 print(task.keep().value() or{e=>raise e})
 print(task.status() match{case Resolved{}=>true,case _=>false})
}`

func TestFutureUFCSKeepsPendingHandleAndCanonicalMembers(t *testing.T) {
	want := []string{"true", "true", "7", "7", "true"}
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			executor := selectFixtureExecutor(t, "goroutine")
			defer closeFixtureExecutor(executor)
			got, err := runStdlibExecSourceWithExecutor(t, futureUFCSHandleSource, mode, executor)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %v, %v; want %v", got, err, want)
			}
		})
	}
}
