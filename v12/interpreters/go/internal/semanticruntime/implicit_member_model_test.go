package semanticruntime

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

// This model is deliberately test-only. It proves that #member can become an
// ordinary receiver binding plus nominal member operations before any live
// image or executor support is authorized.
type implicitMemberModelOpcode uint8

const (
	implicitModelLoadMember implicitMemberModelOpcode = iota + 1
	implicitModelLoadParameter
	implicitModelLoadConstant
	implicitModelAdd
	implicitModelMultiply
	implicitModelInvokeUnaryParameter
	implicitModelInvokeBinaryParameter
	implicitModelStoreMember
	implicitModelReturn
)

type implicitMemberModelKind uint8

const (
	implicitModelField implicitMemberModelKind = iota + 1
	implicitModelMethod
)

type implicitMemberReceiverSource uint8

const (
	implicitModelFirstParameter implicitMemberReceiverSource = iota + 1
	implicitModelPipeSubject
)

const (
	implicitTypeCounter uint32 = iota + 1001
	implicitTypeBox
	implicitTypePair
)

const (
	implicitMemberCounterValue uint32 = iota + 2001
	implicitMemberCounterInc
	implicitMemberBoxValue
	implicitMemberBoxInc
	implicitMemberPairA
	implicitMemberPairB
)

const (
	implicitFunctionCounterInc uint32 = iota + 3001
	implicitFunctionBoxInc
	implicitFunctionMap
	implicitFunctionCombine
	implicitFunctionAdd
	implicitFunctionBump
	implicitFunctionScale
	implicitFunctionDescribe
	implicitFunctionPairSum
)

const (
	implicitSiteMethodCall uint32 = iota + 4001
	implicitSitePipeSubject
	implicitSiteMap
	implicitSiteCombine
	implicitSitePartialAdd
	implicitSiteBump
	implicitSiteScale
	implicitSiteDescribe
	implicitSiteIteratorAdjacentSum
	implicitSiteDynamic
)

const (
	implicitCallbackDouble uint32 = iota + 5001
	implicitCallbackAdd
)

const (
	implicitSiteFlagDynamic          uint32 = 1
	implicitSiteFlagIteratorAdjacent uint32 = 2
)

const (
	implicitEventLoad uint32 = iota + 6001
	implicitEventAdd
	implicitEventStore
)

type implicitMemberModelMember struct {
	ID             uint32
	ReceiverTypeID uint32
	Kind           implicitMemberModelKind
	FieldIndex     uint32
	MethodTarget   uint32
}

type implicitMemberModelInstruction struct {
	Opcode implicitMemberModelOpcode
	A      uint32
	B      uint32
	C      uint32
	D      uint32
}

type implicitMemberModelFunction struct {
	ID               uint32
	ParameterCount   uint32
	RegisterCount    uint32
	InstructionStart uint32
	InstructionCount uint32
}

type implicitMemberModelSite struct {
	ID             uint32
	ReceiverSource implicitMemberReceiverSource
	ReceiverTypeID uint32
	FunctionTarget uint32
	MemberTarget   uint32
	Flags          uint32
}

type implicitMemberModelProgram struct {
	Members      []implicitMemberModelMember
	Instructions []implicitMemberModelInstruction
	Functions    []implicitMemberModelFunction
	Sites        []implicitMemberModelSite
}

type implicitMemberModelPreflight struct {
	StaticSites  uint32
	DynamicSites uint32
	Executable   uint32
}

type implicitMemberModelStats struct {
	ReceiverEvaluations map[uint32]uint32
	MemberResolutions   uint32
	Events              []uint32
	MaxEnumeratedRoots  uint64
	OrdinaryCrossings   uint64
}

type implicitMemberModelExecutor struct {
	heap    *Heap
	program implicitMemberModelProgram
	stats   implicitMemberModelStats
}

