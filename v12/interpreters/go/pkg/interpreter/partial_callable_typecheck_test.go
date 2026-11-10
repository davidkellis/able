package interpreter

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestPartialCallableFixturesPassProgramTypechecking(t *testing.T) {
	t.Setenv(fixtureTypecheckEnv, "strict")
	for _, name := range []string{"07_05_partial_callable_capture", "07_05_bound_callable_values", "07_04_apply_callable_capture"} {
		for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
			t.Run(name+"/"+string(mode), func(t *testing.T) {
				dir := filepath.Join(repositoryRoot(), "v12", "fixtures", "exec", name)
				manifest := readManifest(t, dir)
				outcome := runExecFixtureParity(t, dir, mode)
				if len(outcome.TypecheckDiagnostics) != 0 || outcome.ExitCode != 0 || outcome.ExitSignaled ||
					len(outcome.Stderr) != 0 || !reflect.DeepEqual(outcome.Stdout, manifest.Expect.Stdout) {
					t.Fatalf("checked callable fixture: %+v", outcome)
				}
			})
		}
	}
}
