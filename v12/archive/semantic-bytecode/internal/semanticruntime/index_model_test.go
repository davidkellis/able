package semanticruntime

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

// The index model is deliberately production-neutral. It proves that frozen
// protocol targets and semantic cells are sufficient before the program image
// or executor acquires live index operations.
type indexModelOpcode uint8

const (
	indexModelLoad indexModelOpcode = iota + 1
	indexModelStore
	indexModelReturn
)

type indexModelExpressionOpcode uint8

const (
	indexModelLoadState indexModelExpressionOpcode = iota + 1
	indexModelImmediate
	indexModelStoreStateImmediate
)

type indexModelSiteMode uint8

const (
	indexModelRead indexModelSiteMode = iota + 1
	indexModelAssign
	indexModelCompoundAdd
)

const (
	indexModelProtocolIndex uint32 = iota + 101
	indexModelProtocolIndexMut
)

const (
	indexModelReceiverTypeFirst uint32 = iota + 1001
	indexModelReceiverTypeSecond
	indexModelStateType
)

const (
	indexModelKeyTypeI32 uint32 = iota + 2001
	indexModelValueTypeI32
	indexModelResultType
)

const (
	indexModelGetFirst uint32 = iota + 1
	indexModelSetFirst
	indexModelGetSecond
	indexModelSetSecond
)

const (
	indexModelExprReceiver uint32 = iota + 1
	indexModelExprAlias
	indexModelExprKeyZero
	indexModelExprKeyOne
	indexModelExprValue99
	indexModelExprValue9
	indexModelExprRHSMovesKey
	indexModelExprKeyFromState
	indexModelExprKey99
	indexModelExprValue77
)

const (
	indexModelSiteReadZero uint32 = iota + 1
	indexModelSiteAssignAlias
	indexModelSiteAssignValue
	indexModelSiteCompound
	indexModelSiteErrorRead
	indexModelSiteErrorWrite
	indexModelSiteReadOne
	indexModelSiteReadSecond
)

const (
	indexModelEventGet uint32 = iota + 1001
	indexModelEventSet
	indexModelEventCombine
)

const (
	indexModelSiteDynamic uint32 = 1
	indexModelIndexError  uint32 = 4001
)

type indexModelInstruction struct {
	Opcode   indexModelOpcode
	Operands []uint32
}

type indexModelFunction struct {
	ID             uint32
	ProtocolID     uint32
	ReceiverTypeID uint32
	KeyTypeID      uint32
	ValueTypeID    uint32
	ParameterCount uint32
	RegisterCount  uint32
	Code           []indexModelInstruction
}

type indexModelExpression struct {
	ID        uint32
	Opcode    indexModelExpressionOpcode
	StateSlot uint32
	Immediate uint64
}

type indexModelSite struct {
	ID                 uint32
	Mode               indexModelSiteMode
	ReceiverTypeID     uint32
	KeyTypeID          uint32
	ValueTypeID        uint32
	ResultTypeID       uint32
	ReceiverExpression uint32
	KeyExpression      uint32
	ValueExpression    uint32
	GetTarget          uint32
	SetTarget          uint32
	Flags              uint32
}

type indexModelProgram struct {
	Functions   []indexModelFunction
	Expressions []indexModelExpression
	Sites       []indexModelSite
}

type indexModelPreflight struct {
	StaticSites  uint32
	DynamicSites uint32
	Executable   uint32
}

type indexModelStats struct {
	Gets              uint64
	Sets              uint64
	ExpressionCounts  map[uint32]uint64
	Events            []uint32
	MaxEnumeratedRoot uint64
	OrdinaryCrossings uint64
}

type indexModelExecutor struct {
	heap    *Heap
	program indexModelProgram
	state   semanticabi.Cell
	stats   indexModelStats
}

type indexModelRaised struct {
	value semanticabi.Cell
}

func (raised indexModelRaised) Error() string {
	return fmt.Sprintf(
		"raised index result tag=%d payload=%d",
		raised.value.Tag,
		raised.value.Payload,
	)
}

