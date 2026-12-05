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

func TestCompleteGoverningProgramsConstructSemanticInstances(t *testing.T) {
	_, sourceFile, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate semanticruntime test")
	}
	goRoot := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	projectRoot := filepath.Clean(filepath.Join(goRoot, "..", "..", ".."))
	stdlibRoot := filepath.Join(projectRoot, "..", "able-stdlib", "src")
	supported := []semanticabi.ProgramFeatureSupport{
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.host.print"},
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.math.hypot"},
	}
	for index, name := range []string{"fixed_width_128", "distance_field", "array_slice_window"} {
		t.Run(name, func(t *testing.T) {
			loader, err := driver.NewLoader([]driver.SearchPath{
				{
					Path: filepath.Join(projectRoot, "v12", "kernel", "src"),
					Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace,
				},
				{
					Path: stdlibRoot, Kind: driver.RootStdlib,
					StdlibSource: driver.StdlibSourceWorkspace,
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			defer loader.Close()
			entry := filepath.Join(
				projectRoot, "v12", "examples", "benchmarks", name, name+".able",
			)
			loaded, err := loader.Load(entry)
			if err != nil {
				t.Fatal(err)
			}
			program, coverage, err := programlower.LowerProgram(
				loaded, projectRoot, uint64(601+index),
				programlower.Options{HostFunctions: map[string]string{"able.math.hypot": "f64"}},
			)
			if err != nil {
				t.Fatalf("LowerProgram: %v; coverage=%#v", err, coverage)
			}
			instance, err := semanticruntime.NewInstanceForProgram(program, supported)
			if err != nil {
				t.Fatal(err)
			}
			if instance == nil {
				t.Fatal("semantic instance is nil")
			}
		})
	}
}
