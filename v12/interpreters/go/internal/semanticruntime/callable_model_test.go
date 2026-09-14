package semanticruntime

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

// callableModelOpcode is deliberately production-neutral. The model proves
// the records needed by a future program-image extension without making the
// current executor or engine selector depend on them.
type callableModelOpcode uint8

const (
	callableModelConst callableModelOpcode = iota + 1
	callableModelLoadCapture
	callableModelStoreCapture
	callableModelAddI32
	callableModelSubI32
	callableModelBranchZero
	callableModelMakeClosure
	callableModelInvokeValue
	callableModelRaise
	callableModelReturn
)

type callableModelInstruction struct {
	Opcode   callableModelOpcode
	Operands []uint32
}

type callableModelFunction struct {
	ID             uint32
	SignatureID    uint32
	ParameterCount uint32
	RegisterCount  uint32
	CaptureCount   uint32
	TypeArguments  []uint32
	Code           []callableModelInstruction
}

type callableModelProgram struct {
	Functions []callableModelFunction
}

type callableModelStats struct {
	MakeClosures      uint64
	InvokeValues      uint64
	OrdinaryCrossings uint64
}

type callableModelExecutor struct {
	heap    *Heap
	program callableModelProgram
	stats   callableModelStats
}

type callableModelRaised struct {
	value semanticabi.Cell
}

func (raised callableModelRaised) Error() string {
	return fmt.Sprintf("raised cell tag=%d payload=%d", raised.value.Tag, raised.value.Payload)
}

const (
	callableFunctionAddCaptured uint32 = iota + 1
	callableFunctionMakeAdder
	callableFunctionIncrement
	callableFunctionApplyI32
	callableFunctionCountdown
	callableFunctionRaiseCaptured
)

const (
	callableSignatureI32ToI32 uint32 = iota + 101
	callableSignatureFactory
	callableSignatureVoidToI32
	callableSignatureApplyI32
	callableSignatureCountdown
	callableSignatureRaise
)

