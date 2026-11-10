package interpreter

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestPipeAndImplicitFixturesPassProgramTypechecking(t *testing.T) {
	t.Setenv(fixtureTypecheckEnv, "strict")
	for _, name := range []string{"06_01_compiler_pipe", "06_03_pipe_call_evaluation", "07_06_implicit_first_parameter", "07_06_pipe_first_parameter", "07_06_implicit_parameter_rebinding"} {
		for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
			t.Run(name+"/"+string(mode), func(t *testing.T) {
				dir := filepath.Join(repositoryRoot(), "v12", "fixtures", "exec", name)
				manifest := readManifest(t, dir)
				outcome := runExecFixtureParity(t, dir, mode)
				if len(outcome.TypecheckDiagnostics) != 0 || outcome.ExitCode != 0 || outcome.ExitSignaled ||
					len(outcome.Stderr) != 0 || !reflect.DeepEqual(outcome.Stdout, manifest.Expect.Stdout) {
					t.Fatalf("checked pipe/implicit fixture: %+v", outcome)
				}
			})
		}
	}
}
