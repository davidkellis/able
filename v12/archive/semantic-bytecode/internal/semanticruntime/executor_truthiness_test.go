package semanticruntime_test

import (
	"path/filepath"
	goruntime "runtime"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/internal/semanticruntime"
	"able/interpreter-go/pkg/driver"
)

func TestSemanticExecutorTruthinessParityAcrossUnlikePrograms(t *testing.T) {
	tests := []struct {
		name string
		want []string
	}{
		{
			name: "04_06_02_nullable_truthiness",
			want: []string{"opt none", "opt some 8", "union none", "union some 5"},
		},
		{
			name: "06_11_truthiness_boolean_context",
			want: []string{
				"bang_nil true", "bang_zero false", "bang_void false",
				"bang_err true", "and_false false", "and_nil nil",
				"and_zero 7", "and_err error", "or_false 9", "or_nil 9",
				"or_zero 0", "or_err 9", "opt falsy", "opt2 truthy",
				"res falsy", "res2 truthy",
			},
		},
		{
			name: "08_01_if_truthiness_value",
			want: []string{"chain zero", "no_else nil", "void truthy", "err falsy"},
		},
	}
	for index, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := loadTruthinessFixture(t, test.name, uint64(1_100+index))
			supported := []semanticabi.ProgramFeatureSupport{{
				Kind: semanticabi.ProgramFeatureHostEffect,
				Name: "able.host.print",
			}}
			instance, err := semanticruntime.NewInstanceForProgram(program, supported)
			if err != nil {
				t.Fatal(err)
			}
			var output []string
			executor, err := semanticruntime.NewExecutor(
				instance,
				semanticruntime.HostServices{
					Print: func(value string) { output = append(output, value) },
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			stats, err := executor.Execute()
			if err != nil {
				t.Fatal(err)
			}
			if len(output) != len(test.want) {
				t.Fatalf("output=%q, want=%q", output, test.want)
			}
			for index := range output {
				if output[index] != test.want[index] {
					t.Fatalf("output[%d]=%q, want=%q", index, output[index], test.want[index])
				}
			}
			if stats.OrdinaryCrossings != 0 {
				t.Fatalf("ordinary crossings=%d", stats.OrdinaryCrossings)
			}
		})
	}
}

func loadTruthinessFixture(t *testing.T, name string, programID uint64) *semanticabi.ProgramImage {
	t.Helper()
	_, source, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate semantic runtime tests")
	}
	goRoot := filepath.Clean(filepath.Join(filepath.Dir(source), "..", ".."))
	projectRoot := filepath.Clean(filepath.Join(goRoot, "..", "..", ".."))
	fixtureRoot := filepath.Join(projectRoot, "v12", "fixtures", "exec")
	loader, err := driver.NewLoader([]driver.SearchPath{
		{
			Path: fixtureRoot, Kind: driver.RootUser,
			StdlibSource: driver.StdlibSourceWorkspace,
		},
		{
			Path: filepath.Join(projectRoot, "v12", "kernel", "src"),
			Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace,
		},
		{
			Path: filepath.Join(projectRoot, "..", "able-stdlib", "src"),
			Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	loaded, err := loader.Load(filepath.Join(fixtureRoot, name, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	program, coverage, err := programlower.LowerProgram(
		loaded, projectRoot, programID, programlower.Options{},
	)
	if err != nil {
		t.Fatalf("LowerProgram: %v; coverage=%#v", err, coverage)
	}
	return program
}
