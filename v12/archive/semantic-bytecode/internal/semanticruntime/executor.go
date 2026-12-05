package semanticruntime

import (
	"fmt"
	"math"
	"strings"

	"able/interpreter-go/internal/semanticabi"
)

// HostServices is the declared scalar host boundary available to an Executor.
// No Able value or shared identity crosses this boundary.
type HostServices struct {
	Print               func(string)
	Hypot               func(float64, float64) float64
	ReadLinesPrefixText func(string, int32) ([]byte, error)
	Effect              EffectHandler
}

type ExecutionStats struct {
	Instructions      uint64
	FunctionCalls     uint64
	OrdinaryCrossings uint64
	HostCrossings     uint64
	Collections       uint64
	WideArenaValues   uint64
	WideMaterialized  uint64
	WideCollections   uint64
	WidePeakSlots     uint64
	NominalObjects    uint64
	ArrayObjects      uint64
	OtherObjects      uint64
}

type executableCode struct {
	image             *semanticabi.Image
	instructions      []executableInstruction
	preparedConstants []executionValue
	closures          []*executableCode
	callables         []uint32
	blockStart        []int
	blockEnd          []int
	maxArgs           int
	framePool         []*executionFrame
}

type executableCallable struct {
	code         *executableCode
	captureNames []string
	generator    bool
}

type executableInstruction struct {
	opcode      uint16
	operands    []uint32
	source      uint32
	name        string
	typeName    string
	packageName string
	dispatch    callDispatch
	second      callDispatch
	closure     *executableCode
	callable    uint32
	effectKind  EffectKind
	resultKnown bool
	upcast      uint32
	resultAux   uint32
}

type callDispatch struct {
	builtin           string
	function          uint32
	member            string
	dropReceiver      bool
	interfaceDispatch bool
	interfaceUpcasts  []uint32
}

type executionFrame struct {
	code          *executableCode
	registers     []executionValue
	bindings      []semanticabi.ObjectID
	captures      []semanticabi.ObjectID
	arguments     []executionValue
	patternValues []executionValue
	patternSite   uint32
	patternClause uint32
	patternReady  bool
	liveBindings  int
}

// Executor is an opt-in whole-instance evaluator. Construction decodes and
// resolves the entire reachable execution surface before Execute mutates the
// instance.
type Executor struct {
	instance             *Instance
	program              *semanticabi.ProgramImage
	hosts                HostServices
	functions            []*executableCode
	callables            []executableCallable
	compiling            map[uint32]bool
	initializers         []*executableCode
	globals              []semanticabi.Cell
	globalSet            []bool
	globalByKey          map[globalLookupKey]uint32
	definitions          map[string][]uint32
	nominalOwners        map[string]string
	nominalMembers       map[nominalMemberKey]nominalMemberResolution
	lateMembers          map[nominalMemberKey]nominalMemberResolution
	errorTypes           map[uint32]bool
	errorMessages        map[uint32]uint32
	defObjects           map[uint32]semanticabi.ObjectID
	interfaceDefinitions map[uint32]semanticabi.Cell
	frames               []*executionFrame
	frameRoot            uint64
	rootCells            []semanticabi.Cell
	wideArena            []wideChunk
	wideChunkMarks       []bool
	wideCurrent          int
	globalRoot           RootID
	stats                ExecutionStats
	allocations          uint64
	collectionDeferrals  uint32
	scheduler            *semanticScheduler
	programArguments     *attachedProgramArguments
	structLiterals       map[string]*structLiteralPlan
	started              bool
}

func NewExecutor(instance *Instance, hosts HostServices) (*Executor, error) {
	if instance == nil {
		return nil, fmt.Errorf("semanticruntime: nil semantic instance")
	}
	program, err := instance.frozenProgramImage()
	if err != nil {
		return nil, err
	}
	executor := &Executor{
		instance: instance, program: program, hosts: hosts,
		functions:            make([]*executableCode, len(program.Functions)),
		compiling:            make(map[uint32]bool),
		globals:              make([]semanticabi.Cell, len(program.Globals)),
		globalSet:            make([]bool, len(program.Globals)),
		globalByKey:          make(map[globalLookupKey]uint32),
		definitions:          make(map[string][]uint32),
		errorTypes:           make(map[uint32]bool),
		errorMessages:        make(map[uint32]uint32),
		structLiterals:       make(map[string]*structLiteralPlan),
		defObjects:           make(map[uint32]semanticabi.ObjectID),
		interfaceDefinitions: make(map[uint32]semanticabi.Cell),
	}
	if executor.hosts.Hypot == nil {
		executor.hosts.Hypot = func(left, right float64) float64 {
			return math.Sqrt(left*left + right*right)
		}
	}
	if executor.hosts.ReadLinesPrefixText == nil {
		executor.hosts.ReadLinesPrefixText = readLinesPrefixText
	}
	executor.indexNominalProgram()
	executor.indexLateMemberProgram()
	if err := executor.indexProgram(); err != nil {
		return nil, err
	}
	if err := executor.compileProgram(); err != nil {
		return nil, fmt.Errorf("semanticruntime: executor preflight: %w", err)
	}
	executor.programArguments, err = attachProgramArguments(instance.Heap(), instance.arguments)
	if err != nil {
		return nil, err
	}
	return executor, nil
}