func TestIndexProtocolModelUsesFrozenTargetsAndOneSemanticOwner(t *testing.T) {
	program := indexFeasibilityProgram()
	encoded, err := encodeIndexModel(program)
	if err != nil {
		t.Fatal(err)
	}
	again, err := encodeIndexModel(indexFeasibilityProgram())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, again) {
		t.Fatal("index model encoding is not deterministic")
	}
	decoded, err := decodeIndexModel(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, program) {
		t.Fatalf("decoded model differs:\n got %#v\nwant %#v", decoded, program)
	}
	assertIndexModelFieldKinds(t)
	preflight, err := preflightIndexModel(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if preflight.StaticSites != 8 ||
		preflight.DynamicSites != 0 ||
		preflight.Executable != 1 {
		t.Fatalf("static preflight = %+v", preflight)
	}

	t.Run("alias_read_and_write_preserve_nominal_identity", func(t *testing.T) {
		executor, root := newIndexModelExecutor(
			t,
			decoded,
			indexModelReceiverTypeFirst,
			10,
			20,
			30,
		)
		receiver, _ := indexModelStateField(executor.heap, executor.state, 0)
		alias, _ := indexModelStateField(executor.heap, executor.state, 1)
		if receiver.Payload != alias.Payload {
			t.Fatalf("alias payloads differ: %d != %d", receiver.Payload, alias.Payload)
		}
		got, err := executor.execute(indexModelSiteReadZero)
		assertIndexModelInteger(t, got, 10, err)
		got, err = executor.execute(indexModelSiteAssignAlias)
		assertIndexModelInteger(t, got, 99, err)
		got, err = executor.execute(indexModelSiteReadOne)
		assertIndexModelInteger(t, got, 99, err)
		if receiver.Payload != alias.Payload {
			t.Fatal("indexed write replaced nominal receiver identity")
		}
		if executor.stats.Gets != 2 || executor.stats.Sets != 1 {
			t.Fatalf("protocol calls = %+v", executor.stats)
		}
		closeIndexModel(t, executor, root, true)
	})

	t.Run("assignment_returns_rhs_through_second_nominal_type", func(t *testing.T) {
		executor, root := newIndexModelExecutor(
			t,
			decoded,
			indexModelReceiverTypeSecond,
			1,
			2,
		)
		got, err := executor.execute(indexModelSiteAssignValue)
		assertIndexModelInteger(t, got, 9, err)
		got, err = executor.execute(indexModelSiteReadSecond)
		assertIndexModelInteger(t, got, 9, err)
		closeIndexModel(t, executor, root, true)
	})

	t.Run("compound_assignment_is_rhs_first_and_single_evaluation", func(t *testing.T) {
		executor, root := newIndexModelExecutor(
			t,
			decoded,
			indexModelReceiverTypeFirst,
			1,
			2,
			3,
		)
		got, err := executor.execute(indexModelSiteCompound)
		assertIndexModelInteger(t, got, 3, err)
		receiver, _ := indexModelStateField(executor.heap, executor.state, 0)
		first, _ := indexModelNominalField(executor.heap, receiver, 0)
		second, _ := indexModelNominalField(executor.heap, receiver, 1)
		assertIndexModelInteger(t, first, 1, nil)
		assertIndexModelInteger(t, second, 3, nil)
		key, _ := indexModelStateField(executor.heap, executor.state, 2)
		assertIndexModelInteger(t, key, 1, nil)
		wantEvents := []uint32{
			indexModelExprRHSMovesKey,
			indexModelExprReceiver,
			indexModelExprKeyFromState,
			indexModelEventGet,
			indexModelEventCombine,
			indexModelEventSet,
		}
		if !reflect.DeepEqual(executor.stats.Events, wantEvents) {
			t.Fatalf("compound events = %v, want %v", executor.stats.Events, wantEvents)
		}
		for _, expression := range []uint32{
			indexModelExprRHSMovesKey,
			indexModelExprReceiver,
			indexModelExprKeyFromState,
		} {
			if executor.stats.ExpressionCounts[expression] != 1 {
				t.Fatalf(
					"expression %d evaluated %d times",
					expression,
					executor.stats.ExpressionCounts[expression],
				)
			}
		}
		closeIndexModel(t, executor, root, true)
	})

	t.Run("index_errors_are_semantic_values_and_writes_are_atomic", func(t *testing.T) {
		executor, root := newIndexModelExecutor(
			t,
			decoded,
			indexModelReceiverTypeSecond,
			10,
			20,
		)
		beforeRoots := len(executor.heap.EnumerateRoots())
		readResult, err := executor.execute(indexModelSiteErrorRead)
		if err != nil || readResult.Tag != semanticabi.TagKindError {
			t.Fatalf("read result = %+v, %v", readResult, err)
		}
		var raised indexModelRaised
		if !errors.As(propagateIndexModel(readResult), &raised) ||
			raised.value.Payload != readResult.Payload {
			t.Fatalf("propagated error = %+v", raised)
		}
		writeResult, err := executor.execute(indexModelSiteErrorWrite)
		if err != nil || writeResult.Tag != semanticabi.TagKindError {
			t.Fatalf("write result = %+v, %v", writeResult, err)
		}
		receiver, _ := indexModelStateField(executor.heap, executor.state, 0)
		first, _ := indexModelNominalField(executor.heap, receiver, 0)
		second, _ := indexModelNominalField(executor.heap, receiver, 1)
		assertIndexModelInteger(t, first, 10, nil)
		assertIndexModelInteger(t, second, 20, nil)
		if afterRoots := len(executor.heap.EnumerateRoots()); afterRoots != beforeRoots {
			t.Fatalf("error path roots = %d, want %d", afterRoots, beforeRoots)
		}
		errorRoot, err := executor.heap.Roots().Open(
			RootFrames,
			readResult,
			writeResult,
		)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := executor.heap.Collect(); err != nil {
			t.Fatal(err)
		}
		if err := executor.heap.Roots().Close(errorRoot); err != nil {
			t.Fatal(err)
		}
		closeIndexModel(t, executor, root, true)
	})

	t.Run("dynamic_target_rejects_before_expression_evaluation", func(t *testing.T) {
		dynamic := decoded
		dynamic.Sites = append(
			append([]indexModelSite(nil), decoded.Sites...),
			indexModelSite{
				ID: indexModelSiteReadSecond + 1, Mode: indexModelRead,
				ReceiverTypeID:     indexModelReceiverTypeFirst,
				KeyTypeID:          indexModelKeyTypeI32,
				ValueTypeID:        indexModelValueTypeI32,
				ResultTypeID:       indexModelResultType,
				ReceiverExpression: indexModelExprReceiver,
				KeyExpression:      indexModelExprKeyZero,
				Flags:              indexModelSiteDynamic,
			},
		)
		preflight, err := preflightIndexModel(dynamic)
		if err != nil {
			t.Fatal(err)
		}
		if preflight.StaticSites != 8 ||
			preflight.DynamicSites != 1 ||
			preflight.Executable != 0 {
			t.Fatalf("dynamic preflight = %+v", preflight)
		}
		executor, root := newIndexModelExecutor(
			t,
			dynamic,
			indexModelReceiverTypeFirst,
			1,
		)
		if _, err := executor.execute(indexModelSiteReadSecond + 1); err == nil {
			t.Fatal("dynamic index site executed")
		}
		if len(executor.stats.Events) != 0 ||
			len(executor.stats.ExpressionCounts) != 0 {
			t.Fatalf("dynamic site evaluated expressions: %+v", executor.stats)
		}
		closeIndexModel(t, executor, root, false)
	})
}

