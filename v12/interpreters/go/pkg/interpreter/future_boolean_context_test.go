package interpreter

import (
	"reflect"
	"testing"
)

func TestFutureBooleanGuardsKeepSpawningInterpreter(t *testing.T) {
	// A match/rescue guard uses a short-lived nested VM. Its returned task can
	// begin only after that VM has been released and reset for the pool.
	source := `fn task()->Future bool {spawn {false}}
fn main() {
  print(1 match {case _ if task()=>"wrong",case _=>"match"})
  print(do {raise "original"} rescue {case _ if task()=>"wrong",case _=>"rescue"})
  false && task()
  void
}`
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		for _, executor := range []string{"serial", "goroutine"} {
			t.Run(string(mode)+"/"+executor, func(t *testing.T) {
				exec := selectFixtureExecutor(t, executor)
				defer closeFixtureExecutor(exec)
				got, err := runStdlibExecSourceWithExecutor(t, source, mode, exec)
				if err != nil || !reflect.DeepEqual(got, []string{"match", "rescue"}) {
					t.Fatalf("Future guards: got %v, error %v", got, err)
				}
			})
		}
	}
}
