package semanticruntime_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticruntime"
)

const programArgumentSnapshotVersion = 1

type programArgumentSnapshotModel struct {
	version   uint8
	arguments []string
	digest    [32]byte
}

type programArgumentSnapshotEncoding struct {
	Version   uint8    `json:"version"`
	Arguments [][]byte `json:"arguments"`
}

type attachedProgramArgumentSnapshot struct {
	heap    *semanticruntime.Heap
	root    semanticruntime.RootID
	strings []semanticabi.Cell
	digest  [32]byte
	closed  bool
}

type programArgumentSelectionPhase uint8

const (
	programArgumentSelectionPending programArgumentSelectionPhase = iota
	programArgumentSelectionRejected
	programArgumentSelectionSelected
	programArgumentSelectionStarted
)

type programArgumentSelectionModel struct {
	phase programArgumentSelectionPhase
}

func TestProgramArgumentSnapshotModelEncodingAndInputCopyAreDeterministic(t *testing.T) {
	raw := []string{"--short", "two words", "βeta", "", string([]byte{0xff, 0xfe})}
	snapshot := newProgramArgumentSnapshotModel(raw)
	raw[0] = "mutated"
	if snapshot.arguments[0] != "--short" {
		t.Fatalf("snapshot retained caller slice mutation: %q", snapshot.arguments)
	}
	encoded, err := encodeProgramArgumentSnapshotModel(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	for run := 0; run < 3; run++ {
		again, encodeErr := encodeProgramArgumentSnapshotModel(snapshot)
		if encodeErr != nil || !bytes.Equal(encoded, again) {
			t.Fatalf("encoding run %d changed: %v", run+1, encodeErr)
		}
	}
	digest := sha256.Sum256(encoded)
	t.Logf(
		"version=%d arguments=%d encoded_bytes=%d sha256=%s",
		snapshot.version,
		len(snapshot.arguments),
		len(encoded),
		hex.EncodeToString(digest[:]),
	)

	corruptVersion := *snapshot
	corruptVersion.version++
	if err := corruptVersion.validate(); err == nil {
		t.Fatal("accepted corrupt snapshot version")
	}
	corruptArgument := *snapshot
	corruptArgument.arguments = append([]string(nil), snapshot.arguments...)
	corruptArgument.arguments[1] = "changed"
	if err := corruptArgument.validate(); err == nil {
		t.Fatal("accepted argument mutation after snapshot freeze")
	}
}

func TestProgramArgumentSnapshotModelBuildsFreshArraysFromRootedImmutableStrings(t *testing.T) {
	heap := semanticruntime.NewHeap()
	snapshot := newProgramArgumentSnapshotModel([]string{
		"--short",
		"two words",
		"βeta",
		"",
		string([]byte{0xff, 0xfe}),
	})
	attached, err := attachProgramArgumentSnapshotModel(heap, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if got := heap.Stats().LiveObjects; got != len(snapshot.arguments) {
		t.Fatalf("live string templates=%d want %d", got, len(snapshot.arguments))
	}
	collection, err := heap.Collect()
	if err != nil || collection.Reachable != len(snapshot.arguments) || collection.Collected != 0 {
		t.Fatalf("rooted template collection=%+v err=%v", collection, err)
	}

	first, err := attached.call()
	if err != nil {
		t.Fatal(err)
	}
	second, err := attached.call()
	if err != nil {
		t.Fatal(err)
	}
	if first.Payload == second.Payload {
		t.Fatalf("repeated os.args calls reused mutable Array identity %d", first.Payload)
	}
	firstRoot, err := heap.Roots().Open(semanticruntime.RootFrames, first)
	if err != nil {
		t.Fatal(err)
	}
	secondRoot, err := heap.Roots().Open(semanticruntime.RootFrames, second)
	if err != nil {
		t.Fatal(err)
	}
	assertProgramArgumentArray(t, heap, first, snapshot.arguments)
	assertProgramArgumentArray(t, heap, second, snapshot.arguments)
	assertProgramArgumentStringIdentityShared(t, heap, first, second)

	firstID := semanticabi.ObjectID(first.Payload)
	firstObject, err := heap.Resolve(firstID)
	if err != nil {
		t.Fatal(err)
	}
	firstObject.Fields[0].Cells = firstObject.Fields[0].Cells[:1]
	firstObject.Fields[2].Scalar++
	if err := heap.Mutate(firstID, firstObject.Fields); err != nil {
		t.Fatal(err)
	}
	assertProgramArgumentArray(t, heap, first, snapshot.arguments[:1])
	assertProgramArgumentArray(t, heap, second, snapshot.arguments)

	if err := attached.close(); err != nil {
		t.Fatal(err)
	}
	collection, err = heap.Collect()
	if err != nil || collection.Reachable != len(snapshot.arguments)+2 || collection.Collected != 0 {
		t.Fatalf("frame-owned collection=%+v err=%v", collection, err)
	}
	if err := heap.Roots().Close(firstRoot); err != nil {
		t.Fatal(err)
	}
	collection, err = heap.Collect()
	if err != nil || collection.Reachable != len(snapshot.arguments)+1 || collection.Collected != 1 {
		t.Fatalf("single-array collection=%+v err=%v", collection, err)
	}
	if err := heap.Roots().Close(secondRoot); err != nil {
		t.Fatal(err)
	}
	collection, err = heap.Collect()
	if err != nil || collection.Reachable != 0 ||
		collection.Collected != len(snapshot.arguments)+1 || heap.Stats().LiveObjects != 0 {
		t.Fatalf("final collection=%+v stats=%+v err=%v", collection, heap.Stats(), err)
	}
}

func TestProgramArgumentSnapshotModelHandlesEmptyAndMalformedState(t *testing.T) {
	heap := semanticruntime.NewHeap()
	empty := newProgramArgumentSnapshotModel(nil)
	attached, err := attachProgramArgumentSnapshotModel(heap, empty)
	if err != nil {
		t.Fatal(err)
	}
	array, err := attached.call()
	if err != nil {
		t.Fatal(err)
	}
	frame, err := heap.Roots().Open(semanticruntime.RootFrames, array)
	if err != nil {
		t.Fatal(err)
	}
	assertProgramArgumentArray(t, heap, array, nil)
	if err := attached.close(); err != nil {
		t.Fatal(err)
	}
	if _, err := attached.call(); err == nil {
		t.Fatal("closed snapshot produced an Array")
	}
	if err := attached.close(); err == nil {
		t.Fatal("snapshot root closed twice")
	}
	if err := heap.Roots().Close(frame); err != nil {
		t.Fatal(err)
	}
	collection, err := heap.Collect()
	if err != nil || collection.Collected != 1 || heap.Stats().LiveObjects != 0 {
		t.Fatalf("empty snapshot cleanup=%+v stats=%+v err=%v", collection, heap.Stats(), err)
	}

	if _, err := attachProgramArgumentSnapshotModel(nil, empty); err == nil {
		t.Fatal("accepted nil semantic heap")
	}
	if _, err := attachProgramArgumentSnapshotModel(semanticruntime.NewHeap(), nil); err == nil {
		t.Fatal("accepted nil argument snapshot")
	}
	badVersion := *empty
	badVersion.version = 0
	if _, err := attachProgramArgumentSnapshotModel(semanticruntime.NewHeap(), &badVersion); err == nil {
		t.Fatal("accepted invalid snapshot version")
	}

	malformedHeap := semanticruntime.NewHeap()
	malformedArray, err := allocateProgramArgumentArray(
		malformedHeap,
		[]semanticabi.Cell{{Tag: semanticabi.TagKindBool, Payload: 1}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := readProgramArgumentArray(malformedHeap, malformedArray); err == nil {
		t.Fatal("accepted non-String argument element")
	}
	if _, err := readProgramArgumentArray(malformedHeap, semanticabi.Cell{Tag: semanticabi.TagKindBool}); err == nil {
		t.Fatal("accepted non-Array argument result")
	}
}

func TestProgramArgumentSnapshotSelectionModelIsPreStartAndNeverFallsBackAfterStart(t *testing.T) {
	empty := newProgramArgumentSnapshotModel(nil)
	explicit := newProgramArgumentSnapshotModel([]string{"--short"})
	tests := []struct {
		name          string
		snapshot      *programArgumentSnapshotModel
		skipTypecheck bool
		executorReady bool
		wantSelected  bool
	}{
		{name: "empty arguments", snapshot: empty, executorReady: true, wantSelected: true},
		{name: "explicit arguments", snapshot: explicit, executorReady: true, wantSelected: true},
		{name: "missing snapshot", executorReady: true},
		{name: "skip typecheck", snapshot: explicit, skipTypecheck: true, executorReady: true},
		{name: "executor rejection", snapshot: explicit},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			selection := &programArgumentSelectionModel{}
			err := selection.prepare(test.snapshot, test.skipTypecheck, test.executorReady)
			if (err == nil) != test.wantSelected {
				t.Fatalf("prepare err=%v wantSelected=%t", err, test.wantSelected)
			}
			if !test.wantSelected {
				if selection.disposition(fmt.Errorf("preflight")) != "fresh-legacy-before-start" {
					t.Fatalf("rejection disposition=%q", selection.disposition(fmt.Errorf("preflight")))
				}
				return
			}
			if err := selection.start(); err != nil {
				t.Fatal(err)
			}
			if got := selection.disposition(fmt.Errorf("program failure")); got != "program-error-no-fallback" {
				t.Fatalf("started disposition=%q", got)
			}
		})
	}
}

func newProgramArgumentSnapshotModel(arguments []string) *programArgumentSnapshotModel {
	copy := append([]string(nil), arguments...)
	return &programArgumentSnapshotModel{
		version:   programArgumentSnapshotVersion,
		arguments: copy,
		digest:    digestProgramArguments(copy),
	}
}

func (snapshot *programArgumentSnapshotModel) validate() error {
	if snapshot == nil {
		return fmt.Errorf("argument snapshot is nil")
	}
	if snapshot.version != programArgumentSnapshotVersion {
		return fmt.Errorf("argument snapshot version %d is invalid", snapshot.version)
	}
	if digestProgramArguments(snapshot.arguments) != snapshot.digest {
		return fmt.Errorf("argument snapshot digest mismatch")
	}
	return nil
}

func digestProgramArguments(arguments []string) [32]byte {
	hash := sha256.New()
	var length [8]byte
	for _, argument := range arguments {
		binary.LittleEndian.PutUint64(length[:], uint64(len(argument)))
		_, _ = hash.Write(length[:])
		_, _ = hash.Write([]byte(argument))
	}
	var result [32]byte
	copy(result[:], hash.Sum(nil))
	return result
}

func encodeProgramArgumentSnapshotModel(snapshot *programArgumentSnapshotModel) ([]byte, error) {
	if err := snapshot.validate(); err != nil {
		return nil, err
	}
	arguments := make([][]byte, len(snapshot.arguments))
	for index, argument := range snapshot.arguments {
		arguments[index] = append([]byte(nil), []byte(argument)...)
	}
	return json.Marshal(programArgumentSnapshotEncoding{
		Version: snapshot.version, Arguments: arguments,
	})
}

func attachProgramArgumentSnapshotModel(
	heap *semanticruntime.Heap,
	snapshot *programArgumentSnapshotModel,
) (*attachedProgramArgumentSnapshot, error) {
	if heap == nil {
		return nil, fmt.Errorf("semantic heap is nil")
	}
	if err := snapshot.validate(); err != nil {
		return nil, err
	}
	root, err := heap.Roots().Open(semanticruntime.RootPinned)
	if err != nil {
		return nil, err
	}
	attached := &attachedProgramArgumentSnapshot{
		heap: heap, root: root, digest: snapshot.digest,
		strings: make([]semanticabi.Cell, 0, len(snapshot.arguments)),
	}
	for _, argument := range snapshot.arguments {
		cell, allocationErr := allocateProgramArgumentString(heap, argument)
		if allocationErr != nil {
			_ = heap.Roots().Close(root)
			return nil, allocationErr
		}
		attached.strings = append(attached.strings, cell)
		if replaceErr := heap.Roots().Replace(root, attached.strings...); replaceErr != nil {
			_ = heap.Roots().Close(root)
			return nil, replaceErr
		}
	}
	return attached, nil
}

func (attached *attachedProgramArgumentSnapshot) call() (semanticabi.Cell, error) {
	if attached == nil || attached.heap == nil || attached.closed {
		return semanticabi.Cell{}, fmt.Errorf("argument snapshot is not attached")
	}
	return allocateProgramArgumentArray(attached.heap, attached.strings)
}

func (attached *attachedProgramArgumentSnapshot) close() error {
	if attached == nil || attached.heap == nil || attached.closed {
		return fmt.Errorf("argument snapshot is not attached")
	}
	if err := attached.heap.Roots().Close(attached.root); err != nil {
		return err
	}
	attached.closed = true
	attached.strings = nil
	return nil
}

func allocateProgramArgumentString(
	heap *semanticruntime.Heap,
	value string,
) (semanticabi.Cell, error) {
	fields, err := semanticruntime.NewFields(semanticabi.LayoutString)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if err := semanticruntime.SetBytes(
		semanticabi.LayoutString,
		fields,
		"utf8",
		[]byte(value),
	); err != nil {
		return semanticabi.Cell{}, err
	}
	id, err := heap.AllocateLayout(semanticabi.LayoutString, fields)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return heap.Cell(semanticabi.TagKindString, id)
}

func allocateProgramArgumentArray(
	heap *semanticruntime.Heap,
	elements []semanticabi.Cell,
) (semanticabi.Cell, error) {
	fields, err := semanticruntime.NewFields(semanticabi.LayoutArray)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if err := semanticruntime.SetCells(
		semanticabi.LayoutArray,
		fields,
		"elements",
		elements...,
	); err != nil {
		return semanticabi.Cell{}, err
	}
	if err := semanticruntime.SetScalar(
		semanticabi.LayoutArray,
		fields,
		"element_type",
		0,
	); err != nil {
		return semanticabi.Cell{}, err
	}
	if err := semanticruntime.SetScalar(
		semanticabi.LayoutArray,
		fields,
		"revision",
		0,
	); err != nil {
		return semanticabi.Cell{}, err
	}
	id, err := heap.AllocateLayout(semanticabi.LayoutArray, fields)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return heap.Cell(semanticabi.TagKindArray, id)
}

func readProgramArgumentArray(
	heap *semanticruntime.Heap,
	array semanticabi.Cell,
) ([]string, error) {
	if array.Tag != semanticabi.TagKindArray {
		return nil, fmt.Errorf("program arguments have tag %d, want Array", array.Tag)
	}
	object, err := heap.Resolve(semanticabi.ObjectID(array.Payload))
	if err != nil {
		return nil, err
	}
	if object.LayoutID != semanticabi.LayoutArray {
		return nil, fmt.Errorf("program arguments have layout %d, want Array", object.LayoutID)
	}
	result := make([]string, len(object.Fields[0].Cells))
	for index, element := range object.Fields[0].Cells {
		if element.Tag != semanticabi.TagKindString {
			return nil, fmt.Errorf("program argument %d has tag %d, want String", index, element.Tag)
		}
		value, resolveErr := heap.Resolve(semanticabi.ObjectID(element.Payload))
		if resolveErr != nil {
			return nil, resolveErr
		}
		if value.LayoutID != semanticabi.LayoutString {
			return nil, fmt.Errorf("program argument %d has layout %d, want String", index, value.LayoutID)
		}
		result[index] = string(value.Fields[0].Bytes)
	}
	return result, nil
}

func assertProgramArgumentArray(
	t *testing.T,
	heap *semanticruntime.Heap,
	array semanticabi.Cell,
	want []string,
) {
	t.Helper()
	got, err := readProgramArgumentArray(heap, array)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("arguments=%q want %q", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("argument[%d]=%q want %q", index, got[index], want[index])
		}
	}
}

func assertProgramArgumentStringIdentityShared(
	t *testing.T,
	heap *semanticruntime.Heap,
	first,
	second semanticabi.Cell,
) {
	t.Helper()
	firstObject, err := heap.Resolve(semanticabi.ObjectID(first.Payload))
	if err != nil {
		t.Fatal(err)
	}
	secondObject, err := heap.Resolve(semanticabi.ObjectID(second.Payload))
	if err != nil {
		t.Fatal(err)
	}
	if len(firstObject.Fields[0].Cells) != len(secondObject.Fields[0].Cells) {
		t.Fatal("argument Arrays differ in length")
	}
	for index := range firstObject.Fields[0].Cells {
		if firstObject.Fields[0].Cells[index] != secondObject.Fields[0].Cells[index] {
			t.Fatalf("String identity %d was not shared", index)
		}
	}
}

func (selection *programArgumentSelectionModel) prepare(
	snapshot *programArgumentSnapshotModel,
	skipTypecheck,
	executorReady bool,
) error {
	if selection.phase != programArgumentSelectionPending {
		return fmt.Errorf("semantic selection already decided")
	}
	if skipTypecheck {
		selection.phase = programArgumentSelectionRejected
		return fmt.Errorf("skip typecheck rejects semantic selection")
	}
	if err := snapshot.validate(); err != nil {
		selection.phase = programArgumentSelectionRejected
		return err
	}
	if !executorReady {
		selection.phase = programArgumentSelectionRejected
		return fmt.Errorf("executor rejected before start")
	}
	selection.phase = programArgumentSelectionSelected
	return nil
}

func (selection *programArgumentSelectionModel) start() error {
	if selection.phase != programArgumentSelectionSelected {
		return fmt.Errorf("semantic program was not selected")
	}
	selection.phase = programArgumentSelectionStarted
	return nil
}

func (selection *programArgumentSelectionModel) disposition(_ error) string {
	if selection.phase == programArgumentSelectionStarted {
		return "program-error-no-fallback"
	}
	return "fresh-legacy-before-start"
}