func indexFeasibilityProgram() indexModelProgram {
	getCode := []indexModelInstruction{
		{Opcode: indexModelLoad, Operands: []uint32{2, 0, 1}},
		{Opcode: indexModelReturn, Operands: []uint32{2}},
	}
	setCode := []indexModelInstruction{
		{Opcode: indexModelStore, Operands: []uint32{3, 0, 1, 2}},
		{Opcode: indexModelReturn, Operands: []uint32{3}},
	}
	functions := make([]indexModelFunction, 0, 4)
	for _, current := range []struct {
		receiver uint32
		get      uint32
		set      uint32
	}{
		{indexModelReceiverTypeFirst, indexModelGetFirst, indexModelSetFirst},
		{indexModelReceiverTypeSecond, indexModelGetSecond, indexModelSetSecond},
	} {
		functions = append(
			functions,
			indexModelFunction{
				ID: current.get, ProtocolID: indexModelProtocolIndex,
				ReceiverTypeID: current.receiver,
				KeyTypeID:      indexModelKeyTypeI32,
				ValueTypeID:    indexModelValueTypeI32,
				ParameterCount: 2, RegisterCount: 3,
				Code: cloneIndexModelCode(getCode),
			},
			indexModelFunction{
				ID: current.set, ProtocolID: indexModelProtocolIndexMut,
				ReceiverTypeID: current.receiver,
				KeyTypeID:      indexModelKeyTypeI32,
				ValueTypeID:    indexModelValueTypeI32,
				ParameterCount: 3, RegisterCount: 4,
				Code: cloneIndexModelCode(setCode),
			},
		)
	}
	expressions := []indexModelExpression{
		{ID: indexModelExprReceiver, Opcode: indexModelLoadState, StateSlot: 0},
		{ID: indexModelExprAlias, Opcode: indexModelLoadState, StateSlot: 1},
		{ID: indexModelExprKeyZero, Opcode: indexModelImmediate},
		{ID: indexModelExprKeyOne, Opcode: indexModelImmediate, Immediate: 1},
		{ID: indexModelExprValue99, Opcode: indexModelImmediate, Immediate: 99},
		{ID: indexModelExprValue9, Opcode: indexModelImmediate, Immediate: 9},
		{
			ID:     indexModelExprRHSMovesKey,
			Opcode: indexModelStoreStateImmediate, StateSlot: 2, Immediate: 1,
		},
		{ID: indexModelExprKeyFromState, Opcode: indexModelLoadState, StateSlot: 2},
		{ID: indexModelExprKey99, Opcode: indexModelImmediate, Immediate: 99},
		{ID: indexModelExprValue77, Opcode: indexModelImmediate, Immediate: 77},
	}
	site := func(
		id uint32,
		mode indexModelSiteMode,
		receiverType, receiver, key, value, get, set uint32,
	) indexModelSite {
		return indexModelSite{
			ID: id, Mode: mode, ReceiverTypeID: receiverType,
			KeyTypeID: indexModelKeyTypeI32, ValueTypeID: indexModelValueTypeI32,
			ResultTypeID:       indexModelResultType,
			ReceiverExpression: receiver, KeyExpression: key,
			ValueExpression: value, GetTarget: get, SetTarget: set,
		}
	}
	return indexModelProgram{
		Functions: functions, Expressions: expressions,
		Sites: []indexModelSite{
			site(
				indexModelSiteReadZero, indexModelRead,
				indexModelReceiverTypeFirst, indexModelExprReceiver,
				indexModelExprKeyZero, 0, indexModelGetFirst, 0,
			),
			site(
				indexModelSiteAssignAlias, indexModelAssign,
				indexModelReceiverTypeFirst, indexModelExprAlias,
				indexModelExprKeyOne, indexModelExprValue99,
				indexModelGetFirst, indexModelSetFirst,
			),
			site(
				indexModelSiteAssignValue, indexModelAssign,
				indexModelReceiverTypeSecond, indexModelExprReceiver,
				indexModelExprKeyZero, indexModelExprValue9,
				indexModelGetSecond, indexModelSetSecond,
			),
			site(
				indexModelSiteCompound, indexModelCompoundAdd,
				indexModelReceiverTypeFirst, indexModelExprReceiver,
				indexModelExprKeyFromState, indexModelExprRHSMovesKey,
				indexModelGetFirst, indexModelSetFirst,
			),
			site(
				indexModelSiteErrorRead, indexModelRead,
				indexModelReceiverTypeSecond, indexModelExprReceiver,
				indexModelExprKey99, 0, indexModelGetSecond, 0,
			),
			site(
				indexModelSiteErrorWrite, indexModelAssign,
				indexModelReceiverTypeSecond, indexModelExprReceiver,
				indexModelExprKey99, indexModelExprValue77,
				indexModelGetSecond, indexModelSetSecond,
			),
			site(
				indexModelSiteReadOne, indexModelRead,
				indexModelReceiverTypeFirst, indexModelExprReceiver,
				indexModelExprKeyOne, 0, indexModelGetFirst, 0,
			),
			site(
				indexModelSiteReadSecond, indexModelRead,
				indexModelReceiverTypeSecond, indexModelExprReceiver,
				indexModelExprKeyZero, 0, indexModelGetSecond, 0,
			),
		},
	}
}

