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

func TestSemanticExecutorGoverningProgramParityAndZeroOrdinaryCrossings(t *testing.T) {
	cases := []struct {
		name          string
		want          []string
		hostCrossings uint64
	}{
		{name: "fixed_width_128", want: []string{"9:8872316649623652056", "15:48270715034"}, hostCrossings: 2},
		{name: "distance_field", want: []string{"3.399550641094634e+06"}, hostCrossings: 2_000_001},
		{name: "array_slice_window", want: []string{"137999:3648189002"}, hostCrossings: 1},
		{name: "future_await_race", want: []string{"96:96412966:1"}, hostCrossings: 780},
	}
	for index, current := range cases {
		t.Run(current.name, func(t *testing.T) {
			program := loadGoverningProgram(t, current.name, uint64(901+index))
			supported := semanticruntime.M4FeatureSupport()
			supported = append(supported,
				semanticabi.ProgramFeatureSupport{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.host.print"},
				semanticabi.ProgramFeatureSupport{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.math.hypot"},
			)
			instance, err := semanticruntime.NewInstanceForProgram(program, supported)
			if err != nil {
				t.Fatal(err)
			}
			var output []string
			executor, err := semanticruntime.NewExecutor(instance, semanticruntime.HostServices{
				Print: func(value string) { output = append(output, value) },
			})
			if err != nil {
				t.Fatal(err)
			}
			stats, err := executor.Execute()
			if err != nil {
				t.Fatal(err)
			}
			if len(output) != len(current.want) {
				t.Fatalf("output = %q, want %q", output, current.want)
			}
			for index := range output {
				if output[index] != current.want[index] {
					t.Fatalf("output[%d] = %q, want %q", index, output[index], current.want[index])
				}
			}
			if stats.OrdinaryCrossings != 0 {
				t.Fatalf("ordinary crossings = %d", stats.OrdinaryCrossings)
			}
			if stats.HostCrossings != current.hostCrossings {
				t.Fatalf("host crossings = %d, want %d", stats.HostCrossings, current.hostCrossings)
			}
			if live := instance.Heap().Stats().LiveHosts; live != 0 {
				t.Fatalf("live host objects after execution = %d, want 0", live)
			}
		})
	}
}

func loadGoverningProgram(t *testing.T, name string, id uint64) *semanticabi.ProgramImage {
	t.Helper()
	_, sourceFile, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate semanticruntime test")
	}
	goRoot := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	projectRoot := filepath.Clean(filepath.Join(goRoot, "..", "..", ".."))
	loader, err := driver.NewLoader([]driver.SearchPath{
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
	entry := filepath.Join(projectRoot, "v12", "examples", "benchmarks", name, name+".able")
	loaded, err := loader.Load(entry)
	if err != nil {
		t.Fatal(err)
	}
	program, coverage, err := programlower.LowerProgram(
		loaded, projectRoot, id,
		programlower.Options{HostFunctions: map[string]string{"able.math.hypot": "f64"}},
	)
	if err != nil {
		t.Fatalf("LowerProgram: %v; coverage=%#v", err, coverage)
	}
	return program
}
