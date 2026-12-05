package semanticruntime

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

// This model is deliberately test-only. It proves that placeholder lambdas
// fit the retained callable and shared-heap ABI before live image records are
// authorized; production lowering and execution do not depend on these types.
type placeholderModelOpcode uint8

const (
	placeholderModelLoadParameter placeholderModelOpcode = iota + 1
	placeholderModelLoadConstant
	placeholderModelLoadCapture
	placeholderModelAdd
	placeholderModelMultiply
	placeholderModelTrace
	placeholderModelReturn
)

const placeholderModelSiteDynamic uint32 = 1

const (
	placeholderSitePipeCapture uint32 = iota + 1001
	placeholderSiteAddTen
	placeholderSiteSquare
	placeholderSiteMixedPlacement
	placeholderSiteMethodReceiver
	placeholderSiteSwap
	placeholderSiteNestedCapture
	placeholderSiteOrderedCall
	placeholderSiteDynamic
)

type placeholderModelConstant struct {
	ID    uint32
	Value uint64
}

type placeholderModelInstruction struct {
	Opcode placeholderModelOpcode
	A      uint32
	B      uint32
	C      uint32
}

type placeholderModelCapture struct {
	SourceSlot uint32
}

type placeholderModelSite struct {
	ID               uint32
	Arity            uint32
	RegisterCount    uint32
	InstructionStart uint32
	InstructionCount uint32
	CaptureStart     uint32
	CaptureCount     uint32
	Flags            uint32
}

type placeholderModelProgram struct {
	Constants    []placeholderModelConstant
	Instructions []placeholderModelInstruction
	Captures     []placeholderModelCapture
	Sites        []placeholderModelSite
}

type placeholderModelPreflight struct {
	StaticSites  uint32
	DynamicSites uint32
	Executable   uint32
}

type placeholderModelExecutor struct {
	heap               *Heap
	program            placeholderModelProgram
	sourceBindings     map[uint32]semanticabi.ObjectID
	captureResolutions map[uint32]uint32
	trace              []uint32
	ordinaryCrossings  uint64
}

func TestPlaceholderExpressionModelUsesCallableImageAndSharedBindings(t *testing.T) {
	program := placeholderExpressionFeasibilityProgram()
	if len(program.Constants) != 2 || len(program.Instructions) != 47 ||
		len(program.Captures) != 4 || len(program.Sites) != 9 {
		t.Fatalf("placeholder model census changed: constants=%d instructions=%d captures=%d sites=%d",
			len(program.Constants), len(program.Instructions), len(program.Captures), len(program.Sites))
	}
	encoded, err := encodePlaceholderModel(program)
	if err != nil {
		t.Fatal(err)
	}
	again, err := encodePlaceholderModel(placeholderExpressionFeasibilityProgram())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, again) {
		t.Fatal("placeholder model encoding is not deterministic")
	}
	decoded, err := decodePlaceholderModel(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, program) {
		t.Fatalf("decoded placeholder model differs:\n got %#v\nwant %#v", decoded, program)
	}
	assertPlaceholderModelFieldKinds(t)

	preflight, err := preflightPlaceholderModel(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (placeholderModelPreflight{StaticSites: 8, DynamicSites: 1}) {
		t.Fatalf("preflight = %+v", preflight)
	}
	static := decoded
	static.Sites = append([]placeholderModelSite(nil), decoded.Sites[:8]...)
	preflight, err = preflightPlaceholderModel(static)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (placeholderModelPreflight{StaticSites: 8, Executable: 1}) {
		t.Fatalf("static preflight = %+v", preflight)
	}

	executor := newPlaceholderModelExecutor(t, static)
	cases := []struct {
		name        string
		site        uint32
		args        []uint64
		want        uint64
		captureSlot uint32
	}{
		{"pipe_capture", placeholderSitePipeCapture, []uint64{10}, 17, 1},
		{"partial_constant", placeholderSiteAddTen, []uint64{5}, 15, 0},
		{"bare_placeholder_reuse", placeholderSiteSquare, []uint64{6}, 36, 0},
		{"numbered_argument_placement", placeholderSiteMixedPlacement, []uint64{7, 8, 9}, 879, 0},
		{"captured_method_receiver", placeholderSiteMethodReceiver, []uint64{3}, 7, 2},
		{"numbered_swap", placeholderSiteSwap, []uint64{7, 9}, 907, 0},
		{"nested_lexical_capture", placeholderSiteNestedCapture, []uint64{7}, 12, 3},
		{"left_to_right_call_arguments", placeholderSiteOrderedCall, []uint64{1, 2, 3}, 123, 0},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			closure := executor.mustCreate(t, test.site)
			if test.captureSlot != 0 {
				_, captures, err := callableClosureParts(executor.heap, closure)
				if err != nil || len(captures) != 1 || captures[0] != executor.sourceBindings[test.captureSlot] {
					t.Fatalf("capture identity = %v, want source slot %d (%v): %v", captures, test.captureSlot, executor.sourceBindings[test.captureSlot], err)
				}
			}
			root := executor.heap.OpenRootFrame(closure)
			got, err := executor.invoke(closure, test.args)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("result = %d, want %d", got, test.want)
			}
			if err := executor.heap.CloseRootFrame(root); err != nil {
				t.Fatal(err)
			}
		})
	}
	if got := executor.trace; !reflect.DeepEqual(got, []uint32{1, 2}) {
		t.Fatalf("effect order = %v, want [1 2]", got)
	}
	for _, slot := range []uint32{1, 2, 3} {
		if executor.captureResolutions[slot] != 1 {
			t.Fatalf("capture slot %d resolved %d times, want once", slot, executor.captureResolutions[slot])
		}
	}
	if executor.ordinaryCrossings != 0 {
		t.Fatalf("ordinary crossings = %d, want zero", executor.ordinaryCrossings)
	}
	assertCallableHeapCollected(t, executor.heap)
}