func cloneIndexModelCode(code []indexModelInstruction) []indexModelInstruction {
	result := make([]indexModelInstruction, len(code))
	for index, instruction := range code {
		result[index] = indexModelInstruction{
			Opcode:   instruction.Opcode,
			Operands: append([]uint32(nil), instruction.Operands...),
		}
	}
	return result
}

func (executor *indexModelExecutor) execute(siteID uint32) (semanticabi.Cell, error) {
	site, ok := executor.site(siteID)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("index model: unknown site %d", siteID)
	}
	if site.Flags&indexModelSiteDynamic != 0 {
		return semanticabi.Cell{}, fmt.Errorf(
			"index model: dynamic site %d requires pre-start legacy selection",
			site.ID,
		)
	}
	switch site.Mode {
	case indexModelRead:
		receiver, err := executor.evaluate(site.ReceiverExpression)
		if err != nil {
			return semanticabi.Cell{}, err
		}
		key, err := executor.evaluate(site.KeyExpression)
		if err != nil {
			return semanticabi.Cell{}, err
		}
		executor.stats.Events = append(executor.stats.Events, indexModelEventGet)
		return executor.invoke(
			site.GetTarget,
			indexModelProtocolIndex,
			site,
			receiver,
			key,
		)
	case indexModelAssign, indexModelCompoundAdd:
		value, err := executor.evaluate(site.ValueExpression)
		if err != nil {
			return semanticabi.Cell{}, err
		}
		receiver, err := executor.evaluate(site.ReceiverExpression)
		if err != nil {
			return semanticabi.Cell{}, err
		}
		key, err := executor.evaluate(site.KeyExpression)
		if err != nil {
			return semanticabi.Cell{}, err
		}
		if site.Mode == indexModelCompoundAdd {
			executor.stats.Events = append(executor.stats.Events, indexModelEventGet)
			current, err := executor.invoke(
				site.GetTarget,
				indexModelProtocolIndex,
				site,
				receiver,
				key,
			)
			if err != nil || current.Tag == semanticabi.TagKindError {
				return current, err
			}
			left, err := indexModelIntegerPayload(current)
			if err != nil {
				return semanticabi.Cell{}, err
			}
			right, err := indexModelIntegerPayload(value)
			if err != nil {
				return semanticabi.Cell{}, err
			}
			executor.stats.Events = append(executor.stats.Events, indexModelEventCombine)
			value = indexModelInteger(left + right)
		}
		executor.stats.Events = append(executor.stats.Events, indexModelEventSet)
		setResult, err := executor.invoke(
			site.SetTarget,
			indexModelProtocolIndexMut,
			site,
			receiver,
			key,
			value,
		)
		if err != nil || setResult.Tag == semanticabi.TagKindError {
			return setResult, err
		}
		return value, nil
	default:
		return semanticabi.Cell{}, fmt.Errorf("index model: invalid site mode %d", site.Mode)
	}
}

