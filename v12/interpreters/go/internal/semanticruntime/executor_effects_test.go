package semanticruntime_test

import (
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/internal/semanticruntime"
	"able/interpreter-go/pkg/parser"
)

func TestStructuredEffectPayloadCopiesScalarRequestAndResult(t *testing.T) {
	const source = `
package semantic_effect

fn main() -> void {
  print(host_echo(41_i64))
}
`
	moduleParser, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer moduleParser.Close()
	module, err := moduleParser.ParseModule([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, coverage, err := programlower.LowerModule(
		module,
		"semantic_effect.able",
		950,
		programlower.Options{HostEffects: map[string]programlower.HostEffectSpec{
			"host_echo": {
				ReturnType: "i64",
				EffectKind: semanticabi.ProgramEffectClock,
			},
		}},
	)
	if err != nil {
		t.Fatalf("LowerModule: %v; coverage=%#v", err, coverage)
	}
	supported := []semanticabi.ProgramFeatureSupport{
		semanticabi.ProgramFeatureSupport{
			Kind: semanticabi.ProgramFeatureHostEffect,
			Name: "able.host.print",
		},
		semanticabi.ProgramFeatureSupport{
			Kind: semanticabi.ProgramFeatureHostEffect,
			Name: "host_echo",
		},
	}
	instance, err := semanticruntime.NewInstanceForProgram(program, supported)
	if err != nil {
		t.Fatal(err)
	}
	var output []string
	executor, err := semanticruntime.NewExecutor(instance, semanticruntime.HostServices{
		Print: func(value string) { output = append(output, value) },
		Effect: func(request semanticruntime.EffectRequest) semanticruntime.EffectResult {
			if request.Kind != semanticruntime.EffectClock ||
				request.Capability != "host_echo" ||
				len(request.Arguments) != 1 ||
				request.Arguments[0].Tag != semanticabi.TagKindInteger ||
				request.Arguments[0].Scalar != 41 {
				t.Fatalf("request = %#v", request)
			}
			return semanticruntime.EffectResult{
				Status: semanticruntime.EffectResolved,
				Value: semanticruntime.EffectValue{
					Tag: semanticabi.TagKindInteger,
					Aux: 4, Scalar: 42,
				},
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if executor == nil {
		t.Fatal("structured-effect executor is nil")
	}
	stats, err := executor.Execute()
	if err != nil {
		t.Fatal(err)
	}
	if len(output) != 1 || output[0] != "42" {
		t.Fatalf("output = %q", output)
	}
	if stats.OrdinaryCrossings != 0 || stats.HostCrossings != 2 {
		t.Fatalf("crossings = ordinary:%d host:%d", stats.OrdinaryCrossings, stats.HostCrossings)
	}
}

func TestSemanticMutexCapabilityUsesStableHostIDAndLeavesNoHostRoots(t *testing.T) {
	const source = `
package semantic_mutex

import able.kernel.{Mutex}

fn main() -> void {
  mutex: Mutex = Mutex.new()
  mutex.lock()
  mutex.unlock()
  print(7)
}
`
	moduleParser, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer moduleParser.Close()
	module, err := moduleParser.ParseModule([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, coverage, err := programlower.LowerModule(
		module,
		"semantic_mutex.able",
		951,
		programlower.Options{},
	)
	if err != nil {
		t.Fatalf("LowerModule: %v; coverage=%#v", err, coverage)
	}
	supported := semanticruntime.M4FeatureSupport()
	supported = append(supported, semanticabi.ProgramFeatureSupport{
		Kind: semanticabi.ProgramFeatureHostEffect,
		Name: "able.host.print",
	})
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
	if len(output) != 1 || output[0] != "7" {
		t.Fatalf("output = %q", output)
	}
	if stats.OrdinaryCrossings != 0 || stats.HostCrossings != 4 {
		t.Fatalf("crossings = ordinary:%d host:%d", stats.OrdinaryCrossings, stats.HostCrossings)
	}
	if live := instance.Heap().Stats().LiveHosts; live != 0 {
		t.Fatalf("live host objects = %d", live)
	}
}

func TestFutureAwaitRaceSchedulerIsDeterministicAndLeakFree(t *testing.T) {
	program := loadGoverningProgram(t, "future_await_race", 952)
	for run := 0; run < 3; run++ {
		instance, err := semanticruntime.NewInstanceForProgram(
			program,
			append(
				semanticruntime.M4FeatureSupport(),
				semanticabi.ProgramFeatureSupport{
					Kind: semanticabi.ProgramFeatureHostEffect,
					Name: "able.host.print",
				},
			),
		)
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
		if len(output) != 1 || output[0] != "96:96412966:1" {
			t.Fatalf("run %d output = %q", run, output)
		}
		if stats.OrdinaryCrossings != 0 || stats.HostCrossings != 780 {
			t.Fatalf(
				"run %d crossings = ordinary:%d host:%d",
				run,
				stats.OrdinaryCrossings,
				stats.HostCrossings,
			)
		}
		if live := instance.Heap().Stats().LiveHosts; live != 0 {
			t.Fatalf("run %d live host objects = %d", run, live)
		}
		for _, root := range instance.Heap().EnumerateRoots() {
			if root.Category == semanticruntime.RootHostRetained {
				t.Fatalf("run %d leaked host-retained root %d", run, root.ID)
			}
		}
	}
}
