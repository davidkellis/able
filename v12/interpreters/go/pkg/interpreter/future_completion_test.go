package interpreter

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFutureCancelCompletionAcrossInterpreters(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "12_35_future_annotation_completion", "main.able")
	source, err := os.ReadFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"true", "true", "0", "after", "17", "true", "false", "true"}
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			executor := selectFixtureExecutor(t, "goroutine")
			defer closeFixtureExecutor(executor)
			got, err := runStdlibExecSourceWithExecutor(t, string(source), mode, executor)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %v, %v; want %v", got, err, want)
			}
		})
	}
}
