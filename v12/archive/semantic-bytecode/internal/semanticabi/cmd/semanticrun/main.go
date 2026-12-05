package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/internal/semanticruntime"
	"able/interpreter-go/pkg/driver"
)

func main() {
	projectRoot := flag.String("project-root", ".", "Able repository root")
	stdlibRoot := flag.String("stdlib-root", "", "canonical stdlib source root")
	cpuProfile := flag.String("cpuprofile", "", "optional CPU profile path")
	memoryProfile := flag.String("memprofile", "", "optional allocation profile path")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: semanticrun [flags] entry.able")
		os.Exit(2)
	}
	root, err := filepath.Abs(*projectRoot)
	if err != nil {
		fatal(err)
	}
	if *stdlibRoot == "" {
		*stdlibRoot = filepath.Join(root, "..", "able-stdlib", "src")
	}
	loader, err := driver.NewLoader([]driver.SearchPath{
		{
			Path: filepath.Join(root, "v12", "kernel", "src"),
			Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace,
		},
		{
			Path: *stdlibRoot, Kind: driver.RootStdlib,
			StdlibSource: driver.StdlibSourceWorkspace,
		},
	})
	if err != nil {
		fatal(err)
	}
	defer loader.Close()
	loaded, err := loader.Load(flag.Arg(0))
	if err != nil {
		fatal(err)
	}
	program, coverage, err := programlower.LowerProgram(
		loaded, root, 1001,
		programlower.Options{HostFunctions: map[string]string{"able.math.hypot": "f64"}},
	)
	if err != nil {
		fatal(err)
	}
	instance, err := semanticruntime.NewInstanceForProgram(program, []semanticabi.ProgramFeatureSupport{
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.host.print"},
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.math.hypot"},
	})
	if err != nil {
		fatal(fmt.Errorf("%w; flow rejections: %+v", err, coverage.FlowRejections))
	}
	executor, err := semanticruntime.NewExecutor(instance, semanticruntime.HostServices{
		Print: func(value string) { fmt.Fprintln(os.Stdout, value) },
	})
	if err != nil {
		fatal(err)
	}
	if *cpuProfile != "" {
		profile, createErr := os.Create(*cpuProfile)
		if createErr != nil {
			fatal(createErr)
		}
		defer profile.Close()
		if startErr := pprof.StartCPUProfile(profile); startErr != nil {
			fatal(startErr)
		}
		defer pprof.StopCPUProfile()
	}
	stats, err := executor.Execute()
	if err != nil {
		fatal(err)
	}
	if *memoryProfile != "" {
		runtime.GC()
		profile, createErr := os.Create(*memoryProfile)
		if createErr != nil {
			fatal(createErr)
		}
		if writeErr := pprof.WriteHeapProfile(profile); writeErr != nil {
			_ = profile.Close()
			fatal(writeErr)
		}
		if closeErr := profile.Close(); closeErr != nil {
			fatal(closeErr)
		}
	}
	if stats.OrdinaryCrossings != 0 {
		fatal(fmt.Errorf("ordinary crossings: %d", stats.OrdinaryCrossings))
	}
	if os.Getenv("ABLE_SEMANTIC_STATS") != "" {
		fmt.Fprintf(
			os.Stderr,
			"instructions=%d calls=%d ordinary_crossings=%d host_crossings=%d collections=%d live_objects=%d wide_arena=%d wide_materialized=%d wide_collections=%d wide_peak_slots=%d nominal_objects=%d array_objects=%d other_objects=%d\n",
			stats.Instructions, stats.FunctionCalls, stats.OrdinaryCrossings,
			stats.HostCrossings, stats.Collections, instance.Heap().Stats().LiveObjects,
			stats.WideArenaValues, stats.WideMaterialized, stats.WideCollections,
			stats.WidePeakSlots, stats.NominalObjects, stats.ArrayObjects,
			stats.OtherObjects,
		)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