func TestCallableClosureModelUsesOneSemanticOwnerAndDeterministicRecords(t *testing.T) {
	program := callableFeasibilityProgram()
	encoded, err := encodeCallableModel(program)
	if err != nil {
		t.Fatal(err)
	}
	again, err := encodeCallableModel(callableFeasibilityProgram())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, again) {
		t.Fatal("callable model encoding is not deterministic")
	}
	decoded, err := decodeCallableModel(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, program) {
		t.Fatalf("decoded model differs:\n got %#v\nwant %#v", decoded, program)
	}
	assertCallableModelFieldKinds(t)

	executor := &callableModelExecutor{heap: NewHeap(), program: decoded}
	t.Run("lambda_capture_factory", func(t *testing.T) {
		amount := mustCallableBinding(t, executor.heap, "amount", callableInteger(t, 2))
		factory := mustCallableClosure(t, executor.heap, callableFunctionMakeAdder, amount)
		factoryRoot := mustCallableRoot(t, executor.heap, RootFrames, factory)
		adder, err := executor.invoke(factory, nil, callableSignatureFactory)
		if err != nil {
			t.Fatal(err)
		}
		adderRoot := mustCallableRoot(t, executor.heap, RootFrames, adder)
		result, err := executor.invoke(
			adder,
			[]semanticabi.Cell{callableInteger(t, 3)},
			callableSignatureI32ToI32,
		)
		if err != nil {
			t.Fatal(err)
		}
		if got := callableIntegerValue(t, result); got != 5 {
			t.Fatalf("closure result = %d, want 5", got)
		}
		mustCloseCallableRoot(t, executor.heap, factoryRoot)
		mustCloseCallableRoot(t, executor.heap, adderRoot)
		assertCallableHeapCollected(t, executor.heap)
	})

	t.Run("mutex_generic_callback_mutable_capture_and_unwind", func(t *testing.T) {
		counter := mustCallableBinding(t, executor.heap, "shared", callableInteger(t, 0))
		first := mustCallableClosure(t, executor.heap, callableFunctionIncrement, counter)
		second := mustCallableClosure(t, executor.heap, callableFunctionIncrement, counter)
		apply := mustCallableClosure(t, executor.heap, callableFunctionApplyI32)
		roots := []RootID{
			mustCallableRoot(t, executor.heap, RootFrames, first),
			mustCallableRoot(t, executor.heap, RootFrames, second),
			mustCallableRoot(t, executor.heap, RootFrames, apply),
		}
		result, err := executor.invoke(
			apply,
			[]semanticabi.Cell{first},
			callableSignatureApplyI32,
		)
		if err != nil {
			t.Fatal(err)
		}
		if got := callableIntegerValue(t, result); got != 1 {
			t.Fatalf("generic callback result = %d, want 1", got)
		}
		result, err = executor.invoke(second, nil, callableSignatureVoidToI32)
		if err != nil {
			t.Fatal(err)
		}
		if got := callableIntegerValue(t, result); got != 2 {
			t.Fatalf("shared mutable capture = %d, want 2", got)
		}
		if got := callableIntegerValue(t, mustCallableBindingValue(t, executor.heap, counter)); got != 2 {
			t.Fatalf("binding cell value = %d, want 2", got)
		}

		failure := mustCallableBinding(t, executor.heap, "failure", callableInteger(t, 77))
		failing := mustCallableClosure(t, executor.heap, callableFunctionRaiseCaptured, failure)
		failingRoot := mustCallableRoot(t, executor.heap, RootFrames, failing)
		before := len(executor.heap.EnumerateRoots())
		_, err = executor.invoke(failing, nil, callableSignatureRaise)
		var raised callableModelRaised
		if !errors.As(err, &raised) || callableIntegerValue(t, raised.value) != 77 {
			t.Fatalf("invoke error = %v, want raised captured 77", err)
		}
		if after := len(executor.heap.EnumerateRoots()); after != before {
			t.Fatalf("error unwind leaked frame roots: before=%d after=%d", before, after)
		}
		for _, root := range roots {
			mustCloseCallableRoot(t, executor.heap, root)
		}
		mustCloseCallableRoot(t, executor.heap, failingRoot)
		assertCallableHeapCollected(t, executor.heap)
	})

	t.Run("canonical_concurrency_imported_callback", func(t *testing.T) {
		counter := mustCallableBinding(t, executor.heap, "counter", callableInteger(t, 0))
		callback := mustCallableClosure(t, executor.heap, callableFunctionIncrement, counter)
		apply := mustCallableClosure(t, executor.heap, callableFunctionApplyI32)
		callbackRoot := mustCallableRoot(t, executor.heap, RootFrames, callback)
		applyRoot := mustCallableRoot(t, executor.heap, RootFrames, apply)
		for want := uint64(1); want <= 3; want++ {
			result, err := executor.invoke(
				apply,
				[]semanticabi.Cell{callback},
				callableSignatureApplyI32,
			)
			if err != nil {
				t.Fatal(err)
			}
			if got := callableIntegerValue(t, result); got != want {
				t.Fatalf("callback result = %d, want %d", got, want)
			}
		}
		mustCloseCallableRoot(t, executor.heap, callbackRoot)
		mustCloseCallableRoot(t, executor.heap, applyRoot)
		assertCallableHeapCollected(t, executor.heap)
	})

	t.Run("recursive_self_capture", func(t *testing.T) {
		self := mustCallableBinding(t, executor.heap, "self", callableInteger(t, 0))
		countdown := mustCallableClosure(t, executor.heap, callableFunctionCountdown, self)
		mustSetCallableBinding(t, executor.heap, self, countdown)
		root := mustCallableRoot(t, executor.heap, RootFrames, countdown)
		result, err := executor.invoke(
			countdown,
			[]semanticabi.Cell{callableInteger(t, 8)},
			callableSignatureCountdown,
		)
		if err != nil {
			t.Fatal(err)
		}
		if got := callableIntegerValue(t, result); got != 0 {
			t.Fatalf("recursive result = %d, want 0", got)
		}
		mustCloseCallableRoot(t, executor.heap, root)
		assertCallableHeapCollected(t, executor.heap)
	})

	if executor.stats.MakeClosures != 1 || executor.stats.InvokeValues != 21 {
		t.Fatalf("callable instruction census = %+v, want 1 make and 21 invokes", executor.stats)
	}
	if executor.stats.OrdinaryCrossings != 0 {
		t.Fatalf("ordinary crossings = %d, want zero", executor.stats.OrdinaryCrossings)
	}
}