func TestImplicitMemberModelUsesLexicalReceiverAndNominalMembers(t *testing.T) {
	program := implicitMemberFeasibilityProgram()
	if len(program.Members) != 6 || len(program.Functions) != 9 ||
		len(program.Sites) != 10 {
		t.Fatalf("implicit-member census changed: members=%d functions=%d sites=%d",
			len(program.Members), len(program.Functions), len(program.Sites))
	}
	encoded, err := encodeImplicitMemberModel(program)
	if err != nil {
		t.Fatal(err)
	}
	again, err := encodeImplicitMemberModel(implicitMemberFeasibilityProgram())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, again) {
		t.Fatal("implicit-member model encoding is not deterministic")
	}
	decoded, err := decodeImplicitMemberModel(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, program) {
		t.Fatalf("decoded implicit-member model differs:\n got %#v\nwant %#v", decoded, program)
	}
	assertImplicitMemberModelFieldKinds(t)

	preflight, err := preflightImplicitMemberModel(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (implicitMemberModelPreflight{StaticSites: 9, DynamicSites: 1}) {
		t.Fatalf("preflight = %+v", preflight)
	}
	static := decoded
	static.Sites = append([]implicitMemberModelSite(nil), decoded.Sites[:9]...)
	preflight, err = preflightImplicitMemberModel(static)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (implicitMemberModelPreflight{StaticSites: 9, Executable: 1}) {
		t.Fatalf("static preflight = %+v", preflight)
	}

	executor := newImplicitMemberModelExecutor(static)
	cases := []struct {
		name   string
		site   uint32
		typeID uint32
		fields []uint64
		args   []uint64
		want   uint64
	}{
		{"method_self", implicitSiteMethodCall, implicitTypeCounter, []uint64{2}, nil, 3},
		{"pipe_subject", implicitSitePipeSubject, implicitTypeBox, []uint64{4}, nil, 5},
		{"trailing_lambda_map", implicitSiteMap, implicitTypeBox, []uint64{5}, []uint64{uint64(implicitCallbackDouble)}, 10},
		{"trailing_lambda_combine", implicitSiteCombine, implicitTypeBox, []uint64{5}, []uint64{7, uint64(implicitCallbackAdd)}, 12},
		{"partial_application_method", implicitSitePartialAdd, implicitTypeBox, []uint64{4}, []uint64{3}, 7},
		{"assignment_identity", implicitSiteBump, implicitTypeBox, []uint64{3}, nil, 4},
		{"method_parameter", implicitSiteScale, implicitTypeBox, []uint64{4}, []uint64{2}, 8},
		{"standalone_first_parameter", implicitSiteDescribe, implicitTypeBox, []uint64{3}, nil, 3},
		{"iterator_adjacent_method", implicitSiteIteratorAdjacentSum, implicitTypePair, []uint64{2, 5}, nil, 7},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			fields := make([]semanticabi.Cell, len(test.fields))
			for index, value := range test.fields {
				fields[index] = indexModelInteger(value)
			}
			receiver := mustIndexModelNominal(t, executor.heap, test.typeID, fields...)
			beforeIdentity := receiver.Payload
			arguments := make([]semanticabi.Cell, 1, len(test.args)+1)
			arguments[0] = receiver
			for _, value := range test.args {
				arguments = append(arguments, indexModelInteger(value))
			}
			root := mustCallableRoot(t, executor.heap, RootFrames, receiver)
			got, err := executor.execute(test.site, arguments)
			assertIndexModelInteger(t, got, test.want, err)
			if receiver.Payload != beforeIdentity {
				t.Fatal("implicit member execution replaced nominal receiver identity")
			}
			if executor.stats.ReceiverEvaluations[test.site] != 1 {
				t.Fatalf("receiver evaluations = %d, want one", executor.stats.ReceiverEvaluations[test.site])
			}
			mustCloseCallableRoot(t, executor.heap, root)
		})
	}
	if executor.stats.OrdinaryCrossings != 0 {
		t.Fatalf("ordinary crossings = %d", executor.stats.OrdinaryCrossings)
	}
	if executor.stats.MaxEnumeratedRoots < 2 {
		t.Fatalf("maximum enumerated roots = %d, want caller and invocation", executor.stats.MaxEnumeratedRoots)
	}
	assertCallableHeapCollected(t, executor.heap)
}

