package semanticruntime

import (
	"math"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestLiveFloatIntegerCastTruncatesAndRangeChecks(t *testing.T) {
	executor := rangeTestExecutor(t)
	value, err := executor.cast(floatValue(3.7), "i32")
	if err != nil {
		t.Fatal(err)
	}
	if value.tag() != semanticabi.TagKindInteger || value.payload() != 3 {
		t.Fatalf("3.7 as i32 = %+v", value)
	}
	if _, err := executor.cast(floatValue(math.Inf(1)), "i32"); err == nil {
		t.Fatal("non-finite float cast succeeded")
	}
	if _, err := executor.cast(floatValue(1e40), "i32"); err == nil {
		t.Fatal("out-of-range float cast succeeded")
	}
}

func TestLiveRaiseWrapsPrimitiveMessageAsError(t *testing.T) {
	executor := rangeTestExecutor(t)
	message, err := executor.newString("zero")
	if err != nil {
		t.Fatal(err)
	}
	raised, err := executor.wrapRaisedValue(executionCell(message))
	if err != nil {
		t.Fatal(err)
	}
	if raised.tag() != semanticabi.TagKindError {
		t.Fatalf("raised tag = %d", raised.tag())
	}
	got, err := executor.getMember(raised, "message")
	if err != nil {
		t.Fatal(err)
	}
	text, err := executor.stringValue(got)
	if err != nil {
		t.Fatal(err)
	}
	if text != "zero" {
		t.Fatalf("raised message = %q", text)
	}
}

func TestLiveStringEqualityUsesContents(t *testing.T) {
	executor := rangeTestExecutor(t)
	leftCell, err := executor.newString("")
	if err != nil {
		t.Fatal(err)
	}
	rightCell, err := executor.newString("")
	if err != nil {
		t.Fatal(err)
	}
	if leftCell.Payload == rightCell.Payload {
		t.Fatal("test strings unexpectedly share identity")
	}
	equal, err := executor.binary(
		"==",
		"bool",
		executionCell(leftCell),
		executionCell(rightCell),
	)
	if err != nil {
		t.Fatal(err)
	}
	if equal.tag() != semanticabi.TagKindBool || equal.payload() == 0 {
		t.Fatalf("equal strings compared false: %+v", equal)
	}
}

func TestLiveRangeMaterializationStopsAtIntegerLimitsWithoutWrapping(
	t *testing.T,
) {
	tests := []struct {
		name      string
		start     executionValue
		end       executionValue
		inclusive bool
		want      int
	}{
		{"i8-max", integerValue(1, 126), integerValue(1, 127), true, 2},
		{"i8-min-descending", integerValue(1, 129), integerValue(1, 128), true, 2},
		{"u8-max", integerValue(6, 254), integerValue(6, 255), true, 2},
		{"equal-exclusive", integerValue(3, 7), integerValue(3, 7), false, 0},
	}
	for _, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			executor := rangeTestExecutor(t)
			value, err := executor.materializeRange(
				[]executionValue{current.start, current.end},
				current.inclusive,
			)
			if err != nil {
				t.Fatal(err)
			}
			array, err := executor.arrayObject([]executionValue{value}, 1)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(array.object.Fields[0].Cells); got != current.want {
				t.Fatalf("range length = %d, want %d", got, current.want)
			}
		})
	}
}

func TestLiveWideRangeMaterializationStopsBeforeOverflow(t *testing.T) {
	tests := []struct {
		name string
		aux  uint32
		end  uint128
	}{
		{"i128-max", 5, uint128{high: 0x7fffffffffffffff, low: ^uint64(0)}},
		{"u128-max", 10, uint128{high: ^uint64(0), low: ^uint64(0)}},
	}
	for _, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			executor := rangeTestExecutor(t)
			startBits := current.end
			startBits.low--
			start, err := executor.newWideInteger(current.aux, startBits)
			if err != nil {
				t.Fatal(err)
			}
			end, err := executor.newWideInteger(current.aux, current.end)
			if err != nil {
				t.Fatal(err)
			}
			value, err := executor.materializeRange(
				[]executionValue{start, end},
				true,
			)
			if err != nil {
				t.Fatal(err)
			}
			array, err := executor.arrayObject([]executionValue{value}, 1)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(array.object.Fields[0].Cells); got != 2 {
				t.Fatalf("wide range length = %d, want 2", got)
			}
		})
	}
}

func rangeTestExecutor(t *testing.T) *Executor {
	t.Helper()
	program := &semanticabi.ProgramImage{
		Header:  semanticabi.CurrentProgramHeader(1_930),
		Strings: []string{"range_test", "main", "void"},
		Types:   []semanticabi.TypeRecord{{Name: 2}},
		Sources: []semanticabi.ProgramSource{{File: 0}},
		Functions: []semanticabi.ProgramFunction{{
			Package: 0, Name: 1, QualifiedName: 1, Source: 0,
			ReturnType: 0, Flags: semanticabi.ProgramFunctionFlowValidated |
				semanticabi.ProgramFunctionReachable,
		}},
	}
	instance := &Instance{programImage: program, heap: NewHeap()}
	return &Executor{instance: instance, program: program}
}