func callableFeasibilityProgram() callableModelProgram {
	return callableModelProgram{Functions: []callableModelFunction{
		{
			ID: callableFunctionAddCaptured, SignatureID: callableSignatureI32ToI32,
			ParameterCount: 1, RegisterCount: 3, CaptureCount: 1,
			Code: []callableModelInstruction{
				{Opcode: callableModelLoadCapture, Operands: []uint32{1, 0}},
				{Opcode: callableModelAddI32, Operands: []uint32{2, 0, 1}},
				{Opcode: callableModelReturn, Operands: []uint32{2}},
			},
		},
		{
			ID: callableFunctionMakeAdder, SignatureID: callableSignatureFactory,
			RegisterCount: 1, CaptureCount: 1,
			Code: []callableModelInstruction{
				{Opcode: callableModelMakeClosure, Operands: []uint32{
					0, callableFunctionAddCaptured, callableSignatureI32ToI32, 0,
				}},
				{Opcode: callableModelReturn, Operands: []uint32{0}},
			},
		},
		{
			ID: callableFunctionIncrement, SignatureID: callableSignatureVoidToI32,
			RegisterCount: 3, CaptureCount: 1,
			Code: []callableModelInstruction{
				{Opcode: callableModelLoadCapture, Operands: []uint32{0, 0}},
				{Opcode: callableModelConst, Operands: []uint32{1, 1}},
				{Opcode: callableModelAddI32, Operands: []uint32{2, 0, 1}},
				{Opcode: callableModelStoreCapture, Operands: []uint32{0, 2}},
				{Opcode: callableModelReturn, Operands: []uint32{2}},
			},
		},
		{
			ID: callableFunctionApplyI32, SignatureID: callableSignatureApplyI32,
			ParameterCount: 1, RegisterCount: 2, TypeArguments: []uint32{31},
			Code: []callableModelInstruction{
				{Opcode: callableModelInvokeValue, Operands: []uint32{
					1, 0, callableSignatureVoidToI32,
				}},
				{Opcode: callableModelReturn, Operands: []uint32{1}},
			},
		},
		{
			ID: callableFunctionCountdown, SignatureID: callableSignatureCountdown,
			ParameterCount: 1, RegisterCount: 5, CaptureCount: 1,
			Code: []callableModelInstruction{
				{Opcode: callableModelBranchZero, Operands: []uint32{0, 6}},
				{Opcode: callableModelConst, Operands: []uint32{1, 1}},
				{Opcode: callableModelSubI32, Operands: []uint32{2, 0, 1}},
				{Opcode: callableModelLoadCapture, Operands: []uint32{3, 0}},
				{Opcode: callableModelInvokeValue, Operands: []uint32{
					4, 3, callableSignatureCountdown, 2,
				}},
				{Opcode: callableModelReturn, Operands: []uint32{4}},
				{Opcode: callableModelConst, Operands: []uint32{4, 0}},
				{Opcode: callableModelReturn, Operands: []uint32{4}},
			},
		},
		{
			ID: callableFunctionRaiseCaptured, SignatureID: callableSignatureRaise,
			RegisterCount: 1, CaptureCount: 1,
			Code: []callableModelInstruction{
				{Opcode: callableModelLoadCapture, Operands: []uint32{0, 0}},
				{Opcode: callableModelRaise, Operands: []uint32{0}},
			},
		},
	}}
}

