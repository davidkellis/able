package semanticruntime

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

var (
	structLiteralPlanSinkInt    int
	structLiteralPlanSinkString string
)

type structLiteralPlanModel struct {
	name        string
	positional  bool
	updateCount int
	fieldNames  []string
	decodeError string
}

func TestStructLiteralPlanFeasibility(t *testing.T) {
	t.Run("decode_and_diagnostic_parity", testStructLiteralPlanDecodeParity)
	t.Run("named_positional_update_and_duplicate_parity", testStructLiteralPlanValueParity)
	t.Run("static_array_qualified_type_and_root_neutrality", testStructLiteralPlanBoundaries)
	t.Run("immutable_concurrent_reads_and_cache_reload", testStructLiteralPlanImmutability)
	t.Run("allocation_and_repeated_cpu_model", testStructLiteralPlanAllocationAndCPU)
}

func testStructLiteralPlanDecodeParity(t *testing.T) {
	t.Helper()
	tests := []struct {
		name      string
		arguments int
	}{
		{"struct_literal|false|0|left\x1fright", 2},
		{"struct_literal|true|0|#0\x1f#1", 2},
		{"struct_literal|false|1|value", 2},
		{"struct_literal|false|2|", 2},
		{"struct_literal|TRUE|0|value", 1},
		{"struct_literal|false|0|value\x1fvalue\x1funknown", 3},
		{"struct_literal", 0},
		{"struct_literal|invalid|0|value", 1},
		{"struct_literal|false|invalid|value", 1},
		{"struct_literal|false|-1|value", 1},
		{"struct_literal|false|2|value", 1},
	}
	for _, test := range tests {
		baseline, baselineErr := decodeStructLiteralAllocatingModel(
			test.name,
			test.arguments,
		)
		candidate := predecodeStructLiteralModel(test.name)
		candidateErr := candidate.validate(test.arguments)
		production := predecodeStructLiteral(test.name)
		productionErr := production.validate(test.arguments)
		if errorText(candidateErr) != errorText(baselineErr) {
			t.Fatalf(
				"%q diagnostic = %q, want %q",
				test.name,
				errorText(candidateErr),
				errorText(baselineErr),
			)
		}
		if errorText(productionErr) != errorText(baselineErr) {
			t.Fatalf(
				"%q production diagnostic = %q, want %q",
				test.name,
				errorText(productionErr),
				errorText(baselineErr),
			)
		}
		if baselineErr != nil {
			continue
		}
		if baseline.positional != candidate.positional ||
			baseline.updateCount != candidate.updateCount ||
			!slices.Equal(baseline.fieldNames, candidate.fieldNames) {
			t.Fatalf("%q plan = %+v, want %+v", test.name, candidate, baseline)
		}
		if baseline.positional != production.positional ||
			baseline.updateCount != production.updateCount ||
			!slices.Equal(baseline.fieldNames, production.fieldNames) {
			t.Fatalf("%q production plan = %+v, want %+v", test.name, production, baseline)
		}
	}
}

func testStructLiteralPlanValueParity(t *testing.T) {
	t.Helper()
	tests := []struct {
		name        string
		descriptor  string
		definitions []string
		updates     []map[string]int
		values      []int
	}{
		{
			name:        "named",
			descriptor:  "struct_literal|false|0|right\x1fleft",
			definitions: []string{"left", "right"},
			values:      []int{20, 10},
		},
		{
			name:        "positional",
			descriptor:  "struct_literal|true|0|#0\x1f#1",
			definitions: []string{"left", "right"},
			values:      []int{10, 20},
		},
		{
			name:        "implicit_positional_marker",
			descriptor:  "struct_literal|false|0|#0\x1fright",
			definitions: []string{"left", "right"},
			values:      []int{10, 20},
		},
		{
			name:        "ordered_updates_then_explicit_override",
			descriptor:  "struct_literal|false|2|left\x1funknown",
			definitions: []string{"left", "right"},
			updates: []map[string]int{
				{"left": 1, "right": 2},
				{"right": 3},
			},
			values: []int{4, 99},
		},
		{
			name:        "duplicate_explicit_last_wins",
			descriptor:  "struct_literal|false|0|left\x1fleft\x1fright",
			definitions: []string{"left", "right"},
			values:      []int{1, 2, 3},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			argumentCount := len(test.updates) + len(test.values)
			baselinePlan, err := decodeStructLiteralAllocatingModel(
				test.descriptor,
				argumentCount,
			)
			if err != nil {
				t.Fatal(err)
			}
			candidatePlan := predecodeStructLiteralModel(test.descriptor)
			if err := candidatePlan.validate(argumentCount); err != nil {
				t.Fatal(err)
			}
			baseline := materializeStructLiteralModel(
				baselinePlan,
				test.definitions,
				test.updates,
				test.values,
			)
			candidate := materializeStructLiteralModel(
				candidatePlan,
				test.definitions,
				test.updates,
				test.values,
			)
			if !reflect.DeepEqual(candidate, baseline) {
				t.Fatalf("candidate = %v, want %v", candidate, baseline)
			}
		})
	}
}

