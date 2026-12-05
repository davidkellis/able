package semanticruntime_test

import (
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticruntime"
)

func TestSemanticExecutorUsesExactNumericOverloadTargets(t *testing.T) {
	program := loadRangeSource(t, `package overload_execution

fn choose(value: i32) -> i32 { 1 }
fn choose(value: String) -> i32 { 2 }

struct Selector {}

methods Selector {
  fn select_value(value: i32) -> i32 { 3 }
  fn select_value(first: i32, second: i32) -> i32 { 4 }
}

fn main() -> void {
  print(choose(7))
  print(choose("seven"))
  print(Selector.select_value(7))
  print(Selector.select_value(7, 8))
}
`)
	supported := []semanticabi.ProgramFeatureSupport{{
		Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.host.print",
	}}
	for run := 0; run < 3; run++ {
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
		want := []string{"1", "2", "3", "4"}
		if len(output) != len(want) {
			t.Fatalf("run %d output = %v, want %v", run+1, output, want)
		}
		for index := range want {
			if output[index] != want[index] {
				t.Fatalf("run %d output = %v, want %v", run+1, output, want)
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
