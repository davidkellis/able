package flow

import (
	"fmt"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

type Coverage struct {
	Function     string
	ASTNodes     int
	Instructions int
	Registers    int
	Blocks       int
	CallTargets  int
	HostEffects  []string
	ASTFallbacks int
	Unsupported  []string
}

type Options struct {
	// HostFunctions contains resolved fully-qualified extern/native function
	// names and their return types. It is semantic input, not name inference.
	HostFunctions map[string]string
	// HostEffects declares non-native structured effects. Their payloads are
	// still restricted by the semantic host-boundary contract.
	HostEffects map[string]HostEffectSpec
	// Captures describes the lexical BindingCells supplied when lowering a
	// nested callable. Ordinary top-level functions leave this empty.
	Captures []CaptureSpec
	// GeneratorBinding marks a nested flow function as a resumable iterator
	// body and names its source-level generator controller.
	GeneratorBinding string
	// PlaceholderParameters names the synthetic parameters of one placeholder
	// callable body. Ordinary functions and explicit lambdas leave this empty.
	PlaceholderParameters []string
	// ImplicitReceiverType inserts parameter zero for fn #method declarations.
	// Ordinary functions derive #member's receiver from their declared first
	// parameter and leave this empty.
	ImplicitReceiverType string
	// InterfaceTypes is the whole-program catalogue of interface base names.
	// It authorizes only an explicit InterfaceUpcast instruction; conformance
	// and method selection remain whole-program preflight decisions.
	InterfaceTypes map[string]bool
	// UnionTypes contains checked whole-program union definitions keyed by
	// canonical base name. Local definitions take precedence.
	UnionTypes map[string]UnionTypeSpec
	// InterfaceConformances maps interface base names to checked concrete
	// target type expressions. It is used only to freeze interface variants of
	// a union; ordinary interface upcasts keep their existing dictionaries.
	InterfaceConformances map[string][]string
	// CheckedPrimitiveLiteralTypes contains whole-program typechecker facts for
	// unsuffixed integer literal nodes. Flow lowering consumes only recognized
	// native integer and float carriers and rejects malformed supplied facts.
	CheckedPrimitiveLiteralTypes map[ast.Expression]string
}

type UnionTypeSpec struct {
	Parameters []string
	Members    []string
}

type CaptureSpec struct {
	Name string
	Type string
}

type HostEffectSpec struct {
	ReturnType string
	EffectKind semanticabi.ProgramEffectKind
}

func (coverage Coverage) Complete() bool {
	return coverage.ASTNodes > 0 && coverage.Instructions > 0 && coverage.Registers > 0 &&
		coverage.Blocks > 0 && coverage.ASTFallbacks == 0 && len(coverage.Unsupported) == 0
}

type block struct {
	id           uint32
	instructions []semanticabi.Instruction
	terminated   bool
}

type binding struct {
	register uint32
	typeID   uint32
	capture  uint32
	captured bool
}

type loopTarget struct {
	continueBlock  uint32
	breakBlock     uint32
	resultRegister uint32
}

type lowerer struct {
	module                       *ast.Module
	function                     *ast.FunctionDefinition
	functionName                 string
	packageName                  string
	image                        *semanticabi.Image
	blocks                       []*block
	current                      uint32
	scopes                       []map[string]binding
	loops                        []loopTarget
	registerTypes                []uint32
	tables                       tableBuilder
	imports                      map[string]string
	localReturns                 map[string]string
	globalTypes                  map[string]string
	typeAliases                  map[string]string
	hostFunctions                map[string]string
	hostEffects                  map[string]HostEffectSpec
	captures                     []CaptureSpec
	reassigned                   map[string]bool
	interfaceTypes               map[string]bool
	unionTypes                   map[string]UnionTypeSpec
	unionAliases                 map[string]unionAliasSpec
	interfaceConformances        map[string][]string
	checkedPrimitiveLiteralTypes map[ast.Expression]string
	interfaceUpcasts             uint32
	generatorBinding             string
	placeholderParameters        []string
	implicitReceiver             *binding
	parameterCount               uint32
	declaredVoid                 bool
	rootSource                   uint32
	coverage                     Coverage
}

func LowerFunction(module *ast.Module, functionName, sourcePath string, programID uint64) (*semanticabi.Image, Coverage, error) {
	return LowerFunctionWithOptions(module, functionName, sourcePath, programID, Options{})
}

func LowerFunctionWithOptions(module *ast.Module, functionName, sourcePath string, programID uint64, options Options) (*semanticabi.Image, Coverage, error) {
	if module == nil {
		return nil, Coverage{}, fmt.Errorf("semanticabi flow: nil module")
	}
	if functionName == "" || sourcePath == "" || programID == 0 {
		return nil, Coverage{}, fmt.Errorf("semanticabi flow: function, source path, and nonzero program id are required")
	}
	function := findFunction(module, functionName)
	if function == nil {
		return nil, Coverage{}, fmt.Errorf("semanticabi flow: function %q not found", functionName)
	}
	typeAliases := collectTypeAliases(module)
	lower := &lowerer{
		module:         module,
		function:       function,
		functionName:   functionName,
		packageName:    modulePackageName(module),
		image:          &semanticabi.Image{Header: semanticabi.CurrentHeader(programID)},
		imports:        collectImports(module),
		localReturns:   collectFunctionReturns(module, typeAliases),
		globalTypes:    collectGlobalTypes(module, typeAliases),
		typeAliases:    typeAliases,
		hostFunctions:  copyStringMap(options.HostFunctions),
		hostEffects:    copyHostEffects(options.HostEffects),
		captures:       append([]CaptureSpec(nil), options.Captures...),
		reassigned:     collectReassignedBindings(function),
		interfaceTypes: collectInterfaceTypes(module, options.InterfaceTypes),
		unionTypes:     collectUnionTypeSpecs(module, options.UnionTypes),
		unionAliases:   collectUnionAliasSpecs(module),
		interfaceConformances: collectInterfaceConformances(
			module,
			options.InterfaceConformances,
		),
		checkedPrimitiveLiteralTypes: options.CheckedPrimitiveLiteralTypes,
		generatorBinding:             options.GeneratorBinding,
		placeholderParameters:        append([]string(nil), options.PlaceholderParameters...),
		declaredVoid: normalizeTypeAlias(
			typeNameOrDynamic(function.ReturnType), typeAliases, make(map[string]bool),
		) == "void",
		coverage: Coverage{Function: functionName, HostEffects: make([]string, 0)},
	}
	lower.tables.init(lower.image, sourcePath)
	if err := lower.auditASTCoverage(function); err != nil {
		return nil, lower.coverage, err
	}
	rootSource, err := lower.tables.source(function, semanticabi.NoIndex)
	if err != nil {
		return nil, lower.coverage, err
	}
	lower.rootSource = rootSource
	lower.newBlock()
	lower.pushScope()
	if options.ImplicitReceiverType != "" {
		typeID := lower.tables.typeIndex(options.ImplicitReceiverType)
		receiver := binding{register: lower.newRegister(typeID), typeID: typeID}
		lower.implicitReceiver = &receiver
		lower.parameterCount++
	}
	for _, parameter := range function.Params {
		name, ok := patternBindingName(parameter.Name)
		if !ok {
			return nil, lower.coverage, fmt.Errorf("semanticabi flow: unsupported parameter pattern %s", parameter.Name.NodeType())
		}
		typeID := lower.tables.typeIndex(lower.normalizedTypeName(parameter.ParamType))
		register := lower.newRegister(typeID)
		value := binding{register: register, typeID: typeID}
		lower.bind(name, value)
		if lower.implicitReceiver == nil && lower.parameterCount == 0 {
			receiver := value
			lower.implicitReceiver = &receiver
		}
		lower.parameterCount++
	}
	for index, capture := range lower.captures {
		typeID := lower.tables.typeIndex(capture.Type)
		register := lower.newRegister(typeID)
		lower.bind(capture.Name, binding{
			register: register, typeID: typeID,
			capture: uint32(index), captured: true,
		})
		if err := lower.emit(
			function,
			semanticabi.OpLoadCapture,
			register,
			typeID,
			uint32(index),
		); err != nil {
			return nil, lower.coverage, err
		}
	}
	result, hasResult, err := lower.lowerBlock(function.Body)
	if err != nil {
		return nil, lower.coverage, err
	}
	if !lower.currentBlock().terminated {
		if lower.declaredVoid || !hasResult {
			result, err = lower.emitVoid(function)
			if err != nil {
				return nil, lower.coverage, err
			}
		}
		if err := lower.emit(function, semanticabi.OpReturnValue, result); err != nil {
			return nil, lower.coverage, err
		}
	}
	lower.popScope()
	if err := lower.finish(rootSource); err != nil {
		return nil, lower.coverage, err
	}
	return lower.image, lower.coverage, nil
}

func collectReassignedBindings(function *ast.FunctionDefinition) map[string]bool {
	counts := make(map[string]int)
	ast.Walk(function.Body, func(node ast.Node) bool {
		assignment, ok := node.(*ast.AssignmentExpression)
		if !ok {
			return true
		}
		name, _, ok := assignmentTargetInfo(assignment.Left)
		if ok {
			counts[name]++
		}
		return true
	})
	result := make(map[string]bool)
	for name, count := range counts {
		if count > 1 {
			result[name] = true
		}
	}
	return result
}

func copyStringMap(source map[string]string) map[string]string {
	result := make(map[string]string, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func copyHostEffects(source map[string]HostEffectSpec) map[string]HostEffectSpec {
	result := make(map[string]HostEffectSpec, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func (lower *lowerer) finish(rootSource uint32) error {
	for _, current := range lower.blocks {
		if len(current.instructions) == 0 {
			return fmt.Errorf("semanticabi flow: block %d is empty", current.id)
		}
		lower.image.Instructions = append(lower.image.Instructions, current.instructions...)
	}
	lower.image.RegisterTypes = append(lower.image.RegisterTypes, lower.registerTypes...)
	packageSymbol := lower.tables.symbol(lower.packageName)
	functionSymbol := lower.tables.symbol(lower.functionName)
	lower.image.Packages = []semanticabi.PackageRecord{{Name: packageSymbol, FunctionCount: 1}}
	flags := semanticabi.FunctionFlagShadowEligible | semanticabi.FunctionFlagFlowValidated
	if lower.generatorBinding != "" {
		flags |= semanticabi.FunctionFlagGenerator
	}
	lower.image.Functions = []semanticabi.FunctionRecord{{
		Name: functionSymbol, Package: 0, Source: rootSource,
		ParameterCount: lower.parameterCount,
		CaptureCount:   uint32(len(lower.captures)), RegisterStart: 0,
		RegisterCount: uint32(len(lower.registerTypes)), BlockCount: uint32(len(lower.blocks)),
		InstructionCount: uint32(len(lower.image.Instructions)),
		Flags:            flags,
	}}
	lower.coverage.Instructions = len(lower.image.Instructions)
	lower.coverage.Registers = len(lower.registerTypes)
	lower.coverage.Blocks = len(lower.blocks)
	lower.coverage.CallTargets = len(lower.image.CallTargets)
	if err := lower.freezeUnionInjections(); err != nil {
		return err
	}
	if !lower.coverage.Complete() {
		return fmt.Errorf("semanticabi flow: function %q did not satisfy complete coverage", lower.functionName)
	}
	return semanticabi.Validate(lower.image)
}

func (lower *lowerer) newBlock() uint32 {
	id := uint32(len(lower.blocks))
	lower.blocks = append(lower.blocks, &block{id: id})
	lower.current = id
	return id
}

func (lower *lowerer) setCurrent(id uint32) { lower.current = id }

func (lower *lowerer) currentBlock() *block { return lower.blocks[lower.current] }

func (lower *lowerer) nextInterfaceUpcastSite() uint32 {
	site := lower.interfaceUpcasts
	lower.interfaceUpcasts++
	return site
}

func (lower *lowerer) emit(node ast.Node, opcode uint16, operands ...uint32) error {
	return lower.emitTo(lower.current, node, opcode, operands...)
}

func (lower *lowerer) emitTo(blockID uint32, node ast.Node, opcode uint16, operands ...uint32) error {
	current := lower.blocks[blockID]
	if current.terminated {
		return fmt.Errorf("semanticabi flow: instruction after terminator in block %d", blockID)
	}
	source, err := lower.tables.source(node, callsiteFor(node, lower.rootSource))
	if err != nil {
		return err
	}
	descriptor, ok := semanticabi.OpByCode(opcode)
	if !ok {
		return fmt.Errorf("semanticabi flow: unknown opcode %d", opcode)
	}
	current.instructions = append(current.instructions, semanticabi.Instruction{
		Opcode: opcode, Source: source, Block: blockID, Operands: append([]uint32(nil), operands...),
	})
	current.terminated = descriptor.Terminator
	return nil
}

func (lower *lowerer) newRegister(typeID uint32) uint32 {
	register := uint32(len(lower.registerTypes))
	lower.registerTypes = append(lower.registerTypes, typeID)
	return register
}

func (lower *lowerer) registerType(register uint32) uint32 { return lower.registerTypes[register] }

func (lower *lowerer) pushScope() { lower.scopes = append(lower.scopes, make(map[string]binding)) }
func (lower *lowerer) popScope()  { lower.scopes = lower.scopes[:len(lower.scopes)-1] }

func (lower *lowerer) bind(name string, value binding) {
	lower.scopes[len(lower.scopes)-1][name] = value
}

func (lower *lowerer) lookup(name string) (binding, bool) {
	for index := len(lower.scopes) - 1; index >= 0; index-- {
		if value, ok := lower.scopes[index][name]; ok {
			return value, true
		}
	}
	return binding{}, false
}

func (lower *lowerer) auditASTCoverage(root ast.Node) error {
	var unsupported string
	ast.Walk(root, func(node ast.Node) bool {
		lower.coverage.ASTNodes++
		if !supportedNodeType(node.NodeType()) && unsupported == "" {
			unsupported = string(node.NodeType())
			lower.coverage.Unsupported = append(lower.coverage.Unsupported, unsupported)
			lower.coverage.ASTFallbacks++
		}
		return unsupported == ""
	})
	if unsupported != "" {
		return fmt.Errorf("semanticabi flow: unsupported AST node %s", unsupported)
	}
	return nil
}

func supportedNodeType(kind ast.NodeType) bool {
	switch kind {
	case ast.NodeFunctionDefinition, ast.NodeFunctionParameter, ast.NodeBlockExpression,
		ast.NodeGenericParameter,
		ast.NodeInterfaceConstraint,
		ast.NodeWhereClauseConstraint,
		ast.NodeIdentifier, ast.NodeStringLiteral, ast.NodeIntegerLiteral, ast.NodeFloatLiteral,
		ast.NodeBooleanLiteral, ast.NodeNilLiteral, ast.NodeCharLiteral,
		ast.NodeSimpleTypeExpression, ast.NodeGenericTypeExpression,
		ast.NodeFunctionTypeExpression,
		ast.NodeNullableTypeExpression, ast.NodeResultTypeExpression,
		ast.NodeUnionTypeExpression, ast.NodeWildcardTypeExpression,
		ast.NodeArrayLiteral, ast.NodeStructLiteral, ast.NodeStructFieldInitializer,
		ast.NodeRangeExpression,
		ast.NodeStringInterpolation,
		ast.NodeAssignmentExpression, ast.NodeUnaryExpression, ast.NodeBinaryExpression,
		ast.NodeTypeCastExpression, ast.NodeFunctionCall, ast.NodeMemberAccessExpression,
		ast.NodeImplicitMemberExpression,
		ast.NodeIndexExpression,
		ast.NodePlaceholderExpression,
		ast.NodeLambdaExpression,
		ast.NodeIteratorLiteral,
		ast.NodeSpawnExpression, ast.NodeAwaitExpression, ast.NodePropagationExpression,
		ast.NodeIfExpression, ast.NodeElseIfClause, ast.NodeLoopExpression, ast.NodeWhileLoop, ast.NodeForLoop,
		ast.NodeBreakStatement,
		ast.NodeContinueStatement, ast.NodeReturnStatement, ast.NodeMatchExpression,
		ast.NodeMatchClause, ast.NodeTypedPattern, ast.NodeStructPattern,
		ast.NodeStructPatternField, ast.NodeArrayPattern,
		ast.NodeWildcardPattern, ast.NodeLiteralPattern, ast.NodeRaiseStatement,
		ast.NodeRethrowStatement,
		ast.NodeEnsureExpression, ast.NodeRescueExpression:
		return true
	default:
		return false
	}
}

func findFunction(module *ast.Module, name string) *ast.FunctionDefinition {
	for _, statement := range module.Body {
		if function, ok := statement.(*ast.FunctionDefinition); ok && function.ID != nil && function.ID.Name == name {
			return function
		}
	}
	return nil
}

func modulePackageName(module *ast.Module) string {
	if module.Package == nil {
		return "<module>"
	}
	parts := make([]string, 0, len(module.Package.NamePath))
	for _, part := range module.Package.NamePath {
		if part != nil {
			parts = append(parts, part.Name)
		}
	}
	return strings.Join(parts, ".")
}
