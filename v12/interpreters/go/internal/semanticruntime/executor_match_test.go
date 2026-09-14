package semanticruntime_test

import (
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticruntime"
)

func TestSemanticExecutorGeneralMatchFixturesPreserveParityAndCleanup(
	t *testing.T,
) {
	tests := []struct {
		name string
		want []string
	}{
		{
			name: "04_06_04_union_guarded_match_exhaustive",
			want: []string{"ok 3", "zero 0", "retry", "err oops"},
		},
		{
			name: "06_05_control_flow_expr_value",
			want: []string{"if 7", "match two", "if_else no"},
		},
		{
			name: "06_03_cast_error_payload_recovery",
			want: []string{"recovered payload 7"},
		},
		{
			name: "08_01_bytecode_match_basic",
			want: []string{"zero", "one", "many", "negative"},
		},
		{
			name: "08_01_bytecode_match_subject",
			want: []string{"counter 0", "result 10"},
		},
		{
			name: "08_01_union_match_basic",
			want: []string{"zero", "num 3", "num 4"},
		},
	}
	for index, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadIndexFixture(
				t,
				current.name,
				uint64(1_301+index),
			)
			for run := 0; run < 3; run++ {
				executeIndexFixture(t, program, current.want)
			}
		})
	}
}

func TestSemanticExecutorMatchGuardFallthroughIsNonExhaustiveAndCleansUp(
	t *testing.T,
) {
	program := loadIndexFixture(t, "08_01_match_guards_exhaustiveness", 1_306)
	for run := 0; run < 3; run++ {
		instance, err := semanticruntime.NewInstanceForProgram(
			program,
			indexFeatureSupport(),
		)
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
		if err == nil || !strings.Contains(err.Error(), "match is not exhaustive") {
			t.Fatalf("non-exhaustive match error = %v", err)
		}
		if strings.Join(output, "\n") != "guard zero" {
			t.Fatalf("output = %q", output)
		}
		if stats.OrdinaryCrossings != 0 {
			t.Fatalf("ordinary crossings = %d", stats.OrdinaryCrossings)
		}
		if roots := instance.Roots().Snapshot(); len(roots) != 0 {
			t.Fatalf("roots after failed match = %#v", roots)
		}
		if _, err := instance.Heap().Collect(); err != nil {
			t.Fatal(err)
		}
		if live := instance.Heap().Stats().LiveObjects; live != 0 {
			t.Fatalf("live objects after failed match cleanup = %d", live)
		}
	}
}
