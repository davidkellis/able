package interpreter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/driver"
)

// The exec fixture 09_04_method_set_visibility_diag checks these cases in the
// typechecker. Here the runtimes must enforce §9.4 on their own, with
// typechecking skipped, on both the tree-walker and the bytecode VM.
func TestMethodSetVisibilityRuntimeWithoutTypecheck(t *testing.T) {
	fixture := filepath.Join(repositoryRoot(), "v12", "fixtures", "exec", "09_04_method_set_visibility_diag")
	const pkg = "exec_09_04_method_set_visibility_diag"
	header := "package " + pkg + "\nimport " + pkg + ".shapes.{Widget}\nimport " + pkg + ".ext\nimport " + pkg + ".ext2\n"
	for _, tc := range []struct {
		name, body, wantErr, wantOut string
	}{
		{name: "unimported_method_set", body: "print(w.hidden())", wantErr: "No field or method named 'hidden'"},
		{name: "ended_block_import", body: "do { import " + pkg + ".ext3 }\n  print(w.hidden())", wantErr: "No field or method named 'hidden'"},
		{name: "block_import_in_scope", body: "import " + pkg + ".ext3\n  print(w.hidden())", wantOut: "ext3 hidden"},
		{name: "duplicate_imported_signatures", body: "print(w.extra())", wantErr: "Ambiguous overload for extra"},
		{name: "private_method", body: "print(w.secret())", wantErr: "private"},
		{name: "defining_package_method", body: "print(w.bump())", wantOut: "shapes bump"},
	} {
		for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
			t.Run(tc.name+"/"+string(mode), func(t *testing.T) {
				dir := t.TempDir()
				entries, err := os.ReadDir(fixture)
				if err != nil {
					t.Fatal(err)
				}
				for _, entry := range entries {
					if entry.Name() == "main.able" || entry.Name() == "manifest.json" {
						continue
					}
					data, err := os.ReadFile(filepath.Join(fixture, entry.Name()))
					if err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(dir, entry.Name()), data, 0o600); err != nil {
						t.Fatal(err)
					}
				}
				source := header + "fn main() -> void {\n  w := Widget { value: 1 }\n  " + tc.body + "\n}\n"
				entry := filepath.Join(dir, "main.able")
				if err := os.WriteFile(entry, []byte(source), 0o600); err != nil {
					t.Fatal(err)
				}
				out, runErr := runProgramSkippingTypecheck(t, entry, dir, mode)
				if tc.wantErr != "" {
					if runErr == nil || !strings.Contains(runErr.Error(), tc.wantErr) {
						t.Fatalf("expected error containing %q, got %v (stdout %v)", tc.wantErr, runErr, out)
					}
					return
				}
				if runErr != nil {
					t.Fatalf("unexpected error: %v", runErr)
				}
				if len(out) != 1 || out[0] != tc.wantOut {
					t.Fatalf("expected stdout [%s], got %v", tc.wantOut, out)
				}
			})
		}
	}
}

func runProgramSkippingTypecheck(t *testing.T, entry, dir string, mode testExecMode) ([]string, error) {
	t.Helper()
	paths, err := buildExecSearchPaths(entry, dir, fixtureManifest{})
	if err != nil {
		t.Fatal(err)
	}
	loader, err := driver.NewLoader(paths)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	program, err := loader.Load(entry)
	if err != nil {
		t.Fatal(err)
	}
	interp := newTestInterpreter(t, mode, nil)
	var stdout []string
	registerPrint(interp, &stdout)
	_, env, _, err := interp.EvaluateProgram(program, ProgramEvaluationOptions{SkipTypecheck: true})
	if err != nil {
		return stdout, err
	}
	mainValue, err := env.Get("main")
	if err != nil {
		t.Fatal(err)
	}
	_, err = interp.CallFunction(mainValue, nil)
	return stdout, err
}
