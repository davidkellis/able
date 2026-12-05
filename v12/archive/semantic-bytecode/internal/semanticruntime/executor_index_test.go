package semanticruntime_test

import (
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/internal/semanticruntime"
	"able/interpreter-go/pkg/driver"
)

func TestSemanticExecutorGeneralIndexFixturesPreserveParityAndCleanup(
	t *testing.T,
) {
	tests := []struct {
		name string
		want []string
	}{
		{
			name: "04_07_02_alias_generic_substitution",
			want: []string{"sum 10", "first hi", "recovered fallback"},
		},
		{
			name: "06_01_compiler_compound_assignment",
			want: []string{"x 4", "arr 3", "and 2", "shl 8"},
		},
		{
			name: "06_01_compiler_index_assignment_value",
			want: []string{"value 9"},
		},
		{
			name: "06_03_operator_overloading_interfaces",
			want: []string{"sum 4,6", "idx 10 99"},
		},
		{
			name: "06_08_array_ops_mutability",
			want: []string{
				"size 3", "alias 20", "push 4 4", "pop 4 size 3",
				"get nil", "set error", "assign error", "set 8", "sum 31",
			},
		},
		{
			name: "11_03_rescue_rethrow_standard_errors",
			want: []string{
				"inner division by zero", "outer division by zero",
				"outer type div", "ensure div", "div result 0",
				"index 99 2", "ensure index", "idx result 99",
			},
		},
	}
	for index, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadIndexFixture(t, current.name, uint64(1_101+index))
			assertFrozenIndexCalls(t, program)
			for run := 0; run < 3; run++ {
				executeIndexFixture(t, program, current.want)
			}
		})
	}
}

func TestSemanticExecutorRejectsDynamicIndexTargetBeforeEvaluation(t *testing.T) {
	program := loadIndexFixture(
		t,
		"06_03_operator_overloading_interfaces",
		1_201,
	)
	found := false
	for index := range program.Calls {
		call := &program.Calls[index]
		if call.Flags&semanticabi.ProgramCallIndexGet == 0 {
			continue
		}
		call.Flags |= semanticabi.ProgramCallDynamic
		call.Flags &^= semanticabi.ProgramCallIndexNative
		call.TargetFunction = semanticabi.NoIndex
		found = true
		break
	}
	if !found {
		t.Fatal("fixture has no frozen index get target")
	}
	instance, err := semanticruntime.NewInstanceForProgram(
		program,
		indexFeatureSupport(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := semanticruntime.NewExecutor(
		instance,
		semanticruntime.HostServices{},
	); err == nil || !strings.Contains(err.Error(), "unresolved call target") {
		t.Fatalf("dynamic index preflight error = %v", err)
	}
	if roots := instance.Roots().Snapshot(); len(roots) != 0 {
		t.Fatalf("preflight opened roots: %#v", roots)
	}
	if stats := instance.Heap().Stats(); stats.LiveObjects != 0 {
		t.Fatalf("preflight allocated objects: %+v", stats)
	}
}

func loadIndexFixture(
	t *testing.T,
	name string,
	id uint64,
) *semanticabi.ProgramImage {
	t.Helper()
	_, source, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate semantic runtime test")
	}
	goRoot := filepath.Clean(filepath.Join(filepath.Dir(source), "..", ".."))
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
	entry := filepath.Join(
		projectRoot,
		"v12", "fixtures", "exec", name, "main.able",
	)
	loaded, err := loader.Load(entry)
	if err != nil {
		t.Fatal(err)
	}
	program, coverage, err := programlower.LowerProgram(
		loaded,
		projectRoot,
		id,
		programlower.Options{
			HostFunctions: map[string]string{"able.math.hypot": "f64"},
		},
	)
	if err != nil {
		t.Fatalf("LowerProgram: %v; coverage=%+v", err, coverage)
	}
	return program
}

func assertFrozenIndexCalls(t *testing.T, program *semanticabi.ProgramImage) {
	t.Helper()
	indexCalls := 0
	for index, call := range program.Calls {
		if call.Flags&(semanticabi.ProgramCallIndexGet|
			semanticabi.ProgramCallIndexSet) == 0 {
			continue
		}
		indexCalls++
		if call.Flags&semanticabi.ProgramCallDynamic != 0 {
			t.Fatalf("index call %d remains dynamic: %+v", index, call)
		}
		if call.Flags&semanticabi.ProgramCallIndexNative == 0 &&
			call.TargetFunction == semanticabi.NoIndex {
			t.Fatalf("index call %d has no frozen disposition: %+v", index, call)
		}
	}
	if indexCalls == 0 {
		t.Fatal("fixture has no indexed protocol calls")
	}
}

func executeIndexFixture(
	t *testing.T,
	program *semanticabi.ProgramImage,
	want []string,
) {
	t.Helper()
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
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(output, "\n") != strings.Join(want, "\n") {
		t.Fatalf("output = %q, want %q", output, want)
	}
	if stats.OrdinaryCrossings != 0 {
		t.Fatalf("ordinary crossings = %d", stats.OrdinaryCrossings)
	}
	if stats := instance.Heap().Stats(); stats.LiveHosts != 0 {
		t.Fatalf("live host objects after execution = %d", stats.LiveHosts)
	}
	if roots := instance.Roots().Snapshot(); len(roots) != 0 {
		t.Fatalf("roots after execution = %#v", roots)
	}
	collection, err := instance.Heap().Collect()
	if err != nil {
		t.Fatal(err)
	}
	if collection.Reachable != 0 ||
		instance.Heap().Stats().LiveObjects != 0 {
		t.Fatalf(
			"cleanup collection = %+v, heap = %+v",
			collection,
			instance.Heap().Stats(),
		)
	}
}

func indexFeatureSupport() []semanticabi.ProgramFeatureSupport {
	supported := semanticruntime.M4FeatureSupport()
	return append(
		supported,
		semanticabi.ProgramFeatureSupport{
			Kind: semanticabi.ProgramFeatureHostEffect,
			Name: "able.host.print",
		},
		semanticabi.ProgramFeatureSupport{
			Kind: semanticabi.ProgramFeatureHostEffect,
			Name: "able.math.hypot",
		},
	)
}
