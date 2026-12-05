package semanticruntime

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

// The iterator-literal model is deliberately test-only and production-neutral.
// It proves that generator continuations fit the retained program-image and
// shared-heap ownership contracts before a live opcode is authorized.
type iteratorModelTypeKind uint8

const (
	iteratorModelTypePrimitive iteratorModelTypeKind = iota + 1
	iteratorModelTypeArray
)

type iteratorModelOpcode uint8

const (
	iteratorModelLoadConst iteratorModelOpcode = iota + 1
	iteratorModelLoadCapture
	iteratorModelAddConst
	iteratorModelLessConst
	iteratorModelEqualConst
	iteratorModelBranch
	iteratorModelJump
	iteratorModelYield
	iteratorModelStop
	iteratorModelReturn
	iteratorModelReenter
	iteratorModelRaise
)

type iteratorModelCaptureKind uint8

const (
	iteratorModelCaptureCell iteratorModelCaptureKind = iota + 1
	iteratorModelCaptureBinding
)

const (
	iteratorModelSiteFlagDynamic uint32 = 1 << iota
)

const (
	iteratorModelTypeI32 uint32 = iota + 1001
	iteratorModelTypeArrayI32
)

const (
	iteratorModelConstZero uint32 = iota + 2001
	iteratorModelConstOne
	iteratorModelConstTwo
	iteratorModelConstThree
	iteratorModelConstFour
	iteratorModelConstFive
	iteratorModelConstNine
	iteratorModelConstTen
)

const (
	iteratorModelGeneratorSequence uint32 = iota + 3001
	iteratorModelGeneratorLoop
	iteratorModelGeneratorArrayCapture
	iteratorModelGeneratorReentrant
	iteratorModelGeneratorRaise
)

const (
	iteratorModelSiteSequence uint32 = iota + 4001
	iteratorModelSiteLoop
	iteratorModelSiteArrayCapture
	iteratorModelSiteReentrant
	iteratorModelSiteRaise
	iteratorModelSiteDynamic
)

type iteratorModelType struct {
	ID      uint32
	Kind    iteratorModelTypeKind
	Element uint32
}

type iteratorModelConstant struct {
	ID      uint32
	Type    uint32
	Tag     uint32
	Aux     uint32
	Payload uint64
}

type iteratorModelInstruction struct {
	Opcode iteratorModelOpcode
	A      uint32
	B      uint32
	C      uint32
}

type iteratorModelCapture struct {
	Kind       iteratorModelCaptureKind
	SourceSlot uint32
}

type iteratorModelCleanup struct {
	Capture uint32
	Amount  uint32
}

type iteratorModelGenerator struct {
	ID               uint32
	ElementType      uint32
	InstructionStart uint32
	InstructionCount uint32
	LocalCount       uint32
	CaptureStart     uint32
	CaptureCount     uint32
	CleanupStart     uint32
	CleanupCount     uint32
	Flags            uint32
}

type iteratorModelSite struct {
	ID        uint32
	Generator uint32
	Flags     uint32
}

type iteratorModelProgram struct {
	Types        []iteratorModelType
	Constants    []iteratorModelConstant
	Instructions []iteratorModelInstruction
	Captures     []iteratorModelCapture
	Cleanups     []iteratorModelCleanup
	Generators   []iteratorModelGenerator
	Sites        []iteratorModelSite
}

type iteratorModelPreflight struct {
	StaticSites  uint32
	DynamicSites uint32
	Executable   uint32
}

type iteratorModelStatus uint32

const (
	iteratorModelNew iteratorModelStatus = iota
	iteratorModelRunning
	iteratorModelSuspended
	iteratorModelDone
	iteratorModelFailed
	iteratorModelClosed
)

type iteratorModelExecutor struct {
	heap              *Heap
	program           iteratorModelProgram
	sourceCells       map[uint32]semanticabi.Cell
	sourceReferences  map[uint32]semanticabi.ObjectID
	sourceRoot        uint64
	evaluations       map[uint32]uint32
	trace             []uint32
	ordinaryCrossings uint64
}