func (executor *callableModelExecutor) invoke(
	closure semanticabi.Cell,
	arguments []semanticabi.Cell,
	signature uint32,
) (semanticabi.Cell, error) {
	functionID, captures, err := callableClosureParts(executor.heap, closure)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	function, ok := executor.function(functionID)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("callable model: unknown function %d", functionID)
	}
	if function.SignatureID != signature {
		return semanticabi.Cell{}, fmt.Errorf(
			"callable model: function %d signature %d, invoked as %d",
			functionID, function.SignatureID, signature,
		)
	}
	if uint32(len(arguments)) != function.ParameterCount ||
		uint32(len(captures)) != function.CaptureCount {
		return semanticabi.Cell{}, fmt.Errorf("callable model: function %d shape mismatch", functionID)
	}
	nilCell, _ := semanticabi.ImmediateCell(semanticabi.TagKindNil, 0, 0)
	registers := make([]semanticabi.Cell, function.RegisterCount)
	for index := range registers {
		registers[index] = nilCell
	}
	copy(registers, arguments)
	root, err := executor.heap.Roots().Open(
		RootFrames, append([]semanticabi.Cell{closure}, registers...)...,
	)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	defer func() {
		if closeErr := executor.heap.Roots().Close(root); err == nil && closeErr != nil {
			err = closeErr
		}
	}()
	executor.stats.InvokeValues++
	for pc := 0; pc < len(function.Code); pc++ {
		instruction := function.Code[pc]
		operands := instruction.Operands
		switch instruction.Opcode {
		case callableModelConst:
			registers[operands[0]] = callableModelInteger(uint64(operands[1]))
		case callableModelLoadCapture:
			registers[operands[0]], err = callableBindingValue(executor.heap, captures[operands[1]])
		case callableModelStoreCapture:
			err = setCallableBinding(executor.heap, captures[operands[0]], registers[operands[1]])
		case callableModelAddI32, callableModelSubI32:
			left, leftErr := callableModelIntegerPayload(registers[operands[1]])
			right, rightErr := callableModelIntegerPayload(registers[operands[2]])
			if leftErr != nil {
				err = leftErr
			} else if rightErr != nil {
				err = rightErr
			} else if instruction.Opcode == callableModelAddI32 {
				registers[operands[0]] = callableModelInteger(left + right)
			} else {
				registers[operands[0]] = callableModelInteger(left - right)
			}
		case callableModelBranchZero:
			value, valueErr := callableModelIntegerPayload(registers[operands[0]])
			if valueErr != nil {
				err = valueErr
			} else if value == 0 {
				pc = int(operands[1]) - 1
			}
		case callableModelMakeClosure:
			selected := make([]semanticabi.ObjectID, len(operands)-3)
			for index, capture := range operands[3:] {
				selected[index] = captures[capture]
			}
			registers[operands[0]], err = makeCallableClosure(
				executor.heap, operands[1], selected...,
			)
			if err == nil {
				if target, found := executor.function(operands[1]); !found ||
					target.SignatureID != operands[2] {
					err = fmt.Errorf("callable model: make-closure signature mismatch")
				}
			}
			executor.stats.MakeClosures++
		case callableModelInvokeValue:
			callArguments := make([]semanticabi.Cell, len(operands)-3)
			for index, register := range operands[3:] {
				callArguments[index] = registers[register]
			}
			registers[operands[0]], err = executor.invoke(
				registers[operands[1]], callArguments, operands[2],
			)
		case callableModelRaise:
			return semanticabi.Cell{}, callableModelRaised{value: registers[operands[0]]}
		case callableModelReturn:
			return registers[operands[0]], nil
		default:
			err = fmt.Errorf("callable model: unknown opcode %d", instruction.Opcode)
		}
		if err != nil {
			return semanticabi.Cell{}, err
		}
		if err := executor.heap.Roots().Replace(
			root, append([]semanticabi.Cell{closure}, registers...)...,
		); err != nil {
			return semanticabi.Cell{}, err
		}
	}
	return semanticabi.Cell{}, fmt.Errorf("callable model: function %d did not return", functionID)
}