func TestImplicitMemberModelPreservesAssignmentAndCaptureIdentity(t *testing.T) {
	executor := newImplicitMemberModelExecutor(implicitMemberFeasibilityProgram())
	receiver := mustIndexModelNominal(t, executor.heap, implicitTypeBox, indexModelInteger(3))
	binding := mustCallableBinding(t, executor.heap, "receiver", receiver)
	closure := mustCallableClosure(t, executor.heap, implicitFunctionDescribe, binding)
	root := mustCallableRoot(t, executor.heap, RootFrames, receiver, closure)

	function, ok := executor.function(implicitFunctionBump)
	if !ok {
		t.Fatal("missing bump function")
	}
	got, err := executor.invoke(function, []semanticabi.ObjectID{binding})
	assertIndexModelInteger(t, got, 4, err)
	if !reflect.DeepEqual(executor.stats.Events, []uint32{
		implicitEventLoad, implicitEventAdd, implicitEventStore, implicitEventLoad,
	}) {
		t.Fatalf("assignment events = %v", executor.stats.Events)
	}
	_, captures, err := callableClosureParts(executor.heap, closure)
	if err != nil || len(captures) != 1 || captures[0] != binding {
		t.Fatalf("capture identity = %v, want [%d]: %v", captures, binding, err)
	}
	capturedReceiver, err := callableBindingValue(executor.heap, captures[0])
	if err != nil || capturedReceiver.Payload != receiver.Payload {
		t.Fatalf("captured receiver = %+v, want identity %d: %v", capturedReceiver, receiver.Payload, err)
	}
	field, err := executor.loadField(capturedReceiver, implicitMemberBoxValue)
	assertIndexModelInteger(t, field, 4, err)
	mustCloseCallableRoot(t, executor.heap, root)
	assertCallableHeapCollected(t, executor.heap)
}

func TestImplicitMemberModelRejectsBeforeReceiverEvaluation(t *testing.T) {
	executor := newImplicitMemberModelExecutor(implicitMemberFeasibilityProgram())
	before := executor.heap.Stats()
	if _, err := executor.execute(implicitSiteDynamic, nil); err == nil {
		t.Fatal("dynamic implicit-member site was not rejected")
	}
	if len(executor.stats.ReceiverEvaluations) != 0 || executor.heap.Stats() != before {
		t.Fatalf("rejected site changed state: evaluations=%v before=%+v after=%+v",
			executor.stats.ReceiverEvaluations, before, executor.heap.Stats())
	}
}

func newImplicitMemberModelExecutor(program implicitMemberModelProgram) *implicitMemberModelExecutor {
	return &implicitMemberModelExecutor{
		heap: NewHeap(), program: program,
		stats: implicitMemberModelStats{ReceiverEvaluations: make(map[uint32]uint32)},
	}
}

func (executor *implicitMemberModelExecutor) execute(siteID uint32, arguments []semanticabi.Cell) (semanticabi.Cell, error) {
	site, ok := executor.site(siteID)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("implicit-member model: unknown site %d", siteID)
	}
	if site.Flags&implicitSiteFlagDynamic != 0 {
		return semanticabi.Cell{}, fmt.Errorf("implicit-member model: dynamic site %d requires pre-start legacy selection", siteID)
	}
	if len(arguments) == 0 {
		return semanticabi.Cell{}, fmt.Errorf("implicit-member model: site %d has no receiver", siteID)
	}
	executor.stats.ReceiverEvaluations[siteID]++
	receiverType, err := indexModelNominalType(executor.heap, arguments[0])
	if err != nil || receiverType != site.ReceiverTypeID {
		return semanticabi.Cell{}, fmt.Errorf("implicit-member model: site %d receiver type %d, want %d: %w", siteID, receiverType, site.ReceiverTypeID, err)
	}
	switch site.ReceiverSource {
	case implicitModelFirstParameter:
		function, ok := executor.function(site.FunctionTarget)
		if !ok {
			return semanticabi.Cell{}, fmt.Errorf("implicit-member model: missing function %d", site.FunctionTarget)
		}
		return executor.invokeCells(function, arguments)
	case implicitModelPipeSubject:
		member, ok := executor.member(site.MemberTarget)
		if !ok || member.Kind != implicitModelMethod {
			return semanticabi.Cell{}, fmt.Errorf("implicit-member model: invalid pipe member %d", site.MemberTarget)
		}
		function, ok := executor.function(member.MethodTarget)
		if !ok {
			return semanticabi.Cell{}, fmt.Errorf("implicit-member model: missing method target %d", member.MethodTarget)
		}
		return executor.invokeCells(function, arguments[:1])
	default:
		return semanticabi.Cell{}, fmt.Errorf("implicit-member model: invalid receiver source %d", site.ReceiverSource)
	}
}

func (executor *implicitMemberModelExecutor) invokeCells(function implicitMemberModelFunction, arguments []semanticabi.Cell) (semanticabi.Cell, error) {
	bindings := make([]semanticabi.ObjectID, len(arguments))
	for index, argument := range arguments {
		bindings[index] = mustImplicitMemberBinding(executor.heap, argument)
	}
	return executor.invoke(function, bindings)
}