func TestIteratorLiteralModelUsesFrozenContinuationAndOneSemanticOwner(
	t *testing.T,
) {
	program := iteratorLiteralFeasibilityProgram()
	encoded, err := encodeIteratorModel(program)
	if err != nil {
		t.Fatal(err)
	}
	again, err := encodeIteratorModel(iteratorLiteralFeasibilityProgram())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, again) {
		t.Fatal("iterator model encoding is not deterministic")
	}
	decoded, err := decodeIteratorModel(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, program) {
		t.Fatalf("decoded iterator model differs:\n got %#v\nwant %#v", decoded, program)
	}
	assertIteratorModelFieldKinds(t)

	preflight, err := preflightIteratorModel(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (iteratorModelPreflight{StaticSites: 5, DynamicSites: 1}) {
		t.Fatalf("preflight = %+v", preflight)
	}
	static := decoded
	static.Sites = append([]iteratorModelSite(nil), decoded.Sites[:5]...)
	preflight, err = preflightIteratorModel(static)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (iteratorModelPreflight{StaticSites: 5, Executable: 1}) {
		t.Fatalf("static preflight = %+v", preflight)
	}

	t.Run("lazy_sequence_stop_and_repeated_exhaustion", func(t *testing.T) {
		executor := newIteratorModelExecutor(t, static)
		iterator := executor.mustCreate(t, iteratorModelSiteSequence)
		root := executor.heap.OpenRootFrame(iterator)
		if len(executor.trace) != 0 {
			t.Fatalf("iterator creation executed body: %v", executor.trace)
		}
		assertIteratorModelNextInteger(t, executor, iterator, 1)
		assertIteratorModelNextInteger(t, executor, iterator, 2)
		assertIteratorModelEnd(t, executor, iterator)
		assertIteratorModelEnd(t, executor, iterator)
		if got := executor.mustSourceBinding(t, 2); got != 10 {
			t.Fatalf("stop cleanup count = %d, want 10", got)
		}
		if strings.Contains(fmt.Sprint(executor.trace), "5 6") {
			t.Fatalf("stop executed unreachable yield: %v", executor.trace)
		}
		executor.finish(t, root)
	})

	t.Run("loop_continue_break_and_post_loop_resume", func(t *testing.T) {
		executor := newIteratorModelExecutor(t, static)
		iterator := executor.mustCreate(t, iteratorModelSiteLoop)
		root := executor.heap.OpenRootFrame(iterator)
		for _, want := range []uint64{1, 3, 9} {
			assertIteratorModelNextInteger(t, executor, iterator, want)
		}
		assertIteratorModelEnd(t, executor, iterator)
		if len(executor.trace) < 12 {
			t.Fatalf("loop did not preserve nested branch continuation: %v", executor.trace)
		}
		executor.finish(t, root)
	})

	t.Run("captured_array_identity_close_and_idempotent_cleanup", func(t *testing.T) {
		executor := newIteratorModelExecutor(t, static)
		iterator := executor.mustCreate(t, iteratorModelSiteArrayCapture)
		root := executor.heap.OpenRootFrame(iterator)
		value, done, err := executor.next(iterator)
		if err != nil || done || value != executor.sourceCells[1] {
			t.Fatalf("captured Array next = (%+v,%t,%v), want identity %+v", value, done, err, executor.sourceCells[1])
		}
		if err := executor.close(iterator); err != nil {
			t.Fatal(err)
		}
		if err := executor.close(iterator); err != nil {
			t.Fatal(err)
		}
		assertIteratorModelEnd(t, executor, iterator)
		if got := executor.mustSourceBinding(t, 2); got != 10 {
			t.Fatalf("idempotent close cleanup count = %d, want 10", got)
		}
		if roots := executor.heap.EnumerateRoots(); len(roots) != 2 {
			t.Fatalf("iterator roots = %#v", roots)
		}
		collection, err := executor.heap.Collect()
		if err != nil || collection.Reachable < 5 {
			t.Fatalf("captured graph collection = %+v: %v", collection, err)
		}
		executor.finish(t, root)
	})

	t.Run("reentrancy_fails_while_running_and_runs_cleanup", func(t *testing.T) {
		executor := newIteratorModelExecutor(t, static)
		iterator := executor.mustCreate(t, iteratorModelSiteReentrant)
		root := executor.heap.OpenRootFrame(iterator)
		_, done, err := executor.next(iterator)
		if err == nil || !done || !strings.Contains(err.Error(), "iterator.next re-entered while suspended at yield") {
			t.Fatalf("reentrant next = (done=%t, err=%v)", done, err)
		}
		if got := executor.mustSourceBinding(t, 2); got != 10 {
			t.Fatalf("reentrant cleanup count = %d, want 10", got)
		}
		executor.finish(t, root)
	})

	t.Run("raise_propagates_and_runs_cleanup_once", func(t *testing.T) {
		executor := newIteratorModelExecutor(t, static)
		iterator := executor.mustCreate(t, iteratorModelSiteRaise)
		root := executor.heap.OpenRootFrame(iterator)
		_, done, err := executor.next(iterator)
		if err == nil || !done || err.Error() != "iterator model: raised code 1" {
			t.Fatalf("raise next = (done=%t, err=%v)", done, err)
		}
		_, done, err = executor.next(iterator)
		if err == nil || !done || err.Error() != "iterator model: raised code 1" {
			t.Fatalf("sticky raise next = (done=%t, err=%v)", done, err)
		}
		if got := executor.mustSourceBinding(t, 2); got != 10 {
			t.Fatalf("raise cleanup count = %d, want 10", got)
		}
		executor.finish(t, root)
	})

	t.Run("dynamic_site_rejects_before_capture_or_allocation", func(t *testing.T) {
		executor := newIteratorModelExecutor(t, decoded)
		before := executor.heap.Stats()
		if _, err := executor.create(iteratorModelSiteDynamic); err == nil {
			t.Fatal("dynamic iterator site executed")
		}
		if executor.evaluations[iteratorModelSiteDynamic] != 0 || executor.heap.Stats() != before {
			t.Fatalf("dynamic rejection mutated state: evaluations=%v before=%+v after=%+v", executor.evaluations, before, executor.heap.Stats())
		}
		executor.finish(t, 0)
	})
}