func (executor *callableModelExecutor) function(id uint32) (callableModelFunction, bool) {
	for _, function := range executor.program.Functions {
		if function.ID == id {
			return function, true
		}
	}
	return callableModelFunction{}, false
}

func makeCallableClosure(
	heap *Heap,
	function uint32,
	captures ...semanticabi.ObjectID,
) (semanticabi.Cell, error) {
	environment, err := allocate(heap, semanticabi.LayoutEnvironment, func(fields []FieldValue) error {
		return SetObjects(semanticabi.LayoutEnvironment, fields, "bindings", captures...)
	})
	if err != nil {
		return semanticabi.Cell{}, err
	}
	object, err := allocate(heap, semanticabi.LayoutFunction, func(fields []FieldValue) error {
		if err := SetScalar(semanticabi.LayoutFunction, fields, "declaration", uint64(function)); err != nil {
			return err
		}
		return SetObjects(semanticabi.LayoutFunction, fields, "environment", environment)
	})
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return heap.Cell(semanticabi.TagKindFunction, object)
}

func callableClosureParts(
	heap *Heap,
	closure semanticabi.Cell,
) (uint32, []semanticabi.ObjectID, error) {
	if closure.Tag != semanticabi.TagKindFunction {
		return 0, nil, fmt.Errorf("callable model: value tag %d is not a function", closure.Tag)
	}
	function, err := heap.Resolve(semanticabi.ObjectID(closure.Payload))
	if err != nil {
		return 0, nil, err
	}
	declarationIndex, err := fieldIndex(
		semanticabi.LayoutFunction, function.Fields, "declaration", semanticabi.FieldScalar,
	)
	if err != nil {
		return 0, nil, err
	}
	environmentIndex, err := fieldIndex(
		semanticabi.LayoutFunction, function.Fields, "environment", semanticabi.FieldObject,
	)
	if err != nil {
		return 0, nil, err
	}
	environment, err := heap.Resolve(function.Fields[environmentIndex].Objects[0])
	if err != nil {
		return 0, nil, err
	}
	bindingsIndex := -1
	layout, _ := semanticabi.ObjectLayoutByID(semanticabi.LayoutEnvironment)
	for index, field := range layout.Fields {
		if field.Name == "bindings" {
			bindingsIndex = index
			break
		}
	}
	if bindingsIndex < 0 {
		return 0, nil, fmt.Errorf("callable model: environment has no bindings")
	}
	return uint32(function.Fields[declarationIndex].Scalar),
		append([]semanticabi.ObjectID(nil), environment.Fields[bindingsIndex].Objects...), nil
}

func callableBindingValue(heap *Heap, binding semanticabi.ObjectID) (semanticabi.Cell, error) {
	object, err := heap.Resolve(binding)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	index, err := fieldIndex(
		semanticabi.LayoutBindingCell, object.Fields, "value", semanticabi.FieldCell,
	)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return object.Fields[index].Cells[0], nil
}

func setCallableBinding(
	heap *Heap,
	binding semanticabi.ObjectID,
	value semanticabi.Cell,
) error {
	object, err := heap.Resolve(binding)
	if err != nil {
		return err
	}
	if err := SetCells(semanticabi.LayoutBindingCell, object.Fields, "value", value); err != nil {
		return err
	}
	return heap.Mutate(binding, object.Fields)
}

