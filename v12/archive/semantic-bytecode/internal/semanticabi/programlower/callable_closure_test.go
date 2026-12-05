package programlower

import (
	"path/filepath"
	goruntime "runtime"
	"testing"

	"able/interpreter-go/pkg/driver"
)

func TestCallableGoverningExecutionClosuresAreAdmitted(t *testing.T) {
	_, source, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate programlower tests")
	}
	projectRoot := filepath.Clean(filepath.Join(
		filepath.Dir(source),
		"..", "..", "..", "..", "..", "..",
	))
	fixtureRoot := filepath.Join(projectRoot, "v12", "fixtures", "exec")
	for _, name := range []string{
		"07_02_lambdas_closures_capture",
		"12_05_mutex_lock_unlock",
		"06_12_19_stdlib_concurrency_channel_mutex_queue",
	} {
		t.Run(name, func(t *testing.T) {
			loader, err := driver.NewLoader([]driver.SearchPath{
				{
					Path: fixtureRoot, Kind: driver.RootUser,
					StdlibSource: driver.StdlibSourceWorkspace,
				},
				{
					Path:         filepath.Join(projectRoot, "v12", "kernel", "src"),
					Kind:         driver.RootStdlib,
					StdlibSource: driver.StdlibSourceWorkspace,
				},
				{
					Path:         filepath.Join(projectRoot, "..", "able-stdlib", "src"),
					Kind:         driver.RootStdlib,
					StdlibSource: driver.StdlibSourceWorkspace,
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			defer loader.Close()
			loaded, err := loader.Load(
				filepath.Join(fixtureRoot, name, "main.able"),
			)
			if err != nil {
				t.Fatal(err)
			}
			closure, err := AnalyzeExecutionClosure(loaded, Options{})
			if err != nil {
				t.Fatal(err)
			}
			if !closure.Admitted() {
				t.Fatalf("execution closure=%#v", closure)
			}
		})
	}
}