func iteratorLiteralFeasibilityProgram() iteratorModelProgram {
	return iteratorModelProgram{
		Types: []iteratorModelType{
			{ID: iteratorModelTypeI32, Kind: iteratorModelTypePrimitive},
			{ID: iteratorModelTypeArrayI32, Kind: iteratorModelTypeArray, Element: iteratorModelTypeI32},
		},
		Constants: []iteratorModelConstant{
			{ID: iteratorModelConstZero, Type: iteratorModelTypeI32, Tag: semanticabi.TagKindInteger, Aux: 3},
			{ID: iteratorModelConstOne, Type: iteratorModelTypeI32, Tag: semanticabi.TagKindInteger, Aux: 3, Payload: 1},
			{ID: iteratorModelConstTwo, Type: iteratorModelTypeI32, Tag: semanticabi.TagKindInteger, Aux: 3, Payload: 2},
			{ID: iteratorModelConstThree, Type: iteratorModelTypeI32, Tag: semanticabi.TagKindInteger, Aux: 3, Payload: 3},
			{ID: iteratorModelConstFour, Type: iteratorModelTypeI32, Tag: semanticabi.TagKindInteger, Aux: 3, Payload: 4},
			{ID: iteratorModelConstFive, Type: iteratorModelTypeI32, Tag: semanticabi.TagKindInteger, Aux: 3, Payload: 5},
			{ID: iteratorModelConstNine, Type: iteratorModelTypeI32, Tag: semanticabi.TagKindInteger, Aux: 3, Payload: 9},
			{ID: iteratorModelConstTen, Type: iteratorModelTypeI32, Tag: semanticabi.TagKindInteger, Aux: 3, Payload: 10},
		},
		Instructions: []iteratorModelInstruction{
			{Opcode: iteratorModelLoadConst, A: 0, B: iteratorModelConstOne},
			{Opcode: iteratorModelYield, A: 0},
			{Opcode: iteratorModelLoadConst, A: 0, B: iteratorModelConstTwo},
			{Opcode: iteratorModelYield, A: 0},
			{Opcode: iteratorModelStop},
			{Opcode: iteratorModelLoadConst, A: 0, B: iteratorModelConstThree},
			{Opcode: iteratorModelYield, A: 0},
			{Opcode: iteratorModelReturn},
			{Opcode: iteratorModelLoadConst, A: 0, B: iteratorModelConstZero},
			{Opcode: iteratorModelLessConst, A: 1, B: 0, C: iteratorModelConstFive},
			{Opcode: iteratorModelBranch, A: 1, B: 11, C: 18},
			{Opcode: iteratorModelAddConst, A: 0, B: 0, C: iteratorModelConstOne},
			{Opcode: iteratorModelEqualConst, A: 1, B: 0, C: iteratorModelConstTwo},
			{Opcode: iteratorModelBranch, A: 1, B: 9, C: 14},
			{Opcode: iteratorModelEqualConst, A: 1, B: 0, C: iteratorModelConstFour},
			{Opcode: iteratorModelBranch, A: 1, B: 18, C: 16},
			{Opcode: iteratorModelYield, A: 0},
			{Opcode: iteratorModelJump, A: 9},
			{Opcode: iteratorModelLoadConst, A: 0, B: iteratorModelConstNine},
			{Opcode: iteratorModelYield, A: 0},
			{Opcode: iteratorModelReturn},
			{Opcode: iteratorModelLoadCapture, A: 0, B: 0},
			{Opcode: iteratorModelYield, A: 0},
			{Opcode: iteratorModelReturn},
			{Opcode: iteratorModelReenter},
			{Opcode: iteratorModelLoadConst, A: 0, B: iteratorModelConstOne},
			{Opcode: iteratorModelYield, A: 0},
			{Opcode: iteratorModelReturn},
			{Opcode: iteratorModelRaise, A: 1},
			{Opcode: iteratorModelReturn},
		},
		Captures: []iteratorModelCapture{
			{Kind: iteratorModelCaptureBinding, SourceSlot: 2},
			{Kind: iteratorModelCaptureCell, SourceSlot: 1},
			{Kind: iteratorModelCaptureBinding, SourceSlot: 2},
			{Kind: iteratorModelCaptureBinding, SourceSlot: 2},
			{Kind: iteratorModelCaptureBinding, SourceSlot: 2},
		},
		Cleanups: []iteratorModelCleanup{
			{Capture: 0, Amount: 10},
			{Capture: 1, Amount: 10},
			{Capture: 0, Amount: 10},
			{Capture: 0, Amount: 10},
		},
		Generators: []iteratorModelGenerator{
			{ID: iteratorModelGeneratorSequence, ElementType: iteratorModelTypeI32, InstructionCount: 8, LocalCount: 1, CaptureCount: 1, CleanupCount: 1},
			{ID: iteratorModelGeneratorLoop, ElementType: iteratorModelTypeI32, InstructionStart: 8, InstructionCount: 13, LocalCount: 2, CaptureStart: 1},
			{ID: iteratorModelGeneratorArrayCapture, ElementType: iteratorModelTypeArrayI32, InstructionStart: 21, InstructionCount: 3, LocalCount: 1, CaptureStart: 1, CaptureCount: 2, CleanupStart: 1, CleanupCount: 1},
			{ID: iteratorModelGeneratorReentrant, ElementType: iteratorModelTypeI32, InstructionStart: 24, InstructionCount: 4, LocalCount: 1, CaptureStart: 3, CaptureCount: 1, CleanupStart: 2, CleanupCount: 1},
			{ID: iteratorModelGeneratorRaise, ElementType: iteratorModelTypeI32, InstructionStart: 28, InstructionCount: 2, LocalCount: 1, CaptureStart: 4, CaptureCount: 1, CleanupStart: 3, CleanupCount: 1},
		},
		Sites: []iteratorModelSite{
			{ID: iteratorModelSiteSequence, Generator: iteratorModelGeneratorSequence},
			{ID: iteratorModelSiteLoop, Generator: iteratorModelGeneratorLoop},
			{ID: iteratorModelSiteArrayCapture, Generator: iteratorModelGeneratorArrayCapture},
			{ID: iteratorModelSiteReentrant, Generator: iteratorModelGeneratorReentrant},
			{ID: iteratorModelSiteRaise, Generator: iteratorModelGeneratorRaise},
			{ID: iteratorModelSiteDynamic, Flags: iteratorModelSiteFlagDynamic},
		},
	}
}