func (executor *Executor) Execute() (ExecutionStats, error) {
	if executor == nil || executor.started {
		return ExecutionStats{}, fmt.Errorf("semanticruntime: executor already started")
	}
	if executor.programArguments == nil || executor.programArguments.closed {
		return ExecutionStats{}, fmt.Errorf("semanticruntime: executor program arguments are closed")
	}
	executor.started = true
	root, err := executor.instance.Roots().Open(RootGlobals)
	if err != nil {
		_ = executor.programArguments.close()
		return ExecutionStats{}, err
	}
	executor.globalRoot = root
	executor.frameRoot = executor.instance.Heap().OpenRootFrame()
	defer func() {
		if executor.scheduler != nil {
			executor.scheduler.release()
		}
		_ = executor.instance.Heap().CloseRootFrame(executor.frameRoot)
		executor.frameRoot = 0
		_ = executor.instance.Roots().Close(root)
		executor.globalRoot = 0
		_ = executor.programArguments.close()
	}()
	for index, code := range executor.initializers {
		result, err := executor.runCode(code, nil, nil)
		if err != nil {
			return executor.stats, fmt.Errorf("initializer %d: %w", index, err)
		}
		global := executor.program.Initializers[index].Global
		if global != semanticabi.NoIndex {
			resultCell, materializeErr := executor.materializeValue(result)
			if materializeErr != nil {
				return executor.stats, materializeErr
			}
			result = executionCell(resultCell)
			executor.globals[global] = result.cell
			executor.globalSet[global] = true
			if err := executor.refreshGlobalRoots(); err != nil {
				return executor.stats, err
			}
		}
	}
	entry := semanticabi.NoIndex
	for index, function := range executor.program.Functions {
		if function.Flags&semanticabi.ProgramFunctionReachable != 0 &&
			executor.symbol(function.QualifiedName) == "main" {
			entry = uint32(index)
			break
		}
	}
	if entry == semanticabi.NoIndex {
		return executor.stats, fmt.Errorf("semanticruntime: reachable main function is missing")
	}
	_, err = executor.callFunction(entry, nil)
	return executor.stats, err
}

// Close releases a prepared executor that will not be started. Execute closes
// the same pinned owner during normal or failed execution.
func (executor *Executor) Close() error {
	if executor == nil || executor.started || executor.programArguments == nil {
		return fmt.Errorf("semanticruntime: executor cannot be closed")
	}
	return executor.programArguments.close()
}

func (executor *Executor) effectScheduler() *semanticScheduler {
	if executor.scheduler == nil {
		executor.scheduler = newSemanticScheduler(executor)
	}
	return executor.scheduler
}

func (executor *Executor) indexProgram() error {
	for index, global := range executor.program.Globals {
		key := globalLookupKey{
			packageName: executor.symbol(global.Package),
			name:        executor.symbol(global.Name),
		}
		executor.globalByKey[key] = uint32(index)
	}
	for index, definition := range executor.program.Definitions {
		name := baseTypeName(executor.symbol(definition.Name))
		executor.definitions[name] = append(executor.definitions[name], uint32(index))
	}
	for _, definition := range executor.program.Definitions {
		if definition.Kind != semanticabi.ProgramDefinitionImplementation ||
			definition.TargetType == semanticabi.NoIndex {
			continue
		}
		for memberIndex := definition.MemberStart; memberIndex < definition.MemberStart+definition.MemberCount; memberIndex++ {
			member := executor.program.DefinitionMembers[memberIndex]
			if member.Kind == semanticabi.ProgramDefinitionMemberImplementationInterface &&
				baseTypeName(executor.symbol(member.Name)) == "Error" {
				target := executor.symbol(executor.program.Types[definition.TargetType].Name)
				targetDefinition, err := executor.indexErrorTarget(
					definition.Package,
					target,
				)
				if err != nil {
					return err
				}
				for methodIndex := definition.MemberStart; methodIndex < definition.MemberStart+definition.MemberCount; methodIndex++ {
					method := executor.program.DefinitionMembers[methodIndex]
					if method.Kind == semanticabi.ProgramDefinitionMemberMethod &&
						executor.symbol(method.Name) == "message" &&
						method.Function != semanticabi.NoIndex {
						executor.errorMessages[targetDefinition] = method.Function
						break
					}
				}
				break
			}
		}
	}
	return nil
}

