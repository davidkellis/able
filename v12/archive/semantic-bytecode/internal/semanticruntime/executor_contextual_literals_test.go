package semanticruntime_test

import (
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticruntime"
)

func TestSemanticExecutorCheckedContextualPrimitiveLiteralsStayNativeAndCrossingFree(
	t *testing.T,
) {
	program := loadRangeSource(t, `package contextual_primitive_execution

type Tiny = i8

struct Box {
  value: i64
}

fn accept_i64(value: i64) -> i64 { value }

fn main() -> void {
  small: i8 := 7
  wide: i64 := 3000000000
  argument := accept_i64(3000000001)
  boxed := Box { value: 3000000002 }
  unsigned: u8 := 200
  rounded: f32 := 16777217
  expected: f32 := 16777216
  tiny: Tiny := small
  print(small)
  print(wide)
  print(argument)
  print(boxed.value)
  print(unsigned)
  print(rounded == expected)
  print(tiny)
}
`)
	supported := []semanticabi.ProgramFeatureSupport{{
		Kind: semanticabi.ProgramFeatureHostEffect,
		Name: "able.host.print",
	}}
	want := []string{"7", "3000000000", "3000000001", "3000000002", "200", "true", "7"}
	for run := 0; run < 3; run++ {
		instance, err := semanticruntime.NewInstanceForProgram(program, supported)
		if err != nil {
			t.Fatalf("run %d instance: %v", run+1, err)
		}
		var output []string
		executor, err := semanticruntime.NewExecutor(
			instance,
			semanticruntime.HostServices{
				Print: func(value string) { output = append(output, value) },
			},
		)
		if err != nil {
			t.Fatalf("run %d executor: %v", run+1, err)
		}
		stats, err := executor.Execute()
		if err != nil {
			t.Fatalf("run %d execute: %v", run+1, err)
		}
		if len(output) != len(want) {
			t.Fatalf("run %d output = %q, want %q", run+1, output, want)
		}
		for index := range want {
			if output[index] != want[index] {
				t.Fatalf("run %d output[%d] = %q, want %q", run+1, index, output[index], want[index])
			}
		}
		if stats.OrdinaryCrossings != 0 {
			t.Fatalf("run %d ordinary crossings = %d", run+1, stats.OrdinaryCrossings)
		}
		if heap := instance.Heap().Stats(); heap.LiveHosts != 0 {
			t.Fatalf("run %d retained host heap = %+v", run+1, heap)
		}
	}
}