func newIteratorModelExecutor(t *testing.T, program iteratorModelProgram) *iteratorModelExecutor {
	t.Helper()
	heap := NewHeap()
	arrayID, err := allocate(heap, semanticabi.LayoutArray, func(fields []FieldValue) error {
		return SetCells(semanticabi.LayoutArray, fields, "elements", iteratorModelInteger(7), iteratorModelInteger(8))
	})
	if err != nil {
		t.Fatal(err)
	}
	arrayCell, err := heap.Cell(semanticabi.TagKindArray, arrayID)
	if err != nil {
		t.Fatal(err)
	}
	binding, err := allocate(heap, semanticabi.LayoutBindingCell, func(fields []FieldValue) error {
		if err := SetBytes(semanticabi.LayoutBindingCell, fields, "name", []byte("cleanup")); err != nil {
			return err
		}
		return SetCells(semanticabi.LayoutBindingCell, fields, "value", iteratorModelInteger(0))
	})
	if err != nil {
		t.Fatal(err)
	}
	environment, err := allocate(heap, semanticabi.LayoutEnvironment, func(fields []FieldValue) error {
		return SetObjects(semanticabi.LayoutEnvironment, fields, "bindings", binding)
	})
	if err != nil {
		t.Fatal(err)
	}
	function, err := allocate(heap, semanticabi.LayoutFunction, func(fields []FieldValue) error {
		return SetObjects(semanticabi.LayoutFunction, fields, "environment", environment)
	})
	if err != nil {
		t.Fatal(err)
	}
	functionCell, err := heap.Cell(semanticabi.TagKindFunction, function)
	if err != nil {
		t.Fatal(err)
	}
	executor := &iteratorModelExecutor{
		heap: heap, program: program,
		sourceCells:      map[uint32]semanticabi.Cell{1: arrayCell},
		sourceReferences: map[uint32]semanticabi.ObjectID{2: binding},
		evaluations:      make(map[uint32]uint32),
	}
	executor.sourceRoot = heap.OpenRootFrame(arrayCell, functionCell)
	return executor
}