func TestPlaceholderExpressionModelRejectsBeforeCaptureResolution(t *testing.T) {
	program := placeholderExpressionFeasibilityProgram()
	executor := newPlaceholderModelExecutor(t, program)
	before := executor.heap.Stats()
	if _, err := executor.create(placeholderSiteDynamic); err == nil {
		t.Fatal("dynamic placeholder site was not rejected")
	}
	if len(executor.captureResolutions) != 0 || executor.heap.Stats() != before {
		t.Fatalf("rejected site changed state: captures=%v before=%+v after=%+v", executor.captureResolutions, before, executor.heap.Stats())
	}
}

func newPlaceholderModelExecutor(t *testing.T, program placeholderModelProgram) *placeholderModelExecutor {
	t.Helper()
	heap := NewHeap()
	return &placeholderModelExecutor{
		heap:    heap,
		program: program,
		sourceBindings: map[uint32]semanticabi.ObjectID{
			1: mustCallableBinding(t, heap, "camelCase2", callableInteger(t, 7)),
			2: mustCallableBinding(t, heap, "box", callableInteger(t, 4)),
			3: mustCallableBinding(t, heap, "offset", callableInteger(t, 5)),
		},
		captureResolutions: make(map[uint32]uint32),
	}
}

func (executor *placeholderModelExecutor) mustCreate(t *testing.T, site uint32) semanticabi.Cell {
	t.Helper()
	value, err := executor.create(site)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func (executor *placeholderModelExecutor) create(siteID uint32) (semanticabi.Cell, error) {
	site, ok := executor.site(siteID)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("placeholder model: unknown site %d", siteID)
	}
	if site.Flags&placeholderModelSiteDynamic != 0 {
		return semanticabi.Cell{}, fmt.Errorf("placeholder model: dynamic site %d rejected before execution", siteID)
	}
	captures := make([]semanticabi.ObjectID, site.CaptureCount)
	for index := range captures {
		record := executor.program.Captures[site.CaptureStart+uint32(index)]
		binding, ok := executor.sourceBindings[record.SourceSlot]
		if !ok {
			return semanticabi.Cell{}, fmt.Errorf("placeholder model: missing capture slot %d", record.SourceSlot)
		}
		executor.captureResolutions[record.SourceSlot]++
		captures[index] = binding
	}
	return makeCallableClosure(executor.heap, site.ID, captures...)
}

