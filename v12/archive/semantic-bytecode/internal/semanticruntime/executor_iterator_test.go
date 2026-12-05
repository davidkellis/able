package semanticruntime_test

import (
	"bytes"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/internal/semanticruntime"
	"able/interpreter-go/pkg/parser"
)

func TestSemanticExecutorGeneralIteratorLiteralsPreserveParityAndCleanup(
	t *testing.T,
) {
	tests := []struct {
		name string
		want []string
	}{
		{"06_01_compiler_iterator_literal", []string{"1", "2", "[iterator_end]"}},
		{"06_07_generator_yield_iterator_end", []string{"gen-start", "next1 value 1", "gen-after-yield", "next2 end", "next3 end"}},
		{"06_07_iterator_pipeline", []string{"value 1 doubled 2 squared 4", "value 2 doubled 4 squared 16", "value 3 doubled 6 squared 36", "value 4 doubled 8 squared 64"}},
		{"07_09_bytecode_iterator_yield", []string{"end", "total 13"}},
	}
	for index, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadIndexFixture(t, current.name, uint64(1_601+index))
			assertFrozenIteratorLiteral(t, program)
			for run := 0; run < 3; run++ {
				executeIndexFixture(t, program, current.want)
			}
		})
	}
}

func TestSemanticExecutorIteratorCloseIsLazyIdempotentAndSticky(t *testing.T) {
	source := []byte(`package iterator_close

fn main() -> void {
  iter := Iterator i32 { gen =>
    print("generator-ran")
    gen.yield(1)
  }
  iter.close()
  iter.close()
  print(iter.next())
}`)
	moduleParser, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	module, parseErr := moduleParser.ParseModule(source)
	moduleParser.Close()
	if parseErr != nil {
		t.Fatal(parseErr)
	}
	program, coverage, err := programlower.LowerModule(
		module,
		"iterator_close.able",
		1_621,
		programlower.Options{},
	)
	if err != nil {
		t.Fatalf("lower iterator close: %v; coverage=%+v", err, coverage)
	}
	for run := 0; run < 3; run++ {
		executeIndexFixture(t, program, []string{"[iterator_end]"})
	}
}

func TestSemanticProgramIteratorImageIsDeterministicAndRejectsKindMismatch(
	t *testing.T,
) {
	program := loadIndexFixture(t, "06_07_generator_yield_iterator_end", 1_620)
	first, err := semanticabi.EncodeProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	second, err := semanticabi.EncodeProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("iterator program image encoding is not deterministic")
	}

	found := false
	for functionIndex := range program.Functions {
		function := &program.Functions[functionIndex]
		image, err := semanticabi.Decode(function.Code)
		if err != nil {
			t.Fatal(err)
		}
		for callableIndex := range image.Callables {
			callable := &image.Callables[callableIndex]
			if callable.Flags&semanticabi.CallableFlagGenerator == 0 {
				continue
			}
			callable.Flags &^= semanticabi.CallableFlagGenerator
			if _, err := semanticabi.Encode(image); err == nil || !strings.Contains(
				err.Error(),
				"callable kind mismatch",
			) {
				t.Fatalf("generator kind mismatch error = %v", err)
			}
			found = true
			break
		}
		if found {
			break
		}
	}
	if !found {
		t.Fatal("program has no generator callable to corrupt")
	}
}

func TestSemanticProgramFreezesAllSevenReachableIteratorLiterals(t *testing.T) {
	programs := []string{
		"06_01_compiler_iterator_literal",
		"06_07_generator_yield_iterator_end",
		"06_07_iterator_pipeline",
		"06_12_18_stdlib_collections_array_range",
		"07_07_bytecode_implicit_iterator",
		"07_09_bytecode_iterator_yield",
		"07_10_iterator_reentrancy",
	}
	for index, name := range programs {
		t.Run(name, func(t *testing.T) {
			program := loadIndexFixture(t, name, uint64(1_611+index))
			assertFrozenIteratorLiteral(t, program)
		})
	}
}

func TestSemanticExecutorIteratorReentrancyFailsAndCleansUp(t *testing.T) {
	program := loadIndexFixture(t, "07_10_iterator_reentrancy", 1_607)
	assertFrozenIteratorLiteral(t, program)
	for run := 0; run < 3; run++ {
		instance, err := semanticruntime.NewInstanceForProgram(
			program,
			indexFeatureSupport(),
		)
		if err != nil {
			t.Fatal(err)
		}
		executor, err := semanticruntime.NewExecutor(
			instance,
			semanticruntime.HostServices{},
		)
		if err != nil {
			t.Fatal(err)
		}
		stats, err := executor.Execute()
		if err == nil || !strings.Contains(
			err.Error(),
			"iterator.next re-entered while suspended at yield",
		) {
			t.Fatalf("reentrancy error = %v", err)
		}
		if stats.OrdinaryCrossings != 0 {
			t.Fatalf("ordinary crossings = %d", stats.OrdinaryCrossings)
		}
		if roots := instance.Roots().Snapshot(); len(roots) != 0 {
			t.Fatalf("roots after reentrancy = %#v", roots)
		}
		if _, err := instance.Heap().Collect(); err != nil {
			t.Fatal(err)
		}
		if live := instance.Heap().Stats().LiveObjects; live != 0 {
			t.Fatalf("live objects after reentrancy = %d", live)
		}
	}
}

func assertFrozenIteratorLiteral(t *testing.T, program *semanticabi.ProgramImage) {
	t.Helper()
	found := 0
	for _, function := range program.Functions {
		image, err := semanticabi.Decode(function.Code)
		if err != nil {
			t.Fatal(err)
		}
		for _, instruction := range image.Instructions {
			if instruction.Opcode == semanticabi.OpMakeIterator {
				found++
			}
		}
	}
	if found == 0 {
		t.Fatal("program has no frozen iterator literal")
	}
}