func (executor *iteratorModelExecutor) create(siteID uint32) (semanticabi.Cell, error) {
	site, ok := iteratorModelSiteByID(executor.program, siteID)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("iterator model: unknown site %d", siteID)
	}
	if site.Flags&iteratorModelSiteFlagDynamic != 0 {
		return semanticabi.Cell{}, fmt.Errorf("iterator model: dynamic site %d requires legacy selection", siteID)
	}
	generator, ok := iteratorModelGeneratorByID(executor.program, site.Generator)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("iterator model: unknown generator %d", site.Generator)
	}
	executor.evaluations[siteID]++
	locals := make([]semanticabi.Cell, generator.LocalCount)
	for index := range locals {
		locals[index], _ = semanticabi.ImmediateCell(semanticabi.TagKindNil, 0, 0)
	}
	retained := make([]semanticabi.Cell, 0, generator.CaptureCount)
	references := make([]semanticabi.ObjectID, 0, generator.CaptureCount)
	for offset := uint32(0); offset < generator.CaptureCount; offset++ {
		capture := executor.program.Captures[generator.CaptureStart+offset]
		switch capture.Kind {
		case iteratorModelCaptureCell:
			retained = append(retained, executor.sourceCells[capture.SourceSlot])
		case iteratorModelCaptureBinding:
			references = append(references, executor.sourceReferences[capture.SourceSlot])
		}
	}
	state, err := allocate(executor.heap, semanticabi.LayoutIteratorState, func(fields []FieldValue) error {
		if err := SetCells(semanticabi.LayoutIteratorState, fields, "values", locals...); err != nil {
			return err
		}
		if err := SetObjects(semanticabi.LayoutIteratorState, fields, "references", references...); err != nil {
			return err
		}
		return SetScalar(semanticabi.LayoutIteratorState, fields, "position", iteratorModelPosition(iteratorModelNew, generator.InstructionStart))
	})
	if err != nil {
		return semanticabi.Cell{}, err
	}
	driver, _ := semanticabi.ImmediateCell(semanticabi.TagKindInteger, 0, uint64(generator.ID))
	iterator, err := allocate(executor.heap, semanticabi.LayoutIterator, func(fields []FieldValue) error {
		if err := SetCells(semanticabi.LayoutIterator, fields, "driver", driver); err != nil {
			return err
		}
		if err := SetObjects(semanticabi.LayoutIterator, fields, "state", state); err != nil {
			return err
		}
		return SetCells(semanticabi.LayoutIterator, fields, "retained", retained...)
	})
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return executor.heap.Cell(semanticabi.TagKindIterator, iterator)
}