func (executor *Executor) indexErrorTarget(
	packageID uint32,
	target string,
) (uint32, error) {
	candidates := executor.definitions[baseTypeName(target)]
	var samePackage []uint32
	for _, candidate := range candidates {
		definition := executor.program.Definitions[candidate]
		if definition.Kind != semanticabi.ProgramDefinitionStruct &&
			definition.Kind != semanticabi.ProgramDefinitionUnion {
			continue
		}
		if definition.Package == packageID {
			samePackage = append(samePackage, candidate)
		}
	}
	switch len(samePackage) {
	case 1:
		executor.errorTypes[samePackage[0]] = true
		return samePackage[0], nil
	case 0:
		var nominal []uint32
		for _, candidate := range candidates {
			kind := executor.program.Definitions[candidate].Kind
			if kind == semanticabi.ProgramDefinitionStruct ||
				kind == semanticabi.ProgramDefinitionUnion {
				nominal = append(nominal, candidate)
			}
		}
		if len(nominal) == 1 {
			executor.errorTypes[nominal[0]] = true
			return nominal[0], nil
		}
	}
	return 0, fmt.Errorf(
		"semanticruntime: Error implementation target %s is ambiguous",
		target,
	)
}

func (executor *Executor) compileProgram() error {
	for index, function := range executor.program.Functions {
		if function.Flags&semanticabi.ProgramFunctionReachable == 0 {
			continue
		}
		if err := executor.compileFunction(uint32(index)); err != nil {
			return err
		}
	}
	for _, function := range executor.errorMessages {
		if err := executor.compileFunction(function); err != nil {
			return fmt.Errorf("Error.message preflight: %w", err)
		}
	}
	executor.initializers = make([]*executableCode, len(executor.program.Initializers))
	for index, initializer := range executor.program.Initializers {
		code, err := executor.compileCode(initializer.Code, semanticabi.NoIndex, uint32(index))
		if err != nil {
			return fmt.Errorf("initializer %d: %w", index, err)
		}
		executor.initializers[index] = code
	}
	return nil
}

func (executor *Executor) compileFunction(function uint32) error {
	if int(function) >= len(executor.program.Functions) {
		return fmt.Errorf("function %d is outside program", function)
	}
	if executor.functions[function] != nil || executor.compiling[function] {
		return nil
	}
	record := executor.program.Functions[function]
	if record.Flags&semanticabi.ProgramFunctionFlowValidated == 0 {
		return fmt.Errorf("function %s is not flow validated", executor.symbol(record.QualifiedName))
	}
	executor.compiling[function] = true
	code, err := executor.compileCode(record.Code, function, semanticabi.NoIndex)
	delete(executor.compiling, function)
	if err != nil {
		return fmt.Errorf("function %s: %w", executor.symbol(record.QualifiedName), err)
	}
	executor.functions[function] = code
	return nil
}

