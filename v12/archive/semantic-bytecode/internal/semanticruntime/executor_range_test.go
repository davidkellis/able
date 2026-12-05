package semanticruntime_test

import (
	"bytes"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/internal/semanticruntime"
	"able/interpreter-go/pkg/driver"
)

func TestSemanticExecutorGeneralRangeFixturesPreserveParityAndCleanup(
	t *testing.T,
) {
	tests := []struct {
		name string
		want []string
	}{
		{"06_01_compiler_for_loop", []string{"sum 6", "range 6"}},
		{"06_02_bytecode_unary_range_cast", []string{"-3", "true", "1", "3", "3", "sum 5"}},
		{"08_01_control_flow_fizzbuzz", []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"}},
		{"08_02_numeric_sum_loop", []string{"total 15"}},
		{"08_02_range_inclusive_exclusive", []string{"inc 1 2 3", "exc 1 2", "desc 3 2 1", "desc_ex 3 2", "neg -2 -1 0 1"}},
		{"11_00_errors_match_loop_combo", []string{"rescued zero", "partial 9"}},
	}
	for index, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadIndexFixture(t, current.name, uint64(1_901+index))
			assertFrozenRangeCalls(t, program)
			for run := 0; run < 3; run++ {
				executeIndexFixture(t, program, current.want)
			}
		})
	}
}

func TestSemanticExecutorRejectsDynamicRangeBeforeEvaluation(t *testing.T) {
	program := loadIndexFixture(t, "08_02_numeric_sum_loop", 1_921)
	found := false
	for index := range program.Calls {
		call := &program.Calls[index]
		if call.Flags&(semanticabi.ProgramCallRangeInclusive|
			semanticabi.ProgramCallRangeExclusive) == 0 {
			continue
		}
		call.Flags |= semanticabi.ProgramCallDynamic
		call.TargetFunction = semanticabi.NoIndex
		found = true
		break
	}
	if !found {
		t.Fatal("fixture has no range target")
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
		t.Fatalf("dynamic range preflight error = %v", err)
	}
	if roots := instance.Roots().Snapshot(); len(roots) != 0 {
		t.Fatalf("preflight opened roots: %#v", roots)
	}
	if stats := instance.Heap().Stats(); stats.LiveObjects != 0 {
		t.Fatalf("preflight allocated objects: %+v", stats)
	}
}

func TestSemanticExecutorLowersRangeInProgramInitializer(t *testing.T) {
	program := loadRangeSource(t, `package range_initializer

values := 1..3

fn main() -> void {
  total := 0
  for value in values {
    total = total + value
  }
  print(`+"`total ${total}`"+`)
}
`)
	assertFrozenRangeCalls(t, program)
	for run := 0; run < 3; run++ {
		executeIndexFixture(t, program, []string{"total 6"})
	}
}

func TestRangeProgramIsDeterministicAndRejectsConflictingMode(t *testing.T) {
	program := loadIndexFixture(t, "08_02_range_inclusive_exclusive", 1_932)
	first, err := semanticabi.EncodeProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	second, err := semanticabi.EncodeProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("range program encoding is not deterministic")
	}
	for index := range program.Calls {
		call := &program.Calls[index]
		if call.Flags&(semanticabi.ProgramCallRangeInclusive|
			semanticabi.ProgramCallRangeExclusive) == 0 {
			continue
		}
		call.Flags |= semanticabi.ProgramCallRangeInclusive |
			semanticabi.ProgramCallRangeExclusive
		if _, err := semanticabi.EncodeProgram(program); err == nil ||
			!strings.Contains(err.Error(), "range") {
			t.Fatalf("conflicting range mode error = %v", err)
		}
		return
	}
	t.Fatal("program has no range call to corrupt")
}

func loadRangeSource(t *testing.T, source string) *semanticabi.ProgramImage {
	t.Helper()
	_, sourceFile, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate semantic runtime test")
	}
	goRoot := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	projectRoot := filepath.Clean(filepath.Join(goRoot, "..", "..", ".."))
	entry := filepath.Join(t.TempDir(), "main.able")
	if err := os.WriteFile(entry, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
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
	loaded, err := loader.Load(entry)
	if err != nil {
		t.Fatal(err)
	}
	program, coverage, err := programlower.LowerProgram(
		loaded,
		projectRoot,
		1_931,
		programlower.Options{
			HostFunctions: map[string]string{"able.math.hypot": "f64"},
		},
	)
	if err != nil {
		t.Fatalf("LowerProgram: %v; coverage=%+v", err, coverage)
	}
	return program
}

func assertFrozenRangeCalls(t *testing.T, program *semanticabi.ProgramImage) {
	t.Helper()
	found := 0
	for index, call := range program.Calls {
		if call.Flags&(semanticabi.ProgramCallRangeInclusive|
			semanticabi.ProgramCallRangeExclusive) == 0 {
			continue
		}
		found++
		if call.Flags&semanticabi.ProgramCallDynamic != 0 {
			var implementations []string
			for _, definition := range program.Definitions {
				if definition.Kind != semanticabi.ProgramDefinitionImplementation {
					continue
				}
				for member := definition.MemberStart; member < definition.MemberStart+definition.MemberCount; member++ {
					record := program.DefinitionMembers[member]
					if record.Kind == semanticabi.ProgramDefinitionMemberImplementationInterface &&
						program.Strings[record.Name] == "Range" {
						implementations = append(implementations, program.Strings[definition.Name])
					}
				}
			}
			t.Fatalf("range call %d is not frozen: %+v; implementations=%v", index, call, implementations)
		}
	}
	if found == 0 {
		t.Fatal("program freezes no range targets")
	}
}