func (executor *iteratorModelExecutor) next(iterator semanticabi.Cell) (semanticabi.Cell, bool, error) {
	iteratorID, iteratorObject, stateID, stateObject, generator, err := executor.iteratorState(iterator)
	if err != nil {
		return semanticabi.Cell{}, true, err
	}
	status, pc := iteratorModelDecodePosition(stateObject.Fields[2].Scalar)
	switch status {
	case iteratorModelRunning:
		return semanticabi.Cell{}, true, fmt.Errorf("iterator.next re-entered while suspended at yield")
	case iteratorModelDone, iteratorModelClosed:
		return iteratorModelEnd(), true, nil
	case iteratorModelFailed:
		return semanticabi.Cell{}, true, fmt.Errorf("iterator model: raised code %d", pc)
	}
	stateObject.Fields[2].Scalar = iteratorModelPosition(iteratorModelRunning, pc)
	if err := executor.heap.Mutate(stateID, stateObject.Fields); err != nil {
		return semanticabi.Cell{}, true, err
	}
	for pc < generator.InstructionStart+generator.InstructionCount {
		executor.trace = append(executor.trace, pc)
		instruction := executor.program.Instructions[pc]
		stateObject, err = executor.heap.Resolve(stateID)
		if err != nil {
			return semanticabi.Cell{}, true, err
		}
		locals := stateObject.Fields[0].Cells
		switch instruction.Opcode {
		case iteratorModelLoadConst:
			locals[instruction.A], err = iteratorModelConstantCell(executor.program, instruction.B)
			pc++
		case iteratorModelLoadCapture:
			locals[instruction.A], err = executor.captureCell(iteratorObject, stateObject, generator, instruction.B)
			pc++
		case iteratorModelAddConst:
			var left, right uint64
			left, err = iteratorModelIntegerValue(locals[instruction.B])
			if err == nil {
				var cell semanticabi.Cell
				cell, err = iteratorModelConstantCell(executor.program, instruction.C)
				if err == nil {
					right, err = iteratorModelIntegerValue(cell)
					locals[instruction.A] = iteratorModelInteger(left + right)
				}
			}
			pc++
		case iteratorModelLessConst, iteratorModelEqualConst:
			var left, right uint64
			left, err = iteratorModelIntegerValue(locals[instruction.B])
			if err == nil {
				var cell semanticabi.Cell
				cell, err = iteratorModelConstantCell(executor.program, instruction.C)
				if err == nil {
					right, err = iteratorModelIntegerValue(cell)
					value := left == right
					if instruction.Opcode == iteratorModelLessConst {
						value = left < right
					}
					locals[instruction.A] = iteratorModelBool(value)
				}
			}
			pc++
		case iteratorModelBranch:
			if locals[instruction.A].Tag != semanticabi.TagKindBool {
				err = fmt.Errorf("iterator model: branch operand is not bool")
			} else if locals[instruction.A].Payload != 0 {
				pc = instruction.B
			} else {
				pc = instruction.C
			}
		case iteratorModelJump:
			pc = instruction.A
		case iteratorModelYield:
			stateObject.Fields[0].Cells = locals
			stateObject.Fields[2].Scalar = iteratorModelPosition(iteratorModelSuspended, pc+1)
			if err := executor.heap.Mutate(stateID, stateObject.Fields); err != nil {
				return semanticabi.Cell{}, true, err
			}
			return locals[instruction.A], false, nil
		case iteratorModelStop, iteratorModelReturn:
			err = executor.terminate(iteratorID, stateID, generator, iteratorModelDone, pc)
			return iteratorModelEnd(), true, err
		case iteratorModelReenter:
			_, _, err = executor.next(iterator)
			if err != nil {
				_ = executor.terminate(iteratorID, stateID, generator, iteratorModelFailed, 1)
				return semanticabi.Cell{}, true, err
			}
			pc++
		case iteratorModelRaise:
			err = executor.terminate(iteratorID, stateID, generator, iteratorModelFailed, instruction.A)
			if err == nil {
				err = fmt.Errorf("iterator model: raised code %d", instruction.A)
			}
			return semanticabi.Cell{}, true, err
		}
		if err != nil {
			_ = executor.terminate(iteratorID, stateID, generator, iteratorModelFailed, 1)
			return semanticabi.Cell{}, true, err
		}
		stateObject.Fields[0].Cells = locals
		stateObject.Fields[2].Scalar = iteratorModelPosition(iteratorModelRunning, pc)
		if err := executor.heap.Mutate(stateID, stateObject.Fields); err != nil {
			return semanticabi.Cell{}, true, err
		}
	}
	err = executor.terminate(iteratorID, stateID, generator, iteratorModelDone, pc)
	return iteratorModelEnd(), true, err
}

func (executor *iteratorModelExecutor) close(iterator semanticabi.Cell) error {
	iteratorID, iteratorObject, stateID, stateObject, generator, err := executor.iteratorState(iterator)
	if err != nil {
		return err
	}
	status, pc := iteratorModelDecodePosition(stateObject.Fields[2].Scalar)
	if status == iteratorModelDone || status == iteratorModelClosed || status == iteratorModelFailed {
		return nil
	}
	iteratorObject.Fields[3].Scalar = 1
	if err := executor.heap.Mutate(iteratorID, iteratorObject.Fields); err != nil {
		return err
	}
	return executor.terminate(iteratorID, stateID, generator, iteratorModelClosed, pc)
}

