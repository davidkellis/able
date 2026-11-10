package interpreter

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFutureCancellationWithChannelBarriers(t *testing.T) {
	path := filepath.Join(repositoryRoot(), "v12", "fixtures", "exec", "12_04_future_cancel_barriers", "main.able")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"cancel seen true", "cancel result consistent true", "resolved first 31", "resolved second 31", "resolved status true"}
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		for _, executor := range []string{"serial", "goroutine"} {
			t.Run(string(mode)+"/"+executor, func(t *testing.T) {
				for attempt := 0; attempt < 5; attempt++ {
					exec := selectFixtureExecutor(t, executor)
					got, err := runStdlibExecSourceWithExecutor(t, string(source), mode, exec)
					closeFixtureExecutor(exec)
					if err != nil || !reflect.DeepEqual(got, want) {
						t.Fatalf("cancellation barriers: got %v, want %v, error %v", got, want, err)
					}
				}
			})
		}
	}
}
