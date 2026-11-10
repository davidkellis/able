package interpreter

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestDynamicInterfaceFixtureBothCheckedModes(t *testing.T) {
	t.Setenv(fixtureTypecheckEnv, "strict")
	for _, name := range []string{"13_28_dyn_interface_adapters", "13_29_dyn_interface_scopes", "13_30_dyn_foreign_interface_proofs", "13_31_dyn_declaration_identity", "13_32_dyn_shared_nominal_values", "13_33_dyn_published_proof_ambiguity"} {
		dir := filepath.Join(repositoryRoot(), "v12", "fixtures", "exec", name)
		manifest := readManifest(t, dir)
		for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
			t.Run(name+"/"+string(mode), func(t *testing.T) {
				outcome := runExecFixtureParity(t, dir, mode)
				if len(outcome.TypecheckDiagnostics) != 0 || outcome.ExitCode != 0 || outcome.ExitSignaled ||
					len(outcome.Stderr) != 0 || !reflect.DeepEqual(outcome.Stdout, manifest.Expect.Stdout) {
					t.Fatalf("checked dynamic interface fixture: %+v", outcome)
				}
			})
		}
	}
}