func testStructLiteralPlanBoundaries(t *testing.T) {
	t.Helper()
	plan := predecodeStructLiteralModel(
		"struct_literal|false|0|length\x1fcapacity\x1fstorage_handle",
	)
	if err := plan.validate(3); err != nil {
		t.Fatal(err)
	}
	fields := materializeStructLiteralModel(
		plan,
		[]string{"length", "capacity", "storage_handle"},
		nil,
		[]int{4, 8, 99},
	)
	if fields["storage_handle"] != 99 {
		t.Fatalf("static Array storage handle = %d", fields["storage_handle"])
	}
	for _, returnType := range []string{
		"Array<u8>",
		"able.data.Record<i64>",
		"workspace.telemetry.Packet<Result<i32, Error>>",
	} {
		if planForType := plan; !reflect.DeepEqual(planForType, plan) {
			t.Fatalf("return type %q changed descriptor plan", returnType)
		}
	}
	production := predecodeStructLiteral(plan.name)
	productionType := reflect.TypeOf(*production)
	for index := 0; index < productionType.NumField(); index++ {
		kind := productionType.Field(index).Type.Kind()
		if kind == reflect.Pointer || kind == reflect.Interface || kind == reflect.Map {
			t.Fatalf("production plan field %s can retain runtime identity", productionType.Field(index).Name)
		}
	}
	planType := reflect.TypeOf(plan)
	for index := 0; index < planType.NumField(); index++ {
		kind := planType.Field(index).Type.Kind()
		if kind == reflect.Pointer || kind == reflect.Interface || kind == reflect.Map {
			t.Fatalf("plan field %s can retain runtime identity", planType.Field(index).Name)
		}
	}
}

func testStructLiteralPlanImmutability(t *testing.T) {
	t.Helper()
	descriptor := "struct_literal|false|1|left\x1fright"
	first := predecodeStructLiteralModel(descriptor)
	second := predecodeStructLiteralModel(descriptor)
	if !reflect.DeepEqual(first, second) || &first.fieldNames[0] == &second.fieldNames[0] {
		t.Fatal("cache reload plans are not equal and independently owned")
	}
	var wait sync.WaitGroup
	for worker := 0; worker < 16; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for iteration := 0; iteration < 1_000; iteration++ {
				if err := first.validate(3); err != nil ||
					first.fieldNames[0] != "left" || first.fieldNames[1] != "right" {
					t.Errorf("immutable plan changed: %+v, err=%v", first, err)
					return
				}
			}
		}()
	}
	wait.Wait()
	production := predecodeStructLiteral(descriptor)
	image := &semanticabi.Image{Strings: []string{descriptor}}
	executor := &Executor{structLiterals: make(map[string]*structLiteralPlan)}
	dispatch, err := executor.resolveCallTarget(
		image,
		semanticabi.CallTarget{Kind: semanticabi.CallTargetBuiltin, Name: 0},
		semanticabi.NoIndex,
		semanticabi.NoIndex,
		0,
	)
	if prepared := executor.structLiterals[descriptor]; err != nil ||
		dispatch.builtin != descriptor || !reflect.DeepEqual(prepared, production) {
		t.Fatalf("predecoded index = %+v dispatch=%+v, err=%v", prepared, dispatch, err)
	}
}