func (executor *implicitMemberModelExecutor) invoke(function implicitMemberModelFunction, bindings []semanticabi.ObjectID) (result semanticabi.Cell, err error) {
	if uint32(len(bindings)) != function.ParameterCount {
		return semanticabi.Cell{}, fmt.Errorf("implicit-member model: function %d arity mismatch", function.ID)
	}
	registers := make([]semanticabi.Cell, function.RegisterCount)
	activation, err := makeCallableClosure(executor.heap, function.ID, bindings...)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	rootCells := make([]semanticabi.Cell, 1, len(bindings)+1)
	rootCells[0] = activation
	for _, binding := range bindings {
		value, valueErr := callableBindingValue(executor.heap, binding)
		if valueErr != nil {
			return semanticabi.Cell{}, valueErr
		}
		rootCells = append(rootCells, value)
	}
	root, err := executor.heap.Roots().Open(RootFrames, rootCells...)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if roots := uint64(len(executor.heap.EnumerateRoots())); roots > executor.stats.MaxEnumeratedRoots {
		executor.stats.MaxEnumeratedRoots = roots
	}
	defer func() {
		if closeErr := executor.heap.Roots().Close(root); err == nil {
			err = closeErr
		}
	}()
	code := executor.program.Instructions[function.InstructionStart : function.InstructionStart+function.InstructionCount]
	for _, instruction := range code {
		switch instruction.Opcode {
		case implicitModelLoadMember:
			receiver, loadErr := callableBindingValue(executor.heap, bindings[0])
			if loadErr != nil {
				return semanticabi.Cell{}, loadErr
			}
			registers[instruction.A], err = executor.loadField(receiver, instruction.B)
			executor.stats.Events = append(executor.stats.Events, implicitEventLoad)
		case implicitModelLoadParameter:
			registers[instruction.A], err = callableBindingValue(executor.heap, bindings[instruction.B])
		case implicitModelLoadConstant:
			registers[instruction.A] = indexModelInteger(uint64(instruction.B))
		case implicitModelAdd, implicitModelMultiply:
			left, leftErr := indexModelIntegerPayload(registers[instruction.B])
			right, rightErr := indexModelIntegerPayload(registers[instruction.C])
			if leftErr != nil {
				return semanticabi.Cell{}, leftErr
			}
			if rightErr != nil {
				return semanticabi.Cell{}, rightErr
			}
			if instruction.Opcode == implicitModelAdd {
				registers[instruction.A] = indexModelInteger(left + right)
				executor.stats.Events = append(executor.stats.Events, implicitEventAdd)
			} else {
				registers[instruction.A] = indexModelInteger(left * right)
			}
		case implicitModelInvokeUnaryParameter, implicitModelInvokeBinaryParameter:
			targetCell, targetErr := callableBindingValue(executor.heap, bindings[instruction.B])
			if targetErr != nil {
				return semanticabi.Cell{}, targetErr
			}
			target, targetErr := indexModelIntegerPayload(targetCell)
			if targetErr != nil {
				return semanticabi.Cell{}, targetErr
			}
			args := []semanticabi.Cell{registers[instruction.C]}
			if instruction.Opcode == implicitModelInvokeBinaryParameter {
				args = append(args, registers[instruction.D])
			}
			registers[instruction.A], err = invokeImplicitMemberCallback(uint32(target), args)
		case implicitModelStoreMember:
			receiver, loadErr := callableBindingValue(executor.heap, bindings[0])
			if loadErr != nil {
				return semanticabi.Cell{}, loadErr
			}
			err = executor.storeField(receiver, instruction.B, registers[instruction.A])
			executor.stats.Events = append(executor.stats.Events, implicitEventStore)
		case implicitModelReturn:
			return registers[instruction.A], nil
		default:
			return semanticabi.Cell{}, fmt.Errorf("implicit-member model: invalid opcode %d", instruction.Opcode)
		}
		if err != nil {
			return semanticabi.Cell{}, err
		}
		if err := executor.heap.Roots().Replace(root, append(rootCells, registers...)...); err != nil {
			return semanticabi.Cell{}, err
		}
	}
	return semanticabi.Cell{}, fmt.Errorf("implicit-member model: function %d did not return", function.ID)
}