func (executor *Executor) compileCode(encoded []byte, caller, initializer uint32) (*executableCode, error) {
	image, err := semanticabi.Decode(encoded)
	if err != nil {
		return nil, err
	}
	if len(image.Functions) != 1 {
		return nil, fmt.Errorf("code image has %d functions", len(image.Functions))
	}
	code := &executableCode{
		image:             image,
		preparedConstants: preparePrimitiveConstants(image.Constants),
		blockStart:        make([]int, image.Functions[0].BlockCount),
		blockEnd:          make([]int, image.Functions[0].BlockCount),
	}
	for index := range code.blockStart {
		code.blockStart[index] = -1
	}
	for index, instruction := range image.Instructions {
		if !m3Opcode(instruction.Opcode) {
			descriptor, _ := semanticabi.OpByCode(instruction.Opcode)
			return nil, fmt.Errorf("unsupported opcode %s", descriptor.Name)
		}
		block := int(instruction.Block)
		if block < 0 || block >= len(code.blockStart) {
			return nil, fmt.Errorf("instruction block %d is outside image", block)
		}
		if code.blockStart[block] < 0 {
			code.blockStart[block] = index
		}
		code.blockEnd[block] = index + 1
		switch instruction.Opcode {
		case semanticabi.OpInvoke, semanticabi.OpInvokeValue:
			code.maxArgs = max(code.maxArgs, len(instruction.Operands)-3)
		case semanticabi.OpIndexValue:
			code.maxArgs = max(code.maxArgs, 2)
		case semanticabi.OpIndexAssign:
			code.maxArgs = max(code.maxArgs, 3)
		case semanticabi.OpHostEffectResume:
			code.maxArgs = max(code.maxArgs, len(instruction.Operands)-4)
		case semanticabi.OpSpawnResume:
			code.maxArgs = max(code.maxArgs, len(instruction.Operands)-5)
		}
	}
	for block, start := range code.blockStart {
		if start < 0 {
			return nil, fmt.Errorf("block %d is empty", block)
		}
	}
	code.closures = make([]*executableCode, len(image.Closures))
	for index, encoded := range image.Closures {
		closure, closureErr := executor.compileCode(encoded, caller, initializer)
		if closureErr != nil {
			return nil, fmt.Errorf("closure %d: %w", index, closureErr)
		}
		code.closures[index] = closure
	}
	code.callables = make([]uint32, len(image.Callables))
	for index, record := range image.Callables {
		callableCode, callableErr := executor.compileCode(record.Code, caller, initializer)
		if callableErr != nil {
			return nil, fmt.Errorf("callable %d: %w", index, callableErr)
		}
		callableID := uint32(len(executor.callables))
		names := make([]string, len(record.CaptureNames))
		for capture, name := range record.CaptureNames {
			names[capture] = image.Strings[name]
		}
		executor.callables = append(executor.callables, executableCallable{
			code: callableCode, captureNames: names,
			generator: record.Flags&semanticabi.CallableFlagGenerator != 0,
		})
		code.callables[index] = callableID
	}
	code.instructions = make([]executableInstruction, len(image.Instructions))
	for index, instruction := range image.Instructions {
		operands := instruction.Operands
		predecoded := executableInstruction{
			opcode: instruction.Opcode, operands: operands, source: instruction.Source,
			dispatch: callDispatch{function: semanticabi.NoIndex},
			second:   callDispatch{function: semanticabi.NoIndex},
		}
		switch instruction.Opcode {
		case semanticabi.OpLoadGlobal:
			predecoded.name = image.Strings[operands[2]]
			predecoded.packageName = image.Strings[image.Packages[0].Name]
		case semanticabi.OpUnaryValue:
			predecoded.name = image.Strings[operands[2]]
			predecoded.typeName = code.typeName(operands[1])
			resultAux := predecodePrimitiveResultAux(predecoded.typeName)
			predecoded.resultAux = resultAux.aux
			predecoded.resultKnown = resultAux.known
		case semanticabi.OpBinaryValue:
			predecoded.name = image.Strings[operands[2]]
			predecoded.typeName = code.typeName(operands[1])
			leftType := code.typeName(
				image.RegisterTypes[image.Functions[0].RegisterStart+
					operands[3]],
			)
			if method := binaryProtocolMethod(predecoded.name); method != "" {
				if function, ok := executor.staticNominalMember(
					leftType,
					method,
				); ok {
					if err := executor.compileFunction(function); err != nil {
						return nil, err
					}
					predecoded.dispatch.function = function
				}
			}
			if predecoded.dispatch.function == semanticabi.NoIndex &&
				!isComparison(predecoded.name) {
				resultAux := predecodePrimitiveResultAux(predecoded.typeName)
				predecoded.resultAux = resultAux.aux
				predecoded.resultKnown = resultAux.known
			}
		case semanticabi.OpCastValue:
			predecoded.typeName = code.typeName(operands[1])
		case semanticabi.OpGetMemberValue:
			predecoded.name = image.Strings[operands[3]]
		case semanticabi.OpInvoke:
			predecoded.typeName = code.typeName(operands[2])
			predecoded.dispatch, err = executor.resolveCallTarget(
				image, image.CallTargets[operands[1]], caller, initializer,
				instruction.Source,
			)
			if err != nil {
				return nil, err
			}
		case semanticabi.OpIndexValue:
			predecoded.typeName = code.typeName(operands[2])
			predecoded.dispatch, err = executor.resolveCallTarget(
				image, image.CallTargets[operands[1]], caller, initializer,
				instruction.Source,
			)
			if err != nil {
				return nil, err
			}
		case semanticabi.OpIndexAssign:
			predecoded.typeName = code.typeName(operands[3])
			predecoded.name = image.Strings[operands[4]]
			predecoded.dispatch, err = executor.resolveCallTarget(
				image, image.CallTargets[operands[1]], caller, initializer,
				instruction.Source,
			)
			if err != nil {
				return nil, err
			}
			predecoded.second, err = executor.resolveCallTarget(
				image, image.CallTargets[operands[2]], caller, initializer,
				instruction.Source,
			)
			if err != nil {
				return nil, err
			}
		case semanticabi.OpPropagateValue:
			predecoded.typeName = code.typeName(operands[1])
		case semanticabi.OpMakeClosure, semanticabi.OpMakeIterator:
			predecoded.typeName = code.typeName(operands[2])
			predecoded.callable = code.callables[operands[1]]
		case semanticabi.OpLoadCapture:
			predecoded.typeName = code.typeName(operands[1])
		case semanticabi.OpInvokeValue:
			predecoded.typeName = code.typeName(operands[2])
		case semanticabi.OpIteratorNext:
			predecoded.typeName = code.typeName(operands[2])
		case semanticabi.OpInvokeEnsure, semanticabi.OpInvokeRescue:
			predecoded.typeName = code.typeName(operands[1])
		case semanticabi.OpTypeTest:
			predecoded.typeName = code.typeName(operands[2])
		case semanticabi.OpInterfaceUpcast:
			predecoded.typeName = code.typeName(operands[1])
			upcast, upcastErr := executor.programUpcast(
				caller,
				initializer,
				operands[3],
			)
			if upcastErr != nil {
				return nil, upcastErr
			}
			predecoded.upcast = upcast
			record := executor.program.Upcasts[upcast]
			for method := record.MethodStart; method < record.MethodStart+record.MethodCount; method++ {
				if executor.program.UpcastMethods[method].Flags&
					semanticabi.ProgramUpcastMethodBuiltin != 0 {
					continue
				}
				if err := executor.compileFunction(
					executor.program.UpcastMethods[method].Function,
				); err != nil {
					return nil, err
				}
			}
		case semanticabi.OpHostEffectResume:
			capability := image.Capabilities[operands[1]]
			predecoded.name = image.Strings[capability.Name]
			predecoded.effectKind = EffectKind(capability.EffectKind)
		case semanticabi.OpSpawnResume:
			capability := image.Capabilities[operands[1]]
			predecoded.name = image.Strings[capability.Name]
			predecoded.effectKind = EffectKind(capability.EffectKind)
			predecoded.closure = code.closures[operands[4]]
		}
		code.instructions[index] = predecoded
	}
	return code, nil
}