func (executor *indexModelExecutor) evaluate(id uint32) (semanticabi.Cell, error) {
	expression, ok := executor.expression(id)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("index model: unknown expression %d", id)
	}
	executor.stats.Events = append(executor.stats.Events, id)
	executor.stats.ExpressionCounts[id]++
	switch expression.Opcode {
	case indexModelLoadState:
		return indexModelStateField(
			executor.heap,
			executor.state,
			expression.StateSlot,
		)
	case indexModelImmediate:
		return indexModelInteger(expression.Immediate), nil
	case indexModelStoreStateImmediate:
		value := indexModelInteger(expression.Immediate)
		return value, setIndexModelStateField(
			executor.heap,
			executor.state,
			expression.StateSlot,
			value,
		)
	default:
		return semanticabi.Cell{}, fmt.Errorf(
			"index model: invalid expression opcode %d",
			expression.Opcode,
		)
	}
}

func (executor *indexModelExecutor) invoke(
	target, protocol uint32,
	site indexModelSite,
	arguments ...semanticabi.Cell,
) (result semanticabi.Cell, err error) {
	function, ok := executor.function(target)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("index model: unknown target %d", target)
	}
	if function.ProtocolID != protocol ||
		function.ReceiverTypeID != site.ReceiverTypeID ||
		function.KeyTypeID != site.KeyTypeID ||
		function.ValueTypeID != site.ValueTypeID ||
		uint32(len(arguments)) != function.ParameterCount {
		return semanticabi.Cell{}, fmt.Errorf(
			"index model: target %d disagrees with frozen site %d",
			target,
			site.ID,
		)
	}
	actualType, err := indexModelNominalType(executor.heap, arguments[0])
	if err != nil || actualType != function.ReceiverTypeID {
		return semanticabi.Cell{}, fmt.Errorf(
			"index model: receiver type %d, want %d: %w",
			actualType,
			function.ReceiverTypeID,
			err,
		)
	}
	nilCell, _ := semanticabi.ImmediateCell(semanticabi.TagKindNil, 0, 0)
	registers := make([]semanticabi.Cell, function.RegisterCount)
	for index := range registers {
		registers[index] = nilCell
	}
	copy(registers, arguments)
	root, err := executor.heap.Roots().Open(RootFrames, registers...)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if roots := uint64(len(executor.heap.EnumerateRoots())); roots >
		executor.stats.MaxEnumeratedRoot {
		executor.stats.MaxEnumeratedRoot = roots
	}
	defer func() {
		if closeErr := executor.heap.Roots().Close(root); err == nil {
			err = closeErr
		}
	}()
	for _, instruction := range function.Code {
		operands := instruction.Operands
		switch instruction.Opcode {
		case indexModelLoad:
			registers[operands[0]], err = indexModelGet(
				executor.heap,
				registers[operands[1]],
				registers[operands[2]],
			)
			executor.stats.Gets++
		case indexModelStore:
			registers[operands[0]], err = indexModelSet(
				executor.heap,
				registers[operands[1]],
				registers[operands[2]],
				registers[operands[3]],
			)
			executor.stats.Sets++
		case indexModelReturn:
			return registers[operands[0]], nil
		default:
			err = fmt.Errorf("index model: unknown opcode %d", instruction.Opcode)
		}
		if err != nil {
			return semanticabi.Cell{}, err
		}
		if err := executor.heap.Roots().Replace(root, registers...); err != nil {
			return semanticabi.Cell{}, err
		}
	}
	return semanticabi.Cell{}, fmt.Errorf("index model: target %d did not return", target)
}