func invokeImplicitMemberCallback(target uint32, arguments []semanticabi.Cell) (semanticabi.Cell, error) {
	values := make([]uint64, len(arguments))
	for index, argument := range arguments {
		value, err := indexModelIntegerPayload(argument)
		if err != nil {
			return semanticabi.Cell{}, err
		}
		values[index] = value
	}
	switch target {
	case implicitCallbackDouble:
		if len(values) == 1 {
			return indexModelInteger(values[0] * 2), nil
		}
	case implicitCallbackAdd:
		if len(values) == 2 {
			return indexModelInteger(values[0] + values[1]), nil
		}
	}
	return semanticabi.Cell{}, fmt.Errorf("implicit-member model: callback %d arity %d", target, len(values))
}

func (executor *implicitMemberModelExecutor) loadField(receiver semanticabi.Cell, memberID uint32) (semanticabi.Cell, error) {
	member, ok := executor.member(memberID)
	if !ok || member.Kind != implicitModelField {
		return semanticabi.Cell{}, fmt.Errorf("implicit-member model: invalid field member %d", memberID)
	}
	typeID, err := indexModelNominalType(executor.heap, receiver)
	if err != nil || typeID != member.ReceiverTypeID {
		return semanticabi.Cell{}, fmt.Errorf("implicit-member model: receiver type %d, want %d: %w", typeID, member.ReceiverTypeID, err)
	}
	executor.stats.MemberResolutions++
	return indexModelNominalField(executor.heap, receiver, member.FieldIndex)
}

func (executor *implicitMemberModelExecutor) storeField(receiver semanticabi.Cell, memberID uint32, value semanticabi.Cell) error {
	member, ok := executor.member(memberID)
	if !ok || member.Kind != implicitModelField {
		return fmt.Errorf("implicit-member model: invalid field member %d", memberID)
	}
	typeID, err := indexModelNominalType(executor.heap, receiver)
	if err != nil || typeID != member.ReceiverTypeID {
		return fmt.Errorf("implicit-member model: receiver type %d, want %d: %w", typeID, member.ReceiverTypeID, err)
	}
	executor.stats.MemberResolutions++
	return setIndexModelStateField(executor.heap, receiver, member.FieldIndex, value)
}

func mustImplicitMemberBinding(heap *Heap, value semanticabi.Cell) semanticabi.ObjectID {
	binding, err := allocate(heap, semanticabi.LayoutBindingCell, func(fields []FieldValue) error {
		if err := SetBytes(semanticabi.LayoutBindingCell, fields, "name", nil); err != nil {
			return err
		}
		return SetCells(semanticabi.LayoutBindingCell, fields, "value", value)
	})
	if err != nil {
		panic(err)
	}
	return binding
}

func (executor *implicitMemberModelExecutor) member(id uint32) (implicitMemberModelMember, bool) {
	for _, member := range executor.program.Members {
		if member.ID == id {
			return member, true
		}
	}
	return implicitMemberModelMember{}, false
}

func (executor *implicitMemberModelExecutor) function(id uint32) (implicitMemberModelFunction, bool) {
	for _, function := range executor.program.Functions {
		if function.ID == id {
			return function, true
		}
	}
	return implicitMemberModelFunction{}, false
}

func (executor *implicitMemberModelExecutor) site(id uint32) (implicitMemberModelSite, bool) {
	for _, site := range executor.program.Sites {
		if site.ID == id {
			return site, true
		}
	}
	return implicitMemberModelSite{}, false
}

