package interpreter

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestDynamicAbsenceFixtureBothCheckedModes(t *testing.T) {
	t.Setenv(fixtureTypecheckEnv, "strict")
	dir := filepath.Join(repositoryRoot(), "v12", "fixtures", "exec", "13_17_dynimport_absence_values")
	manifest := readManifest(t, dir)
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			outcome := runExecFixtureParity(t, dir, mode)
			if len(outcome.TypecheckDiagnostics) != 0 || outcome.ExitCode != 0 || outcome.ExitSignaled ||
				len(outcome.Stderr) != 0 || !reflect.DeepEqual(outcome.Stdout, manifest.Expect.Stdout) {
				t.Fatalf("checked dynamic absence fixture: %+v", outcome)
			}
		})
	}
}