func (executor *placeholderModelExecutor) invoke(closure semanticabi.Cell, arguments []uint64) (uint64, error) {
	siteID, captures, err := callableClosureParts(executor.heap, closure)
	if err != nil {
		return 0, err
	}
	site, ok := executor.site(siteID)
	if !ok || len(arguments) != int(site.Arity) || len(captures) != int(site.CaptureCount) {
		return 0, fmt.Errorf("placeholder model: invocation shape mismatch")
	}
	registers := make([]uint64, site.RegisterCount)
	for _, instruction := range executor.program.Instructions[site.InstructionStart : site.InstructionStart+site.InstructionCount] {
		switch instruction.Opcode {
		case placeholderModelLoadParameter:
			registers[instruction.A] = arguments[instruction.B]
		case placeholderModelLoadConstant:
			constant, ok := executor.constant(instruction.B)
			if !ok {
				return 0, fmt.Errorf("placeholder model: unknown constant %d", instruction.B)
			}
			registers[instruction.A] = constant.Value
		case placeholderModelLoadCapture:
			value, err := callableBindingValue(executor.heap, captures[instruction.B])
			if err != nil {
				return 0, err
			}
			registers[instruction.A], err = callableModelIntegerPayload(value)
			if err != nil {
				return 0, err
			}
		case placeholderModelAdd:
			registers[instruction.A] = registers[instruction.B] + registers[instruction.C]
		case placeholderModelMultiply:
			registers[instruction.A] = registers[instruction.B] * registers[instruction.C]
		case placeholderModelTrace:
			executor.trace = append(executor.trace, instruction.A)
		case placeholderModelReturn:
			return registers[instruction.A], nil
		default:
			return 0, fmt.Errorf("placeholder model: invalid opcode %d", instruction.Opcode)
		}
	}
	return 0, fmt.Errorf("placeholder model: site %d did not return", siteID)
}

func (executor *placeholderModelExecutor) site(id uint32) (placeholderModelSite, bool) {
	for _, site := range executor.program.Sites {
		if site.ID == id {
			return site, true
		}
	}
	return placeholderModelSite{}, false
}

func (executor *placeholderModelExecutor) constant(id uint32) (placeholderModelConstant, bool) {
	for _, value := range executor.program.Constants {
		if value.ID == id {
			return value, true
		}
	}
	return placeholderModelConstant{}, false
}