func implicitMemberFeasibilityProgram() implicitMemberModelProgram {
	program := implicitMemberModelProgram{Members: []implicitMemberModelMember{
		{implicitMemberCounterValue, implicitTypeCounter, implicitModelField, 0, 0},
		{implicitMemberCounterInc, implicitTypeCounter, implicitModelMethod, 0, implicitFunctionCounterInc},
		{implicitMemberBoxValue, implicitTypeBox, implicitModelField, 0, 0},
		{implicitMemberBoxInc, implicitTypeBox, implicitModelMethod, 0, implicitFunctionBoxInc},
		{implicitMemberPairA, implicitTypePair, implicitModelField, 0, 0},
		{implicitMemberPairB, implicitTypePair, implicitModelField, 1, 0},
	}}
	addFunction := func(id, parameters, registers uint32, code ...implicitMemberModelInstruction) {
		start := uint32(len(program.Instructions))
		program.Instructions = append(program.Instructions, code...)
		program.Functions = append(program.Functions, implicitMemberModelFunction{id, parameters, registers, start, uint32(len(code))})
	}
	load := func(dst, member uint32) implicitMemberModelInstruction {
		return implicitMemberModelInstruction{Opcode: implicitModelLoadMember, A: dst, B: member}
	}
	param := func(dst, slot uint32) implicitMemberModelInstruction {
		return implicitMemberModelInstruction{Opcode: implicitModelLoadParameter, A: dst, B: slot}
	}
	constant := func(dst, value uint32) implicitMemberModelInstruction {
		return implicitMemberModelInstruction{Opcode: implicitModelLoadConstant, A: dst, B: value}
	}
	add := func(dst, left, right uint32) implicitMemberModelInstruction {
		return implicitMemberModelInstruction{Opcode: implicitModelAdd, A: dst, B: left, C: right}
	}
	multiply := func(dst, left, right uint32) implicitMemberModelInstruction {
		return implicitMemberModelInstruction{Opcode: implicitModelMultiply, A: dst, B: left, C: right}
	}
	ret := func(register uint32) implicitMemberModelInstruction {
		return implicitMemberModelInstruction{Opcode: implicitModelReturn, A: register}
	}
	for _, current := range []struct{ id, member uint32 }{{implicitFunctionCounterInc, implicitMemberCounterValue}, {implicitFunctionBoxInc, implicitMemberBoxValue}} {
		addFunction(current.id, 1, 3, load(0, current.member), constant(1, 1), add(2, 0, 1), ret(2))
	}
	addFunction(implicitFunctionMap, 2, 2,
		load(0, implicitMemberBoxValue),
		implicitMemberModelInstruction{Opcode: implicitModelInvokeUnaryParameter, A: 1, B: 1, C: 0}, ret(1))
	addFunction(implicitFunctionCombine, 3, 3,
		load(0, implicitMemberBoxValue), param(1, 1),
		implicitMemberModelInstruction{Opcode: implicitModelInvokeBinaryParameter, A: 2, B: 2, C: 0, D: 1}, ret(2))
	addFunction(implicitFunctionAdd, 2, 3,
		load(0, implicitMemberBoxValue), param(1, 1), add(2, 0, 1), ret(2))
	addFunction(implicitFunctionBump, 1, 3,
		load(0, implicitMemberBoxValue), constant(1, 1), add(2, 0, 1),
		implicitMemberModelInstruction{Opcode: implicitModelStoreMember, A: 2, B: implicitMemberBoxValue},
		load(0, implicitMemberBoxValue), ret(0))
	addFunction(implicitFunctionScale, 2, 3,
		load(0, implicitMemberBoxValue), param(1, 1), multiply(2, 0, 1), ret(2))
	addFunction(implicitFunctionDescribe, 1, 1, load(0, implicitMemberBoxValue), ret(0))
	addFunction(implicitFunctionPairSum, 1, 3,
		load(0, implicitMemberPairA), load(1, implicitMemberPairB), add(2, 0, 1), ret(2))
	program.Sites = []implicitMemberModelSite{
		{implicitSiteMethodCall, implicitModelFirstParameter, implicitTypeCounter, implicitFunctionCounterInc, 0, 0},
		{implicitSitePipeSubject, implicitModelPipeSubject, implicitTypeBox, 0, implicitMemberBoxInc, 0},
		{implicitSiteMap, implicitModelFirstParameter, implicitTypeBox, implicitFunctionMap, 0, 0},
		{implicitSiteCombine, implicitModelFirstParameter, implicitTypeBox, implicitFunctionCombine, 0, 0},
		{implicitSitePartialAdd, implicitModelFirstParameter, implicitTypeBox, implicitFunctionAdd, 0, 0},
		{implicitSiteBump, implicitModelFirstParameter, implicitTypeBox, implicitFunctionBump, 0, 0},
		{implicitSiteScale, implicitModelFirstParameter, implicitTypeBox, implicitFunctionScale, 0, 0},
		{implicitSiteDescribe, implicitModelFirstParameter, implicitTypeBox, implicitFunctionDescribe, 0, 0},
		{implicitSiteIteratorAdjacentSum, implicitModelFirstParameter, implicitTypePair, implicitFunctionPairSum, 0, implicitSiteFlagIteratorAdjacent},
		{implicitSiteDynamic, implicitModelFirstParameter, 0, 0, 0, implicitSiteFlagDynamic},
	}
	return program
}
