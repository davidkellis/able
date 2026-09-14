package semanticruntime_test

import (
	"bytes"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticruntime"
)

func TestSemanticExecutorCallableImagesPreserveCapturesAndCleanup(t *testing.T) {
	tests := []struct {
		name string
		want []string
	}{
		{
			name: "07_02_lambdas_closures_capture",
			want: []string{"closure 5", "factory 12", "verbose 12", "apply 22"},
		},
		{
			name: "06_01_compiler_lambda_closure",
			want: []string{"add 7", "add 13", "triple 15"},
		},
		{
			name: "07_14_local_lambda_monomorphic_constraint",
			want: []string{"42"},
		},
		{
			name: "12_05_mutex_lock_unlock",
			want: []string{
				"with_lock result 99",
				"shared 3",
				"unlock unlock error",
			},
		},
		{
			name: "06_12_19_stdlib_concurrency_channel_mutex_queue",
			want: []string{
				"channel_sum 3",
				"channel_closed true",
				"channel_receive_after_close nil",
				"with_lock_result 3",
				"counter 3",
				"mutex_manual ok",
				"queue_try_enqueue true",
				"queue_dequeue1 7",
				"queue_try_dequeue 8",
				"queue_closed true",
				"queue_dequeue_after_close nil",
			},
		},
	}
	for index, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadTruthinessFixture(
				t,
				current.name,
				uint64(1_300+index),
			)
			if callableCount(program) == 0 {
				t.Fatal("program contains no frozen callable records")
			}
			supported := semanticruntime.M4FeatureSupport()
			supported = append(supported, semanticabi.ProgramFeatureSupport{
				Kind: semanticabi.ProgramFeatureHostEffect,
				Name: "able.host.print",
			})
			instance, err := semanticruntime.NewInstanceForProgram(
				program,
				supported,
			)
			if err != nil {
				t.Fatal(err)
			}
			var output []string
			executor, err := semanticruntime.NewExecutor(
				instance,
				semanticruntime.HostServices{
					Print: func(value string) {
						output = append(output, value)
					},
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			stats, err := executor.Execute()
			if err != nil {
				t.Fatal(err)
			}
			if len(output) != len(current.want) {
				t.Fatalf("output=%q, want=%q", output, current.want)
			}
			for outputIndex := range output {
				if output[outputIndex] != current.want[outputIndex] {
					t.Fatalf(
						"output[%d]=%q, want=%q",
						outputIndex,
						output[outputIndex],
						current.want[outputIndex],
					)
				}
			}
			if stats.OrdinaryCrossings != 0 {
				t.Fatalf(
					"ordinary crossings=%d",
					stats.OrdinaryCrossings,
				)
			}
			if live := instance.Heap().Stats().LiveHosts; live != 0 {
				t.Fatalf("live host objects after execution=%d", live)
			}
			if roots := instance.Roots().Snapshot(); len(roots) != 0 {
				t.Fatalf("roots after execution=%#v", roots)
			}
			collection, err := instance.Heap().Collect()
			if err != nil {
				t.Fatal(err)
			}
			if collection.Reachable != 0 ||
				instance.Heap().Stats().LiveObjects != 0 {
				t.Fatalf(
					"cleanup collection=%+v heap=%+v",
					collection,
					instance.Heap().Stats(),
				)
			}
		})
	}
}

func TestCallableProgramEncodingIsDeterministic(t *testing.T) {
	program := loadTruthinessFixture(
		t,
		"07_02_lambdas_closures_capture",
		1_399,
	)
	roundTrips := 0
	var visit func([]byte)
	visit = func(encoded []byte) {
		image, err := semanticabi.Decode(encoded)
		if err != nil {
			t.Fatal(err)
		}
		for _, callable := range image.Callables {
			decoded, err := semanticabi.Decode(callable.Code)
			if err != nil {
				t.Fatal(err)
			}
			reencoded, err := semanticabi.Encode(decoded)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(callable.Code, reencoded) {
				t.Fatal("callable image codec is not deterministic")
			}
			roundTrips++
			visit(callable.Code)
		}
	}
	for _, function := range program.Functions {
		visit(function.Code)
	}
	if roundTrips == 0 {
		t.Fatal("program contains no callable records")
	}
}

func callableCount(program *semanticabi.ProgramImage) int {
	count := 0
	var visit func([]byte)
	visit = func(encoded []byte) {
		image, err := semanticabi.Decode(encoded)
		if err != nil {
			return
		}
		count += len(image.Callables)
		for _, callable := range image.Callables {
			visit(callable.Code)
		}
	}
	for _, function := range program.Functions {
		visit(function.Code)
	}
	for _, initializer := range program.Initializers {
		visit(initializer.Code)
	}
	return count
}