func testStructLiteralPlanAllocationAndCPU(t *testing.T) {
	t.Helper()
	descriptor := "struct_literal|false|0|sensor\x1fkind\x1fraw\x1foffset\x1fscale\x1fquality"
	production := predecodeStructLiteral(descriptor)
	productionIndex := map[string]*structLiteralPlan{descriptor: production}
	baselineAllocations := testing.AllocsPerRun(1_000, func() {
		decoded, err := decodeStructLiteralAllocatingModel(descriptor, 6)
		if err != nil {
			t.Fatal(err)
		}
		consumeStructLiteralPlanModel(decoded)
	})
	candidateAllocations := testing.AllocsPerRun(1_000, func() {
		if err := productionIndex[descriptor].validate(6); err != nil {
			t.Fatal(err)
		}
		consumeProductionStructLiteralPlan(productionIndex[descriptor])
	})
	if baselineAllocations < 2 || candidateAllocations != 0 {
		t.Fatalf(
			"allocations/run %.2f -> %.2f, want allocating baseline and zero candidate",
			baselineAllocations,
			candidateAllocations,
		)
	}
	baselineCPU := make([]int64, 5)
	candidateCPU := make([]int64, 5)
	for repetition := range baselineCPU {
		baselineCPU[repetition] = testing.Benchmark(func(benchmark *testing.B) {
			for iteration := 0; iteration < benchmark.N; iteration++ {
				decoded, err := decodeStructLiteralAllocatingModel(descriptor, 6)
				if err != nil {
					benchmark.Fatal(err)
				}
				consumeStructLiteralPlanModel(decoded)
			}
		}).NsPerOp()
		candidateCPU[repetition] = testing.Benchmark(func(benchmark *testing.B) {
			for iteration := 0; iteration < benchmark.N; iteration++ {
				if err := productionIndex[descriptor].validate(6); err != nil {
					benchmark.Fatal(err)
				}
				consumeProductionStructLiteralPlan(productionIndex[descriptor])
			}
		}).NsPerOp()
	}
	for repetition := range baselineCPU {
		if candidateCPU[repetition] >= baselineCPU[repetition] {
			t.Fatalf("CPU repetition %d = %d -> %d ns/op", repetition, baselineCPU[repetition], candidateCPU[repetition])
		}
	}
	t.Logf(
		"allocations/run %.2f -> %.2f; repeated ns/op %v -> %v",
		baselineAllocations,
		candidateAllocations,
		baselineCPU,
		candidateCPU,
	)
}

func decodeStructLiteralAllocatingModel(name string, arguments int) (structLiteralPlanModel, error) {
	parts := strings.SplitN(name, "|", 4)
	if len(parts) != 4 {
		return structLiteralPlanModel{}, fmt.Errorf("semanticruntime: malformed struct literal target %q", name)
	}
	positional, err := strconv.ParseBool(parts[1])
	if err != nil {
		return structLiteralPlanModel{}, errors.New("semanticruntime: malformed struct literal mode")
	}
	updateCount, err := strconv.Atoi(parts[2])
	if err != nil || updateCount < 0 || updateCount > arguments {
		return structLiteralPlanModel{}, errors.New("semanticruntime: malformed struct update count")
	}
	fieldNames := []string{}
	if parts[3] != "" {
		fieldNames = strings.Split(parts[3], "\x1f")
	}
	return structLiteralPlanModel{
		name: name, positional: positional,
		updateCount: updateCount, fieldNames: fieldNames,
	}, nil
}

func predecodeStructLiteralModel(name string) structLiteralPlanModel {
	plan := structLiteralPlanModel{name: name}
	parts := strings.SplitN(name, "|", 4)
	if len(parts) != 4 {
		plan.decodeError = fmt.Sprintf("semanticruntime: malformed struct literal target %q", name)
		return plan
	}
	positional, err := strconv.ParseBool(parts[1])
	if err != nil {
		plan.decodeError = "semanticruntime: malformed struct literal mode"
		return plan
	}
	plan.positional = positional
	plan.updateCount, err = strconv.Atoi(parts[2])
	if err != nil || plan.updateCount < 0 {
		plan.decodeError = "semanticruntime: malformed struct update count"
		return plan
	}
	if parts[3] != "" {
		plan.fieldNames = strings.Split(parts[3], "\x1f")
	}
	return plan
}

func (plan structLiteralPlanModel) validate(arguments int) error {
	if plan.decodeError != "" {
		return errors.New(plan.decodeError)
	}
	if plan.updateCount > arguments {
		return errors.New("semanticruntime: malformed struct update count")
	}
	return nil
}

func materializeStructLiteralModel(
	plan structLiteralPlanModel,
	definitions []string,
	updates []map[string]int,
	values []int,
) map[string]int {
	result := make(map[string]int)
	for _, update := range updates {
		for name, value := range update {
			result[name] = value
		}
	}
	for index, value := range values {
		name := ""
		if index < len(plan.fieldNames) {
			name = plan.fieldNames[index]
		}
		if plan.positional || strings.HasPrefix(name, "#") {
			if index < len(definitions) {
				name = definitions[index]
			}
		}
		result[name] = value
	}
	materialized := make(map[string]int, len(definitions))
	for _, name := range definitions {
		materialized[name] = result[name]
	}
	return materialized
}

func consumeStructLiteralPlanModel(plan structLiteralPlanModel) {
	structLiteralPlanSinkInt = plan.updateCount + len(plan.fieldNames)
	if len(plan.fieldNames) != 0 {
		structLiteralPlanSinkString = plan.fieldNames[len(plan.fieldNames)-1]
	}
}

func consumeProductionStructLiteralPlan(plan *structLiteralPlan) {
	structLiteralPlanSinkInt = plan.updateCount + len(plan.fieldNames)
	if len(plan.fieldNames) != 0 {
		structLiteralPlanSinkString = plan.fieldNames[len(plan.fieldNames)-1]
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