func placeholderExpressionFeasibilityProgram() placeholderModelProgram {
	const (
		ten uint32 = iota + 1
		hundred
	)
	program := placeholderModelProgram{
		Constants: []placeholderModelConstant{{ten, 10}, {hundred, 100}},
		Captures:  []placeholderModelCapture{{1}, {2}, {3}, {99}},
	}
	addSite := func(id, arity, registers, captureStart, captureCount, flags uint32, code ...placeholderModelInstruction) {
		start := uint32(len(program.Instructions))
		program.Instructions = append(program.Instructions, code...)
		program.Sites = append(program.Sites, placeholderModelSite{id, arity, registers, start, uint32(len(code)), captureStart, captureCount, flags})
	}
	addSite(placeholderSitePipeCapture, 1, 3, 0, 1, 0,
		placeholderModelInstruction{placeholderModelLoadParameter, 0, 0, 0},
		placeholderModelInstruction{placeholderModelLoadCapture, 1, 0, 0},
		placeholderModelInstruction{placeholderModelAdd, 2, 0, 1},
		placeholderModelInstruction{placeholderModelReturn, 2, 0, 0})
	addSite(placeholderSiteAddTen, 1, 3, 0, 0, 0,
		placeholderModelInstruction{placeholderModelLoadParameter, 0, 0, 0},
		placeholderModelInstruction{placeholderModelLoadConstant, 1, ten, 0},
		placeholderModelInstruction{placeholderModelAdd, 2, 0, 1},
		placeholderModelInstruction{placeholderModelReturn, 2, 0, 0})
	addSite(placeholderSiteSquare, 1, 2, 0, 0, 0,
		placeholderModelInstruction{placeholderModelLoadParameter, 0, 0, 0},
		placeholderModelInstruction{placeholderModelMultiply, 1, 0, 0},
		placeholderModelInstruction{placeholderModelReturn, 1, 0, 0})
	addSite(placeholderSiteMixedPlacement, 3, 9, 0, 0, 0,
		placeholderModelInstruction{placeholderModelLoadParameter, 0, 1, 0},
		placeholderModelInstruction{placeholderModelLoadConstant, 1, hundred, 0},
		placeholderModelInstruction{placeholderModelMultiply, 2, 0, 1},
		placeholderModelInstruction{placeholderModelLoadParameter, 3, 0, 0},
		placeholderModelInstruction{placeholderModelLoadConstant, 4, ten, 0},
		placeholderModelInstruction{placeholderModelMultiply, 5, 3, 4},
		placeholderModelInstruction{placeholderModelAdd, 6, 2, 5},
		placeholderModelInstruction{placeholderModelLoadParameter, 7, 2, 0},
		placeholderModelInstruction{placeholderModelAdd, 8, 6, 7},
		placeholderModelInstruction{placeholderModelReturn, 8, 0, 0})
	addSite(placeholderSiteMethodReceiver, 1, 3, 1, 1, 0,
		placeholderModelInstruction{placeholderModelLoadCapture, 0, 0, 0},
		placeholderModelInstruction{placeholderModelLoadParameter, 1, 0, 0},
		placeholderModelInstruction{placeholderModelAdd, 2, 0, 1},
		placeholderModelInstruction{placeholderModelReturn, 2, 0, 0})
	addSite(placeholderSiteSwap, 2, 5, 0, 0, 0,
		placeholderModelInstruction{placeholderModelLoadParameter, 0, 1, 0},
		placeholderModelInstruction{placeholderModelLoadConstant, 1, hundred, 0},
		placeholderModelInstruction{placeholderModelMultiply, 2, 0, 1},
		placeholderModelInstruction{placeholderModelLoadParameter, 3, 0, 0},
		placeholderModelInstruction{placeholderModelAdd, 4, 2, 3},
		placeholderModelInstruction{placeholderModelReturn, 4, 0, 0})
	addSite(placeholderSiteNestedCapture, 1, 3, 2, 1, 0,
		placeholderModelInstruction{placeholderModelLoadParameter, 0, 0, 0},
		placeholderModelInstruction{placeholderModelLoadCapture, 1, 0, 0},
		placeholderModelInstruction{placeholderModelAdd, 2, 0, 1},
		placeholderModelInstruction{placeholderModelReturn, 2, 0, 0})
	addSite(placeholderSiteOrderedCall, 3, 9, 0, 0, 0,
		placeholderModelInstruction{placeholderModelLoadParameter, 0, 0, 0},
		placeholderModelInstruction{placeholderModelTrace, 1, 0, 0},
		placeholderModelInstruction{placeholderModelLoadConstant, 1, hundred, 0},
		placeholderModelInstruction{placeholderModelMultiply, 2, 0, 1},
		placeholderModelInstruction{placeholderModelLoadParameter, 3, 1, 0},
		placeholderModelInstruction{placeholderModelTrace, 2, 0, 0},
		placeholderModelInstruction{placeholderModelLoadConstant, 4, ten, 0},
		placeholderModelInstruction{placeholderModelMultiply, 5, 3, 4},
		placeholderModelInstruction{placeholderModelAdd, 6, 2, 5},
		placeholderModelInstruction{placeholderModelLoadParameter, 7, 2, 0},
		placeholderModelInstruction{placeholderModelAdd, 8, 6, 7},
		placeholderModelInstruction{placeholderModelReturn, 8, 0, 0})
	addSite(placeholderSiteDynamic, 1, 1, 3, 1, placeholderModelSiteDynamic)
	return program
}

func assertPlaceholderModelFieldKinds(t *testing.T) {
	t.Helper()
	allowed := map[reflect.Type]bool{
		reflect.TypeOf(placeholderModelConstant{}):    true,
		reflect.TypeOf(placeholderModelInstruction{}): true,
		reflect.TypeOf(placeholderModelCapture{}):     true,
		reflect.TypeOf(placeholderModelSite{}):        true,
	}
	for _, model := range []reflect.Type{
		reflect.TypeOf(placeholderModelConstant{}), reflect.TypeOf(placeholderModelInstruction{}),
		reflect.TypeOf(placeholderModelCapture{}), reflect.TypeOf(placeholderModelSite{}),
		reflect.TypeOf(placeholderModelProgram{}),
	} {
		for index := 0; index < model.NumField(); index++ {
			field := model.Field(index)
			if field.Type.Kind() == reflect.Uint8 || field.Type.Kind() == reflect.Uint32 || field.Type.Kind() == reflect.Uint64 {
				continue
			}
			if field.Type.Kind() == reflect.Slice && allowed[field.Type.Elem()] {
				continue
			}
			t.Fatalf("field %s.%s admits non-image carrier %s", model.Name(), field.Name, field.Type)
		}
	}
}