func (executor *iteratorModelExecutor) terminate(
	iteratorID semanticabi.ObjectID,
	stateID semanticabi.ObjectID,
	generator iteratorModelGenerator,
	status iteratorModelStatus,
	position uint32,
) error {
	state, err := executor.heap.Resolve(stateID)
	if err != nil {
		return err
	}
	for offset := uint32(0); offset < generator.CleanupCount; offset++ {
		cleanup := executor.program.Cleanups[generator.CleanupStart+offset]
		referenceIndex := uint32(0)
		for prior := uint32(0); prior < cleanup.Capture; prior++ {
			if executor.program.Captures[generator.CaptureStart+prior].Kind == iteratorModelCaptureBinding {
				referenceIndex++
			}
		}
		binding := state.Fields[1].Objects[referenceIndex]
		if err := executor.addBinding(binding, uint64(cleanup.Amount)); err != nil {
			return err
		}
	}
	state.Fields[2].Scalar = iteratorModelPosition(status, position)
	if err := executor.heap.Mutate(stateID, state.Fields); err != nil {
		return err
	}
	iterator, err := executor.heap.Resolve(iteratorID)
	if err != nil {
		return err
	}
	if status == iteratorModelClosed {
		iterator.Fields[3].Scalar = 1
	}
	return executor.heap.Mutate(iteratorID, iterator.Fields)
}

func (executor *iteratorModelExecutor) iteratorState(
	iterator semanticabi.Cell,
) (semanticabi.ObjectID, Object, semanticabi.ObjectID, Object, iteratorModelGenerator, error) {
	if iterator.Tag != semanticabi.TagKindIterator {
		return 0, Object{}, 0, Object{}, iteratorModelGenerator{}, fmt.Errorf("iterator model: value is not Iterator")
	}
	iteratorID := semanticabi.ObjectID(iterator.Payload)
	object, err := executor.heap.Resolve(iteratorID)
	if err != nil || object.LayoutID != semanticabi.LayoutIterator {
		return 0, Object{}, 0, Object{}, iteratorModelGenerator{}, fmt.Errorf("iterator model: malformed Iterator")
	}
	generatorID := uint32(object.Fields[0].Cells[0].Payload)
	generator, ok := iteratorModelGeneratorByID(executor.program, generatorID)
	if !ok {
		return 0, Object{}, 0, Object{}, iteratorModelGenerator{}, fmt.Errorf("iterator model: missing generator %d", generatorID)
	}
	stateID := object.Fields[1].Objects[0]
	state, err := executor.heap.Resolve(stateID)
	if err != nil || state.LayoutID != semanticabi.LayoutIteratorState {
		return 0, Object{}, 0, Object{}, iteratorModelGenerator{}, fmt.Errorf("iterator model: malformed IteratorState")
	}
	return iteratorID, object, stateID, state, generator, nil
}

func (executor *iteratorModelExecutor) captureCell(
	iterator Object,
	state Object,
	generator iteratorModelGenerator,
	ordinal uint32,
) (semanticabi.Cell, error) {
	if ordinal >= generator.CaptureCount {
		return semanticabi.Cell{}, fmt.Errorf("iterator model: capture %d out of range", ordinal)
	}
	capture := executor.program.Captures[generator.CaptureStart+ordinal]
	cellIndex, referenceIndex := uint32(0), uint32(0)
	for prior := uint32(0); prior < ordinal; prior++ {
		if executor.program.Captures[generator.CaptureStart+prior].Kind == iteratorModelCaptureCell {
			cellIndex++
		} else {
			referenceIndex++
		}
	}
	if capture.Kind == iteratorModelCaptureCell {
		return iterator.Fields[2].Cells[cellIndex], nil
	}
	return executor.bindingValue(state.Fields[1].Objects[referenceIndex])
}

func (executor *iteratorModelExecutor) bindingValue(id semanticabi.ObjectID) (semanticabi.Cell, error) {
	object, err := executor.heap.Resolve(id)
	if err != nil || object.LayoutID != semanticabi.LayoutBindingCell {
		return semanticabi.Cell{}, fmt.Errorf("iterator model: malformed captured binding")
	}
	return object.Fields[1].Cells[0], nil
}

func (executor *iteratorModelExecutor) addBinding(id semanticabi.ObjectID, amount uint64) error {
	object, err := executor.heap.Resolve(id)
	if err != nil || object.LayoutID != semanticabi.LayoutBindingCell {
		return fmt.Errorf("iterator model: malformed cleanup binding")
	}
	value, err := iteratorModelIntegerValue(object.Fields[1].Cells[0])
	if err != nil {
		return err
	}
	object.Fields[1].Cells[0] = iteratorModelInteger(value + amount)
	return executor.heap.Mutate(id, object.Fields)
}

