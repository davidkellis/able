package semanticruntime_test

import (
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticruntime"
)

func TestSemanticExecutorGeneralInterfaceUpcastsPreserveParityAndCleanup(
	t *testing.T,
) {
	tests := []struct {
		name string
		want []string
	}{
		{
			name: "10_01_interface_defaults_composites",
			want: []string{
				"tag:core", "core", "tag:core", "core", "hello", "hello",
			},
		},
		{
			name: "10_03_interface_type_dynamic_dispatch",
			want: []string{"robot-7", "human-Ada", "robot-7"},
		},
		{
			name: "10_04_interface_dispatch_defaults_generics",
			want: []string{"desc:Quill", "token tok alpha", "token tok 42"},
		},
		{
			name: "10_06_interface_generic_param_dispatch",
			want: []string{"show:alpha", "show:alpha"},
		},
		{
			name: "10_07_interface_default_chain",
			want: []string{"a:b", "b"},
		},
		{
			name: "10_08_interface_default_override",
			want: []string{"desc:neo"},
		},
		{
			name: "10_12_interface_union_target_dispatch",
			want: []string{"alpha", "beta"},
		},
		{
			name: "10_15_interface_default_generic_method",
			want: []string{"tag L alpha", "tag L 7"},
		},
		{
			name: "10_16_interface_value_storage",
			want: []string{"bot-3", "hi Ada"},
		},
		{
			name: "10_18_recursive_self_static_safety",
			want: []string{"7:7", "7:7", "box-7"},
		},
	}
	for index, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadIndexFixture(
				t,
				current.name,
				uint64(1_501+index),
			)
			if len(program.Upcasts) == 0 {
				t.Fatal("program has no frozen interface upcasts")
			}
			for run := 0; run < 3; run++ {
				executeIndexFixture(t, program, current.want)
			}
		})
	}
}

func TestSemanticExecutorRejectsUnfrozenInterfaceUpcastBeforeEvaluation(
	t *testing.T,
) {
	program := loadIndexFixture(
		t,
		"10_03_interface_type_dynamic_dispatch",
		1_511,
	)
	program.Upcasts = nil
	program.UpcastImplementations = nil
	program.UpcastMethods = nil
	program.UpcastTypeArguments = nil
	instance, err := semanticruntime.NewInstanceForProgram(
		program,
		indexFeatureSupport(),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, err = semanticruntime.NewExecutor(
		instance,
		semanticruntime.HostServices{},
	)
	if err == nil ||
		!strings.Contains(err.Error(), "interface upcast site") {
		t.Fatalf("unfrozen interface preflight error = %v", err)
	}
	if roots := instance.Roots().Snapshot(); len(roots) != 0 {
		t.Fatalf("preflight opened roots: %#v", roots)
	}
	if stats := instance.Heap().Stats(); stats.LiveObjects != 0 {
		t.Fatalf("preflight allocated objects: %+v", stats)
	}
}

func TestProgramInterfaceUpcastRecordsAreDeterministicAndValid(
	t *testing.T,
) {
	first := loadIndexFixture(
		t,
		"10_18_recursive_self_static_safety",
		1_512,
	)
	second := loadIndexFixture(
		t,
		"10_18_recursive_self_static_safety",
		1_512,
	)
	firstBytes, err := semanticabi.EncodeProgram(first)
	if err != nil {
		t.Fatal(err)
	}
	secondBytes, err := semanticabi.EncodeProgram(second)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstBytes) != string(secondBytes) {
		index := 0
		for index < len(firstBytes) &&
			index < len(secondBytes) &&
			firstBytes[index] == secondBytes[index] {
			index++
		}
		endFirst := min(len(firstBytes), index+240)
		endSecond := min(len(secondBytes), index+240)
		t.Fatalf(
			"interface-upcast program encoding differs at %d:\nfirst=%s\nsecond=%s",
			index,
			firstBytes[index:endFirst],
			secondBytes[index:endSecond],
		)
	}
}

func TestProgramInterfaceUpcastValidatorRejectsIncompleteDictionaries(
	t *testing.T,
) {
	tests := []struct {
		name   string
		mutate func(*semanticabi.ProgramImage)
		want   string
	}{
		{
			name: "missing implementation",
			mutate: func(program *semanticabi.ProgramImage) {
				program.Upcasts[0].ImplementationCount = 0
			},
			want: "has no implementation",
		},
		{
			name: "duplicate method name",
			mutate: func(program *semanticabi.ProgramImage) {
				for index := range program.Upcasts {
					record := &program.Upcasts[index]
					if record.MethodCount < 2 {
						continue
					}
					program.UpcastMethods[record.MethodStart+1].Name =
						program.UpcastMethods[record.MethodStart].Name
					return
				}
				t.Fatal("fixture has no multi-method interface dictionary")
			},
			want: "repeats method name",
		},
	}
	for _, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadIndexFixture(
				t,
				"10_01_interface_defaults_composites",
				1_513,
			)
			current.mutate(program)
			first := semanticabi.ValidateProgram(program)
			second := semanticabi.ValidateProgram(program)
			if first == nil || second == nil ||
				first.Error() != second.Error() ||
				!strings.Contains(first.Error(), current.want) {
				t.Fatalf(
					"validation errors = %v and %v, want %q",
					first,
					second,
					current.want,
				)
			}
		})
	}
}