func encodeCallableModel(program callableModelProgram) ([]byte, error) {
	if err := validateCallableModel(program); err != nil {
		return nil, err
	}
	var result bytes.Buffer
	result.WriteString("ACM1")
	_ = binary.Write(&result, binary.LittleEndian, uint32(len(program.Functions)))
	for _, function := range program.Functions {
		for _, value := range []uint32{
			function.ID, function.SignatureID, function.ParameterCount,
			function.RegisterCount, function.CaptureCount,
			uint32(len(function.TypeArguments)), uint32(len(function.Code)),
		} {
			_ = binary.Write(&result, binary.LittleEndian, value)
		}
		for _, argument := range function.TypeArguments {
			_ = binary.Write(&result, binary.LittleEndian, argument)
		}
		for _, instruction := range function.Code {
			result.WriteByte(byte(instruction.Opcode))
			_ = binary.Write(&result, binary.LittleEndian, uint32(len(instruction.Operands)))
			for _, operand := range instruction.Operands {
				_ = binary.Write(&result, binary.LittleEndian, operand)
			}
		}
	}
	return result.Bytes(), nil
}

func decodeCallableModel(encoded []byte) (callableModelProgram, error) {
	reader := bytes.NewReader(encoded)
	magic := make([]byte, 4)
	if _, err := reader.Read(magic); err != nil || string(magic) != "ACM1" {
		return callableModelProgram{}, fmt.Errorf("callable model: invalid encoding")
	}
	var count uint32
	if err := binary.Read(reader, binary.LittleEndian, &count); err != nil {
		return callableModelProgram{}, err
	}
	result := callableModelProgram{Functions: make([]callableModelFunction, count)}
	for index := range result.Functions {
		values := make([]uint32, 7)
		for valueIndex := range values {
			if err := binary.Read(reader, binary.LittleEndian, &values[valueIndex]); err != nil {
				return callableModelProgram{}, err
			}
		}
		function := &result.Functions[index]
		function.ID, function.SignatureID = values[0], values[1]
		function.ParameterCount, function.RegisterCount, function.CaptureCount = values[2], values[3], values[4]
		if values[5] != 0 {
			function.TypeArguments = make([]uint32, values[5])
		}
		for argument := range function.TypeArguments {
			if err := binary.Read(reader, binary.LittleEndian, &function.TypeArguments[argument]); err != nil {
				return callableModelProgram{}, err
			}
		}
		if values[6] != 0 {
			function.Code = make([]callableModelInstruction, values[6])
		}
		for instructionIndex := range function.Code {
			opcode, err := reader.ReadByte()
			if err != nil {
				return callableModelProgram{}, err
			}
			function.Code[instructionIndex].Opcode = callableModelOpcode(opcode)
			var operandCount uint32
			if err := binary.Read(reader, binary.LittleEndian, &operandCount); err != nil {
				return callableModelProgram{}, err
			}
			function.Code[instructionIndex].Operands = make([]uint32, operandCount)
			for operand := range function.Code[instructionIndex].Operands {
				if err := binary.Read(
					reader, binary.LittleEndian,
					&function.Code[instructionIndex].Operands[operand],
				); err != nil {
					return callableModelProgram{}, err
				}
			}
		}
	}
	if reader.Len() != 0 {
		return callableModelProgram{}, fmt.Errorf("callable model: trailing bytes")
	}
	if err := validateCallableModel(result); err != nil {
		return callableModelProgram{}, err
	}
	return result, nil
}

func validateCallableModel(program callableModelProgram) error {
	seen := make(map[uint32]bool)
	for _, function := range program.Functions {
		if function.ID == 0 || function.SignatureID == 0 ||
			function.RegisterCount < function.ParameterCount || seen[function.ID] {
			return fmt.Errorf("callable model: invalid function %d", function.ID)
		}
		seen[function.ID] = true
		for _, instruction := range function.Code {
			if instruction.Opcode < callableModelConst ||
				instruction.Opcode > callableModelReturn {
				return fmt.Errorf("callable model: invalid opcode %d", instruction.Opcode)
			}
		}
	}
	return nil
}

