package semanticruntime

import (
	"reflect"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestLiveProgramArgumentsOwnImmutableStringsAndFreshArrays(t *testing.T) {
	raw := []string{"--short", "two words", "βeta", ""}
	snapshot := NewProgramArguments(raw)
	raw[0] = "mutated"

	program := loadStaticAssociationProgram(t, "concurrent_audio_voices", 14_100)
	instance, err := NewInstanceForProgram(program, FeatureSupport(), snapshot)
	if err != nil {
		t.Fatal(err)
	}
	executor, err := NewExecutor(instance, HostServices{})
	if err != nil {
		t.Fatal(err)
	}
	first, err := executor.builtin("__able_os_args", nil, "Array String")
	if err != nil {
		t.Fatal(err)
	}
	second, err := executor.builtin("__able_os_args", nil, "Array String")
	if err != nil {
		t.Fatal(err)
	}
	if first.payload() == second.payload() {
		t.Fatalf("repeated reads reused mutable Array identity %d", first.payload())
	}
	want := []string{"--short", "two words", "βeta", ""}
	if got := liveProgramArgumentValues(t, instance.Heap(), first); !reflect.DeepEqual(got, want) {
		t.Fatalf("first arguments = %q, want %q", got, want)
	}
	if got := liveProgramArgumentValues(t, instance.Heap(), second); !reflect.DeepEqual(got, want) {
		t.Fatalf("second arguments = %q, want %q", got, want)
	}
	firstObject, err := instance.Heap().Resolve(semanticabi.ObjectID(first.payload()))
	if err != nil {
		t.Fatal(err)
	}
	firstObject.Fields[0].Cells = firstObject.Fields[0].Cells[:1]
	firstObject.Fields[2].Scalar++
	if err := instance.Heap().Mutate(semanticabi.ObjectID(first.payload()), firstObject.Fields); err != nil {
		t.Fatal(err)
	}
	if got := liveProgramArgumentValues(t, instance.Heap(), second); !reflect.DeepEqual(got, want) {
		t.Fatalf("mutation leaked into second read: %q", got)
	}
	if err := executor.Close(); err != nil {
		t.Fatal(err)
	}
	collection, err := instance.Heap().Collect()
	if err != nil || collection.Reachable != 0 || instance.Heap().Stats().LiveObjects != 0 {
		t.Fatalf("cleanup = %+v stats=%+v err=%v", collection, instance.Heap().Stats(), err)
	}
}

func TestLiveProgramArgumentsRejectMissingMutatedAndInvalidLifecycle(t *testing.T) {
	program := loadStaticAssociationProgram(t, "concurrent_audio_voices", 14_101)
	if _, err := NewInstanceForProgram(program, FeatureSupport(), nil); err == nil {
		t.Fatal("accepted a missing argument snapshot")
	}
	mutated := NewProgramArguments([]string{"before"})
	mutated.values[0] = "after"
	if _, err := NewInstanceForProgram(program, FeatureSupport(), mutated); err == nil {
		t.Fatal("accepted a mutated argument snapshot")
	}
	wrongVersion := NewProgramArguments(nil)
	wrongVersion.version++
	if _, err := NewInstanceForProgram(program, FeatureSupport(), wrongVersion); err == nil {
		t.Fatal("accepted an invalid argument snapshot version")
	}

	instance, err := NewInstanceForProgram(
		program, FeatureSupport(), NewProgramArguments([]string{"value"}),
	)
	if err != nil {
		t.Fatal(err)
	}
	executor, err := NewExecutor(instance, HostServices{})
	if err != nil {
		t.Fatal(err)
	}
	bad, _ := semanticabi.ImmediateCell(semanticabi.TagKindBool, 0, 1)
	executor.programArguments.strings[0] = bad
	if err := instance.Roots().Replace(executor.programArguments.root, bad); err != nil {
		t.Fatal(err)
	}
	if _, err := executor.builtin("__able_os_args", nil, "Array String"); err == nil ||
		!strings.Contains(err.Error(), "rooted String") {
		t.Fatalf("wrong-tag result = %v", err)
	}
	array, err := executor.newArrayFrom(nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	wrongLayout := semanticabi.Cell{Tag: semanticabi.TagKindString, Payload: array.payload()}
	executor.programArguments.strings[0] = wrongLayout
	if err := instance.Roots().Replace(executor.programArguments.root, wrongLayout); err != nil {
		t.Fatal(err)
	}
	if _, err := executor.builtin("__able_os_args", nil, "Array String"); err == nil ||
		!strings.Contains(err.Error(), "want String") {
		t.Fatalf("wrong-layout result = %v", err)
	}
	if err := executor.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := executor.builtin("__able_os_args", nil, "Array String"); err == nil {
		t.Fatal("closed argument owner produced an Array")
	}
}

func TestLiveProgramArgumentsEmptyInstancesAreIsolated(t *testing.T) {
	program := loadStaticAssociationProgram(t, "concurrent_audio_voices", 14_102)
	for run := 0; run < 3; run++ {
		instance, err := NewInstanceForProgram(
			program, FeatureSupport(), NewProgramArguments(nil),
		)
		if err != nil {
			t.Fatal(err)
		}
		executor, err := NewExecutor(instance, HostServices{})
		if err != nil {
			t.Fatal(err)
		}
		array, err := executor.builtin("__able_os_args", nil, "Array String")
		if err != nil {
			t.Fatal(err)
		}
		if got := liveProgramArgumentValues(t, instance.Heap(), array); len(got) != 0 {
			t.Fatalf("run %d empty arguments = %q", run+1, got)
		}
		if err := executor.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := instance.Heap().Collect(); err != nil {
			t.Fatal(err)
		}
		if stats := instance.Heap().Stats(); stats.LiveObjects != 0 || stats.LiveHosts != 0 {
			t.Fatalf("run %d retained state: %+v", run+1, stats)
		}
	}
}

func liveProgramArgumentValues(t *testing.T, heap *Heap, array executionValue) []string {
	t.Helper()
	if array.tag() != semanticabi.TagKindArray {
		t.Fatalf("argument result tag = %d, want Array", array.tag())
	}
	object, err := heap.Resolve(semanticabi.ObjectID(array.payload()))
	if err != nil {
		t.Fatal(err)
	}
	if object.LayoutID != semanticabi.LayoutArray {
		t.Fatalf("argument result layout = %d, want Array", object.LayoutID)
	}
	result := make([]string, len(object.Fields[0].Cells))
	for index, cell := range object.Fields[0].Cells {
		if cell.Tag != semanticabi.TagKindString {
			t.Fatalf("argument %d tag = %d, want String", index, cell.Tag)
		}
		value, err := heap.Resolve(semanticabi.ObjectID(cell.Payload))
		if err != nil {
			t.Fatal(err)
		}
		if value.LayoutID != semanticabi.LayoutString {
			t.Fatalf("argument %d layout = %d, want String", index, value.LayoutID)
		}
		result[index] = string(value.Fields[0].Bytes)
	}
	return result
}