func indexModelGet(
	heap *Heap,
	receiver, key semanticabi.Cell,
) (semanticabi.Cell, error) {
	index, err := indexModelIntegerPayload(key)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	value, err := indexModelNominalField(heap, receiver, uint32(index))
	if err == nil {
		return value, nil
	}
	length, lengthErr := indexModelNominalLength(heap, receiver)
	if lengthErr != nil {
		return semanticabi.Cell{}, lengthErr
	}
	return makeIndexModelError(heap, index, uint64(length))
}

func indexModelSet(
	heap *Heap,
	receiver, key, value semanticabi.Cell,
) (semanticabi.Cell, error) {
	index, err := indexModelIntegerPayload(key)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	length, err := indexModelNominalLength(heap, receiver)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if index >= uint64(length) {
		return makeIndexModelError(heap, index, uint64(length))
	}
	object, err := heap.Resolve(semanticabi.ObjectID(receiver.Payload))
	if err != nil {
		return semanticabi.Cell{}, err
	}
	field, err := fieldIndex(
		semanticabi.LayoutStructInstance,
		object.Fields,
		"fields",
		semanticabi.FieldCells,
	)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	object.Fields[field].Cells[index] = value
	if err := heap.Mutate(
		semanticabi.ObjectID(receiver.Payload),
		object.Fields,
	); err != nil {
		return semanticabi.Cell{}, err
	}
	return semanticabi.ImmediateCell(semanticabi.TagKindNil, 0, 0)
}

func makeIndexModelError(
	heap *Heap,
	index, length uint64,
) (semanticabi.Cell, error) {
	object, err := allocate(
		heap,
		semanticabi.LayoutError,
		func(fields []FieldValue) error {
			if err := SetScalar(
				semanticabi.LayoutError,
				fields,
				"type",
				uint64(indexModelIndexError),
			); err != nil {
				return err
			}
			if err := SetCells(
				semanticabi.LayoutError,
				fields,
				"payload",
				indexModelInteger(index),
				indexModelInteger(length),
			); err != nil {
				return err
			}
			if err := SetBytes(
				semanticabi.LayoutError,
				fields,
				"message",
				[]byte("index out of bounds"),
			); err != nil {
				return err
			}
			return SetObjects(semanticabi.LayoutError, fields, "context", 0)
		},
	)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return heap.Cell(semanticabi.TagKindError, object)
}

func propagateIndexModel(value semanticabi.Cell) error {
	if value.Tag == semanticabi.TagKindError {
		return indexModelRaised{value: value}
	}
	return nil
}