func assertCallableModelFieldKinds(t *testing.T) {
	t.Helper()
	for _, model := range []reflect.Type{
		reflect.TypeOf(callableModelInstruction{}),
		reflect.TypeOf(callableModelFunction{}),
		reflect.TypeOf(callableModelProgram{}),
	} {
		for index := 0; index < model.NumField(); index++ {
			field := model.Field(index)
			kind := field.Type.Kind()
			if kind == reflect.Uint8 || kind == reflect.Uint32 || kind == reflect.Uint64 {
				continue
			}
			if kind == reflect.Slice {
				element := field.Type.Elem()
				if element.Kind() == reflect.Uint32 ||
					element == reflect.TypeOf(callableModelInstruction{}) ||
					element == reflect.TypeOf(callableModelFunction{}) {
					continue
				}
			}
			t.Fatalf("field %s.%s admits a non-image carrier: %s", model.Name(), field.Name, field.Type)
		}
	}
}

func callableModelInteger(value uint64) semanticabi.Cell {
	cell, err := semanticabi.ImmediateCell(semanticabi.TagKindInteger, 0, value)
	if err != nil {
		panic(err)
	}
	return cell
}

func callableModelIntegerPayload(value semanticabi.Cell) (uint64, error) {
	if value.Tag != semanticabi.TagKindInteger || value.IsIndirectImmediate() {
		return 0, fmt.Errorf("callable model: cell is not an immediate integer")
	}
	return value.Payload, nil
}

func callableInteger(t *testing.T, value uint64) semanticabi.Cell {
	t.Helper()
	return callableModelInteger(value)
}

func callableIntegerValue(t *testing.T, value semanticabi.Cell) uint64 {
	t.Helper()
	result, err := callableModelIntegerPayload(value)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func mustCallableBinding(
	t *testing.T,
	heap *Heap,
	name string,
	value semanticabi.Cell,
) semanticabi.ObjectID {
	t.Helper()
	binding, err := allocate(heap, semanticabi.LayoutBindingCell, func(fields []FieldValue) error {
		if err := SetBytes(semanticabi.LayoutBindingCell, fields, "name", []byte(name)); err != nil {
			return err
		}
		return SetCells(semanticabi.LayoutBindingCell, fields, "value", value)
	})
	if err != nil {
		t.Fatal(err)
	}
	return binding
}

func mustCallableClosure(
	t *testing.T,
	heap *Heap,
	function uint32,
	captures ...semanticabi.ObjectID,
) semanticabi.Cell {
	t.Helper()
	closure, err := makeCallableClosure(heap, function, captures...)
	if err != nil {
		t.Fatal(err)
	}
	return closure
}

func mustCallableBindingValue(
	t *testing.T,
	heap *Heap,
	binding semanticabi.ObjectID,
) semanticabi.Cell {
	t.Helper()
	value, err := callableBindingValue(heap, binding)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func mustSetCallableBinding(
	t *testing.T,
	heap *Heap,
	binding semanticabi.ObjectID,
	value semanticabi.Cell,
) {
	t.Helper()
	if err := setCallableBinding(heap, binding, value); err != nil {
		t.Fatal(err)
	}
}

func mustCallableRoot(
	t *testing.T,
	heap *Heap,
	category RootCategory,
	cells ...semanticabi.Cell,
) RootID {
	t.Helper()
	root, err := heap.Roots().Open(category, cells...)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func mustCloseCallableRoot(t *testing.T, heap *Heap, root RootID) {
	t.Helper()
	if err := heap.Roots().Close(root); err != nil {
		t.Fatal(err)
	}
}

func assertCallableHeapCollected(t *testing.T, heap *Heap) {
	t.Helper()
	collection, err := heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if collection.Reachable != 0 || heap.Stats().LiveObjects != 0 ||
		len(heap.EnumerateRoots()) != 0 {
		t.Fatalf(
			"callable cleanup = %+v stats=%+v roots=%+v",
			collection, heap.Stats(), heap.EnumerateRoots(),
		)
	}
}