func (executor *iteratorModelExecutor) mustSourceBinding(t *testing.T, slot uint32) uint64 {
	t.Helper()
	value, err := executor.bindingValue(executor.sourceReferences[slot])
	if err != nil {
		t.Fatal(err)
	}
	result, err := iteratorModelIntegerValue(value)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func (executor *iteratorModelExecutor) mustCreate(t *testing.T, site uint32) semanticabi.Cell {
	t.Helper()
	value, err := executor.create(site)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func (executor *iteratorModelExecutor) finish(t *testing.T, iteratorRoot uint64) {
	t.Helper()
	if iteratorRoot != 0 {
		if err := executor.heap.CloseRootFrame(iteratorRoot); err != nil {
			t.Fatal(err)
		}
	}
	if executor.sourceRoot != 0 {
		if err := executor.heap.CloseRootFrame(executor.sourceRoot); err != nil {
			t.Fatal(err)
		}
		executor.sourceRoot = 0
	}
	collection, err := executor.heap.Collect()
	if err != nil || collection.Reachable != 0 || executor.heap.Stats().LiveObjects != 0 {
		t.Fatalf("iterator cleanup = %+v heap=%+v: %v", collection, executor.heap.Stats(), err)
	}
	if executor.ordinaryCrossings != 0 {
		t.Fatalf("ordinary crossings = %d", executor.ordinaryCrossings)
	}
}

func assertIteratorModelNextInteger(t *testing.T, executor *iteratorModelExecutor, iterator semanticabi.Cell, want uint64) {
	t.Helper()
	value, done, err := executor.next(iterator)
	got, valueErr := iteratorModelIntegerValue(value)
	if err != nil || valueErr != nil || done || got != want {
		t.Fatalf("next = (%d,done=%t,err=%v,valueErr=%v), want %d", got, done, err, valueErr, want)
	}
}

func assertIteratorModelEnd(t *testing.T, executor *iteratorModelExecutor, iterator semanticabi.Cell) {
	t.Helper()
	value, done, err := executor.next(iterator)
	if err != nil || !done || value != iteratorModelEnd() {
		t.Fatalf("next end = (%+v,done=%t,err=%v)", value, done, err)
	}
}

func iteratorModelConstantCell(program iteratorModelProgram, id uint32) (semanticabi.Cell, error) {
	for _, value := range program.Constants {
		if value.ID == id {
			return semanticabi.ImmediateCell(value.Tag, value.Aux, value.Payload)
		}
	}
	return semanticabi.Cell{}, fmt.Errorf("iterator model: unknown constant %d", id)
}

func iteratorModelInteger(value uint64) semanticabi.Cell {
	cell, _ := semanticabi.ImmediateCell(semanticabi.TagKindInteger, 3, value)
	return cell
}

func iteratorModelBool(value bool) semanticabi.Cell {
	payload := uint64(0)
	if value {
		payload = 1
	}
	cell, _ := semanticabi.ImmediateCell(semanticabi.TagKindBool, 0, payload)
	return cell
}

func iteratorModelEnd() semanticabi.Cell {
	cell, _ := semanticabi.ImmediateCell(semanticabi.TagKindIteratorEnd, 0, 0)
	return cell
}

func iteratorModelIntegerValue(value semanticabi.Cell) (uint64, error) {
	if value.Tag != semanticabi.TagKindInteger {
		return 0, fmt.Errorf("iterator model: value is not integer")
	}
	return value.Payload, nil
}

func iteratorModelPosition(status iteratorModelStatus, pc uint32) uint64 {
	return uint64(status)<<32 | uint64(pc)
}

func iteratorModelDecodePosition(value uint64) (iteratorModelStatus, uint32) {
	return iteratorModelStatus(value >> 32), uint32(value)
}

func iteratorModelSiteByID(program iteratorModelProgram, id uint32) (iteratorModelSite, bool) {
	for _, value := range program.Sites {
		if value.ID == id {
			return value, true
		}
	}
	return iteratorModelSite{}, false
}

func iteratorModelGeneratorByID(program iteratorModelProgram, id uint32) (iteratorModelGenerator, bool) {
	for _, value := range program.Generators {
		if value.ID == id {
			return value, true
		}
	}
	return iteratorModelGenerator{}, false
}