func m3Opcode(opcode uint16) bool {
	switch opcode {
	case semanticabi.OpLoadConst, semanticabi.OpLoadGlobal,
		semanticabi.OpMoveValue, semanticabi.OpUnaryValue,
		semanticabi.OpBinaryValue, semanticabi.OpCastValue,
		semanticabi.OpGetMemberValue, semanticabi.OpInvoke,
		semanticabi.OpTypeTest, semanticabi.OpJump, semanticabi.OpBranch,
		semanticabi.OpReturnValue, semanticabi.OpRaiseValue,
		semanticabi.OpMatchFail, semanticabi.OpHostEffectResume,
		semanticabi.OpSpawnResume, semanticabi.OpMakeClosure,
		semanticabi.OpLoadCapture, semanticabi.OpStoreCapture,
		semanticabi.OpInvokeValue, semanticabi.OpIteratorNext,
		semanticabi.OpInvokeEnsure, semanticabi.OpInvokeRescue,
		semanticabi.OpIndexValue, semanticabi.OpIndexAssign,
		semanticabi.OpPropagateValue, semanticabi.OpPatternTest,
		semanticabi.OpPatternBind, semanticabi.OpInterfaceUpcast,
		semanticabi.OpMakeIterator, semanticabi.OpGeneratorYield,
		semanticabi.OpGeneratorStop, semanticabi.OpPatternMismatch:
		return true
	default:
		return false
	}
}

func (executor *Executor) symbol(index uint32) string {
	if index == semanticabi.NoIndex || int(index) >= len(executor.program.Strings) {
		return ""
	}
	return executor.program.Strings[index]
}

func baseTypeName(name string) string {
	name = strings.TrimSpace(name)
	if index := strings.IndexByte(name, '<'); index >= 0 {
		name = name[:index]
	}
	if index := strings.LastIndexByte(name, '.'); index >= 0 {
		name = name[index+1:]
	}
	return name
}
