package programlower

import (
	"fmt"
	"path/filepath"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/flow"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

// ProgramCoverage describes the complete dependency-ordered image produced by
// LowerProgram.
type ProgramCoverage struct {
	Modules               int
	Functions             int
	FlowFunctions         int
	PreflightFunctions    int
	Definitions           int
	Globals               int
	Initializers          int
	FlowInitializers      int
	PreflightInitializers int
	Imports               int
	Calls                 int
	ResolvedCalls         int
	Capabilities          int
	Features              int
	FlowRejections        []FlowRejection
}

func (coverage ProgramCoverage) Complete() bool {
	return coverage.Modules > 0 &&
		coverage.Functions == coverage.FlowFunctions+coverage.PreflightFunctions
}

// LowerProgram freezes every loaded module into one AST-free program image.
// Function bodies remain self-contained images, while all program-level IDs
// are remapped into one deterministic namespace.
func LowerProgram(loaded *driver.Program, sourceRoot string, programID uint64, options Options) (*semanticabi.ProgramImage, ProgramCoverage, error) {
	program, coverage, _, err := LowerProgramWithCheck(
		loaded,
		sourceRoot,
		programID,
		options,
	)
	return program, coverage, err
}

// LowerProgramWithCheck freezes a complete program and returns the exact
// typecheck result used to resolve calls. Callers that admit execution can
// report these diagnostics without checking the same program a second time.
func LowerProgramWithCheck(loaded *driver.Program, sourceRoot string, programID uint64, options Options) (*semanticabi.ProgramImage, ProgramCoverage, typechecker.CheckResult, error) {
	checked, err := CheckProgram(loaded)
	if err != nil {
		return nil, ProgramCoverage{}, typechecker.CheckResult{}, fmt.Errorf("semanticabi program lowering: typecheck program: %w", err)
	}
	program, coverage, err := checked.Lower(sourceRoot, programID, options)
	return program, coverage, checked.Result(), err
}

func lowerCheckedProgram(loaded *driver.Program, sourceRoot string, programID uint64, options Options, check typechecker.CheckResult) (*semanticabi.ProgramImage, ProgramCoverage, error) {
	options.InterfaceTypes = collectProgramInterfaceTypes(
		loaded,
		options.InterfaceTypes,
	)
	options.InterfaceDefaults = collectProgramInterfaceDefaults(
		loaded,
		check,
		options.InterfaceTypes,
	)
	options.UnionTypes = collectProgramUnionTypes(loaded)
	options.InterfaceConformances = collectProgramInterfaceConformances(
		loaded,
	)
	merger := newProgramMerger(programID)
	functionIDs := make(map[*ast.FunctionDefinition]uint32)
	functionModules := make(map[*ast.FunctionDefinition]*driver.Module)
	initializerOffsets := make(map[*driver.Module]uint32)
	coverage := ProgramCoverage{Modules: len(loaded.Modules)}
	for _, module := range loaded.Modules {
		if module == nil || module.AST == nil {
			return nil, coverage, fmt.Errorf("semanticabi program lowering: loaded module is incomplete")
		}
		sourcePath := moduleSourcePath(module, sourceRoot)
		moduleOptions := withCheckedPrimitiveLiteralTypes(options, module, check)
		image, moduleCoverage, err := LowerModule(module.AST, sourcePath, programID, moduleOptions)
		if err != nil {
			return nil, coverage, fmt.Errorf("semanticabi program lowering: package %s: %w", module.Package, err)
		}
		offsets, err := merger.add(image)
		if err != nil {
			return nil, coverage, fmt.Errorf("semanticabi program lowering: merge package %s: %w", module.Package, err)
		}
		nodes, err := moduleFunctionNodes(module, options)
		if err != nil {
			return nil, coverage, err
		}
		if len(nodes) != len(image.Functions) {
			return nil, coverage, fmt.Errorf(
				"semanticabi program lowering: package %s function catalogue mismatch: nodes=%d image=%d",
				module.Package, len(nodes), len(image.Functions),
			)
		}
		for index, node := range nodes {
			functionIDs[node] = offsets.function + uint32(index)
			functionModules[node] = module
		}
		initializerOffsets[module] = offsets.initializer
		coverage.FlowFunctions += moduleCoverage.FlowFunctions
		coverage.PreflightFunctions += moduleCoverage.PreflightFunctions
		coverage.FlowInitializers += moduleCoverage.FlowInitializers
		coverage.PreflightInitializers += moduleCoverage.PreflightInitializers
		coverage.FlowRejections = append(
			coverage.FlowRejections,
			moduleCoverage.FlowRejections...,
		)
	}
	freezeProgramConstraints(merger.program)
	if err := resolveMergedCalls(
		merger.program, loaded, check, functionIDs, functionModules,
		initializerOffsets, options,
	); err != nil {
		return nil, coverage, err
	}
	if err := freezeProgramUpcasts(merger.program); err != nil {
		return nil, coverage, err
	}
	if err := markProgramReachability(merger.program, loaded.Entry.Package); err != nil {
		return nil, coverage, err
	}
	if err := semanticabi.ValidateProgram(merger.program); err != nil {
		return nil, coverage, err
	}
	coverage.Functions = len(merger.program.Functions)
	coverage.Definitions = len(merger.program.Definitions)
	coverage.Globals = len(merger.program.Globals)
	coverage.Initializers = len(merger.program.Initializers)
	coverage.Imports = len(merger.program.Imports)
	coverage.Calls = len(merger.program.Calls)
	coverage.ResolvedCalls = resolvedProgramCalls(merger.program)
	coverage.Capabilities = len(merger.program.Capabilities)
	coverage.Features = len(merger.program.Features)
	if !coverage.Complete() {
		return nil, coverage, fmt.Errorf("semanticabi program lowering: incomplete program coverage")
	}
	sortFlowRejections(coverage.FlowRejections)
	if err := validateFlowRejections(
		coverage.PreflightFunctions,
		coverage.FlowRejections,
	); err != nil {
		return nil, coverage, err
	}
	return merger.program, coverage, nil
}

func collectProgramUnionTypes(
	loaded *driver.Program,
) map[string]flow.UnionTypeSpec {
	result := make(map[string]flow.UnionTypeSpec)
	conflicts := make(map[string]bool)
	for _, module := range loaded.Modules {
		if module == nil || module.AST == nil {
			continue
		}
		for _, statement := range module.AST.Body {
			definition, ok := statement.(*ast.UnionDefinition)
			if !ok || definition.ID == nil {
				continue
			}
			name := programBaseTypeName(definition.ID.Name)
			spec := flow.UnionTypeSpec{
				Parameters: programGenericParameterNames(
					definition.GenericParams,
				),
				Members: make([]string, 0, len(definition.Variants)),
			}
			for _, variant := range definition.Variants {
				spec.Members = append(spec.Members, typeName(variant))
			}
			if prior, exists := result[name]; exists &&
				!equalProgramUnionSpecs(prior, spec) {
				delete(result, name)
				conflicts[name] = true
				continue
			}
			if !conflicts[name] {
				result[name] = spec
			}
		}
	}
	return result
}

func collectProgramInterfaceConformances(
	loaded *driver.Program,
) map[string][]string {
	result := make(map[string][]string)
	for _, module := range loaded.Modules {
		if module == nil || module.AST == nil {
			continue
		}
		for _, statement := range module.AST.Body {
			definition, ok := statement.(*ast.ImplementationDefinition)
			if !ok || definition.InterfaceName == nil {
				continue
			}
			name := programBaseTypeName(definition.InterfaceName.Name)
			target := typeName(definition.TargetType)
			result[name] = appendProgramUniqueString(
				result[name],
				target,
			)
		}
	}
	return result
}

func programGenericParameterNames(
	values []*ast.GenericParameter,
) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value != nil && value.Name != nil {
			result = append(result, value.Name.Name)
		}
	}
	return result
}

func equalProgramUnionSpecs(left, right flow.UnionTypeSpec) bool {
	if len(left.Parameters) != len(right.Parameters) ||
		len(left.Members) != len(right.Members) {
		return false
	}
	for index := range left.Parameters {
		if left.Parameters[index] != right.Parameters[index] {
			return false
		}
	}
	for index := range left.Members {
		if left.Members[index] != right.Members[index] {
			return false
		}
	}
	return true
}

func appendProgramUniqueString(values []string, value string) []string {
	for _, current := range values {
		if current == value {
			return values
		}
	}
	return append(values, value)
}

func copyUnionTypeSpecs(
	source map[string]flow.UnionTypeSpec,
) map[string]flow.UnionTypeSpec {
	result := make(map[string]flow.UnionTypeSpec, len(source))
	for name, spec := range source {
		result[name] = flow.UnionTypeSpec{
			Parameters: append([]string(nil), spec.Parameters...),
			Members:    append([]string(nil), spec.Members...),
		}
	}
	return result
}

func copyProgramStringSlices(
	source map[string][]string,
) map[string][]string {
	result := make(map[string][]string, len(source))
	for name, values := range source {
		result[name] = append([]string(nil), values...)
	}
	return result
}

func collectProgramInterfaceTypes(
	loaded *driver.Program,
	provided map[string]bool,
) map[string]bool {
	result := make(map[string]bool, len(provided))
	for name, enabled := range provided {
		if enabled {
			result[programBaseTypeName(name)] = true
		}
	}
	for _, module := range loaded.Modules {
		if module == nil || module.AST == nil {
			continue
		}
		for _, statement := range module.AST.Body {
			definition, ok := statement.(*ast.InterfaceDefinition)
			if ok && definition.ID != nil {
				result[programBaseTypeName(definition.ID.Name)] = true
			}
		}
	}
	return result
}

func collectProgramInterfaceDefaults(
	loaded *driver.Program,
	check typechecker.CheckResult,
	interfaceTypes map[string]bool,
) map[string]bool {
	definitions := make(map[string]*ast.InterfaceDefinition)
	result := make(map[string]bool)
	addType := func(expression ast.TypeExpression) {
		name := programBaseTypeName(typeName(expression))
		if interfaceTypes[name] {
			result[name] = true
		}
	}
	for _, module := range loaded.Modules {
		if module == nil || module.AST == nil {
			continue
		}
		for _, statement := range module.AST.Body {
			if definition, ok := statement.(*ast.InterfaceDefinition); ok && definition.ID != nil {
				definitions[programBaseTypeName(
					definition.ID.Name,
				)] = definition
			}
		}
		ast.Walk(module.AST, func(node ast.Node) bool {
			switch value := node.(type) {
			case *ast.AssignmentExpression:
				ast.Walk(value.Left, func(target ast.Node) bool {
					if typed, ok := target.(*ast.TypedPattern); ok {
						addType(typed.TypeAnnotation)
					}
					return true
				})
			}
			return true
		})
		for node, selection := range check.Methods[module.Package] {
			if selection.Kind !=
				typechecker.MethodSelectionImplementation ||
				selection.Implementation == nil ||
				selection.Implementation.InterfaceName == nil {
				continue
			}
			member, ok := node.(*ast.MemberAccessExpression)
			if ok && selectedMethodTarget(
				selection,
				expressionName(member.Member),
			) != nil {
				continue
			}
			result[programBaseTypeName(
				selection.Implementation.InterfaceName.Name,
			)] = true
		}
	}
	var includeBases func(string)
	includeBases = func(name string) {
		iface := definitions[name]
		if iface == nil {
			return
		}
		for _, base := range iface.BaseInterfaces {
			baseName := programBaseTypeName(typeName(base))
			if result[baseName] {
				continue
			}
			result[baseName] = true
			includeBases(baseName)
		}
	}
	for name := range result {
		includeBases(name)
	}
	return result
}

func programBaseTypeName(name string) string {
	name = strings.TrimSpace(name)
	if index := strings.IndexByte(name, '<'); index >= 0 {
		name = name[:index]
	}
	if index := strings.LastIndexByte(name, '.'); index >= 0 {
		name = name[index+1:]
	}
	return strings.TrimSpace(name)
}

type programMerger struct {
	program      *semanticabi.ProgramImage
	strings      map[string]uint32
	types        map[string]uint32
	capabilities map[string]uint32
}

type mergeOffsets struct {
	function    uint32
	initializer uint32
}

func newProgramMerger(programID uint64) *programMerger {
	return &programMerger{
		program:      &semanticabi.ProgramImage{Header: semanticabi.CurrentProgramHeader(programID)},
		strings:      make(map[string]uint32),
		types:        make(map[string]uint32),
		capabilities: make(map[string]uint32),
	}
}

func (merger *programMerger) add(source *semanticabi.ProgramImage) (mergeOffsets, error) {
	if source.Header.ProgramID != merger.program.Header.ProgramID {
		return mergeOffsets{}, fmt.Errorf("program id mismatch")
	}
	stringMap := make([]uint32, len(source.Strings))
	for index, value := range source.Strings {
		stringMap[index] = merger.symbol(value)
	}
	typeMap := make([]uint32, len(source.Types))
	for index, value := range source.Types {
		name := source.Strings[value.Name]
		typeMap[index] = merger.typeIndex(name, value.Flags)
	}
	sourceOffset := uint32(len(merger.program.Sources))
	for _, value := range source.Sources {
		callsite := semanticabi.NoIndex
		if value.Callsite != semanticabi.NoIndex {
			callsite = sourceOffset + value.Callsite
		}
		merger.program.Sources = append(merger.program.Sources, semanticabi.ProgramSource{
			File: stringMap[value.File], StartLine: value.StartLine,
			StartColumn: value.StartColumn, EndLine: value.EndLine,
			EndColumn: value.EndColumn, Callsite: callsite,
		})
	}
	for _, value := range source.Imports {
		imported := semanticabi.NoIndex
		if value.ImportedName != semanticabi.NoIndex {
			imported = stringMap[value.ImportedName]
		}
		merger.program.Imports = append(merger.program.Imports, semanticabi.ProgramImport{
			Path: stringMap[value.Path], Qualifier: stringMap[value.Qualifier],
			ImportedName: imported, IsWildcard: value.IsWildcard,
		})
	}
	definitionOffset := uint32(len(merger.program.Definitions))
	memberOffset := uint32(len(merger.program.DefinitionMembers))
	for _, value := range source.Definitions {
		target := semanticabi.NoIndex
		if value.TargetType != semanticabi.NoIndex {
			target = typeMap[value.TargetType]
		}
		merger.program.Definitions = append(merger.program.Definitions, semanticabi.ProgramDefinition{
			Kind: value.Kind, Package: stringMap[value.Package], Name: stringMap[value.Name],
			Source: sourceOffset + value.Source, TargetType: target,
			MemberStart: memberOffset + value.MemberStart, MemberCount: value.MemberCount,
			Flags: value.Flags,
		})
	}
	parameterOffset := uint32(len(merger.program.Parameters))
	for _, value := range source.Parameters {
		merger.program.Parameters = append(merger.program.Parameters, semanticabi.ProgramParameter{
			Name: stringMap[value.Name], Type: typeMap[value.Type],
		})
	}
	functionOffset := uint32(len(merger.program.Functions))
	for _, value := range source.Functions {
		merger.program.Functions = append(merger.program.Functions, semanticabi.ProgramFunction{
			Package: stringMap[value.Package], Name: stringMap[value.Name],
			QualifiedName: stringMap[value.QualifiedName], Source: sourceOffset + value.Source,
			ReturnType:     typeMap[value.ReturnType],
			ParameterStart: parameterOffset + value.ParameterStart,
			ParameterCount: value.ParameterCount, Code: append([]byte(nil), value.Code...),
			CodeIdentity: value.CodeIdentity,
			Flags:        value.Flags &^ semanticabi.ProgramFunctionReachable,
		})
	}
	merger.mergeFunctionConstraints(
		source,
		stringMap,
		typeMap,
		sourceOffset,
		functionOffset,
	)
	for _, value := range source.DefinitionMembers {
		name := semanticabi.NoIndex
		if value.Name != semanticabi.NoIndex {
			name = stringMap[value.Name]
		}
		memberType := semanticabi.NoIndex
		if value.Type != semanticabi.NoIndex {
			memberType = typeMap[value.Type]
		}
		definition := semanticabi.NoIndex
		if value.Definition != semanticabi.NoIndex {
			definition = definitionOffset + value.Definition
		}
		function := semanticabi.NoIndex
		if value.Function != semanticabi.NoIndex {
			function = functionOffset + value.Function
		}
		merger.program.DefinitionMembers = append(
			merger.program.DefinitionMembers,
			semanticabi.ProgramDefinitionMember{
				Kind: value.Kind, Name: name, Type: memberType,
				Definition: definition, Function: function,
				Source: sourceOffset + value.Source, Flags: value.Flags,
			},
		)
	}
	globalOffset := uint32(len(merger.program.Globals))
	initializerOffset := uint32(len(merger.program.Initializers))
	for _, value := range source.Globals {
		merger.program.Globals = append(merger.program.Globals, semanticabi.ProgramGlobal{
			Package:     stringMap[value.Package],
			Name:        stringMap[value.Name],
			Type:        typeMap[value.Type],
			Source:      sourceOffset + value.Source,
			Initializer: initializerOffset + value.Initializer,
			Flags:       value.Flags,
		})
	}
	for _, value := range source.Initializers {
		global := semanticabi.NoIndex
		if value.Global != semanticabi.NoIndex {
			global = globalOffset + value.Global
		}
		merger.program.Initializers = append(merger.program.Initializers, semanticabi.ProgramInitializer{
			Package:      stringMap[value.Package],
			Source:       sourceOffset + value.Source,
			Global:       global,
			Code:         append([]byte(nil), value.Code...),
			CodeIdentity: value.CodeIdentity,
			Flags:        value.Flags,
		})
	}
	capabilityMap := make([]uint32, len(source.Capabilities))
	for index, value := range source.Capabilities {
		name := source.Strings[value.Name]
		key := fmt.Sprintf("%d:%s:%d", value.EffectKind, name, value.Flags)
		if existing, ok := merger.capabilities[key]; ok {
			capabilityMap[index] = existing
			continue
		}
		target := uint32(len(merger.program.Capabilities))
		merger.capabilities[key] = target
		capabilityMap[index] = target
		merger.program.Capabilities = append(merger.program.Capabilities, semanticabi.ProgramCapability{
			Name: merger.symbol(name), EffectKind: value.EffectKind, Flags: value.Flags,
		})
	}
	for _, value := range source.Calls {
		target := semanticabi.NoIndex
		if value.TargetFunction != semanticabi.NoIndex {
			target = functionOffset + value.TargetFunction
		}
		pkg := semanticabi.NoIndex
		if value.PackageName != semanticabi.NoIndex {
			pkg = stringMap[value.PackageName]
		}
		owner := semanticabi.NoIndex
		if value.OwnerType != semanticabi.NoIndex {
			owner = typeMap[value.OwnerType]
		}
		capability := semanticabi.NoIndex
		if value.Capability != semanticabi.NoIndex {
			capability = capabilityMap[value.Capability]
		}
		caller := semanticabi.NoIndex
		if value.Caller != semanticabi.NoIndex {
			caller = functionOffset + value.Caller
		}
		callerInitializer := semanticabi.NoIndex
		if value.CallerInitializer != semanticabi.NoIndex {
			callerInitializer = initializerOffset + value.CallerInitializer
		}
		merger.program.Calls = append(merger.program.Calls, semanticabi.ProgramCall{
			Caller: caller, CallerInitializer: callerInitializer,
			Source: sourceOffset + value.Source,
			Kind:   value.Kind, PackageName: pkg, OwnerType: owner,
			Name: stringMap[value.Name], Arity: value.Arity,
			TargetFunction: target, Capability: capability, Flags: value.Flags,
			InterfaceDefinition:  semanticabi.NoIndex,
			InterfaceSourceType:  semanticabi.NoIndex,
			InterfaceUpcast:      semanticabi.NoIndex,
			InterfaceUpcastCount: 0,
			Constraint:           semanticabi.NoIndex,
		})
	}
	for _, value := range source.Features {
		owner := semanticabi.NoIndex
		if value.OwnerFunction != semanticabi.NoIndex {
			owner = functionOffset + value.OwnerFunction
		}
		ownerInitializer := semanticabi.NoIndex
		if value.OwnerInitializer != semanticabi.NoIndex {
			ownerInitializer = initializerOffset + value.OwnerInitializer
		}
		merger.program.Features = append(merger.program.Features, semanticabi.ProgramFeature{
			Kind: value.Kind, Name: stringMap[value.Name],
			Source: sourceOffset + value.Source, OwnerFunction: owner,
			OwnerInitializer: ownerInitializer,
			Flags:            value.Flags &^ semanticabi.ProgramFeatureRequired,
		})
	}
	return mergeOffsets{function: functionOffset, initializer: initializerOffset}, nil
}

func markProgramReachability(program *semanticabi.ProgramImage, entryPackage string) error {
	entry := semanticabi.NoIndex
	for index, function := range program.Functions {
		if program.Strings[function.Package] == entryPackage &&
			program.Strings[function.QualifiedName] == "main" {
			if entry != semanticabi.NoIndex {
				return fmt.Errorf("semanticabi program lowering: entry package %s has multiple main functions", entryPackage)
			}
			entry = uint32(index)
		}
		program.Functions[index].Flags &^= semanticabi.ProgramFunctionReachable
	}
	if entry == semanticabi.NoIndex {
		return fmt.Errorf("semanticabi program lowering: entry package %s has no main function", entryPackage)
	}
	outgoing := make(map[uint32][]uint32)
	queue := []uint32{entry}
	for _, call := range program.Calls {
		if call.TargetFunction == semanticabi.NoIndex {
			continue
		}
		if call.Caller != semanticabi.NoIndex {
			outgoing[call.Caller] = append(outgoing[call.Caller], call.TargetFunction)
		}
		if call.CallerInitializer != semanticabi.NoIndex {
			queue = append(queue, call.TargetFunction)
		}
	}
	frozen, err := frozenNominalMemberEdges(program)
	if err != nil {
		return err
	}
	for caller, targets := range frozen {
		outgoing[caller] = append(outgoing[caller], targets...)
	}
	for _, upcast := range program.Upcasts {
		for index := upcast.MethodStart; index < upcast.MethodStart+upcast.MethodCount; index++ {
			method := program.UpcastMethods[index]
			if method.Flags&semanticabi.ProgramUpcastMethodBuiltin != 0 {
				continue
			}
			if upcast.OwnerFunction != semanticabi.NoIndex {
				outgoing[upcast.OwnerFunction] = append(
					outgoing[upcast.OwnerFunction],
					method.Function,
				)
			}
			if upcast.OwnerInitializer != semanticabi.NoIndex {
				queue = append(queue, method.Function)
			}
		}
	}
	for len(queue) != 0 {
		current := queue[0]
		queue = queue[1:]
		if program.Functions[current].Flags&semanticabi.ProgramFunctionReachable != 0 {
			continue
		}
		program.Functions[current].Flags |= semanticabi.ProgramFunctionReachable
		queue = append(queue, outgoing[current]...)
	}
	for index := range program.Features {
		feature := &program.Features[index]
		feature.Flags &^= semanticabi.ProgramFeatureRequired
		if feature.OwnerFunction != semanticabi.NoIndex &&
			program.Functions[feature.OwnerFunction].Flags&semanticabi.ProgramFunctionReachable != 0 {
			feature.Flags |= semanticabi.ProgramFeatureRequired
		}
		if feature.OwnerInitializer != semanticabi.NoIndex {
			feature.Flags |= semanticabi.ProgramFeatureRequired
		}
	}
	return nil
}

func (merger *programMerger) symbol(value string) uint32 {
	if index, ok := merger.strings[value]; ok {
		return index
	}
	index := uint32(len(merger.program.Strings))
	merger.program.Strings = append(merger.program.Strings, value)
	merger.strings[value] = index
	return index
}

func (merger *programMerger) typeIndex(name string, flags uint32) uint32 {
	key := fmt.Sprintf("%s\x00%d", name, flags)
	if index, ok := merger.types[key]; ok {
		return index
	}
	index := uint32(len(merger.program.Types))
	merger.program.Types = append(merger.program.Types, semanticabi.TypeRecord{
		Name: merger.symbol(name), Flags: flags,
	})
	merger.types[key] = index
	return index
}

func moduleSourcePath(module *driver.Module, sourceRoot string) string {
	path := module.Package + ".able"
	if len(module.Files) != 0 {
		path = module.Files[0]
	}
	if sourceRoot != "" {
		if relative, err := filepath.Rel(sourceRoot, path); err == nil {
			path = relative
		}
	}
	return filepath.ToSlash(path)
}

func moduleFunctionNodes(
	module *driver.Module,
	options Options,
) ([]*ast.FunctionDefinition, error) {
	builder := newProgramBuilder(moduleSourcePath(module, ""), 1)
	builder.interfaceDefaults = options.InterfaceDefaults
	entries, err := collectDefinitionsAndFunctions(builder, module.AST, module.Package)
	if err != nil {
		return nil, err
	}
	nodes := make([]*ast.FunctionDefinition, len(entries))
	for index := range entries {
		nodes[index] = entries[index].function
	}
	return nodes, nil
}

func resolveMergedCalls(program *semanticabi.ProgramImage, loaded *driver.Program, check typechecker.CheckResult, functionIDs map[*ast.FunctionDefinition]uint32, functionModules map[*ast.FunctionDefinition]*driver.Module, initializerOffsets map[*driver.Module]uint32, options Options) error {
	locals := uniqueProgramLocalFunctions(program, functionIDs, functionModules)
	callIndexes := make(map[uint32][]int)
	indexGetIndexes := make(map[uint32][]int)
	indexSetIndexes := make(map[uint32][]int)
	rangeIndexes := make(map[uint32][]int)
	for index, call := range program.Calls {
		switch {
		case call.Flags&semanticabi.ProgramCallIndexGet != 0:
			indexGetIndexes[call.Caller] = append(
				indexGetIndexes[call.Caller],
				index,
			)
		case call.Flags&semanticabi.ProgramCallIndexSet != 0:
			indexSetIndexes[call.Caller] = append(
				indexSetIndexes[call.Caller],
				index,
			)
		case call.Flags&(semanticabi.ProgramCallRangeInclusive|
			semanticabi.ProgramCallRangeExclusive) != 0:
			rangeIndexes[call.Caller] = append(rangeIndexes[call.Caller], index)
		default:
			callIndexes[call.Caller] = append(callIndexes[call.Caller], index)
		}
	}
	orderedFunctions := make([]*ast.FunctionDefinition, len(functionIDs))
	for function, functionID := range functionIDs {
		orderedFunctions[functionID] = function
	}
	for functionID, function := range orderedFunctions {
		module := functionModules[function]
		nodes := functionCallNodes(function)
		indexes := callIndexes[uint32(functionID)]
		if len(nodes) != len(indexes) {
			return fmt.Errorf(
				"semanticabi program lowering: function %s call catalogue mismatch: nodes=%d image=%d",
				function.ID.Name, len(nodes), len(indexes),
			)
		}
		for offset, callNode := range nodes {
			record := &program.Calls[indexes[offset]]
			if err := resolveMergedCall(
				program, record, callNode, module, check, locals, functionIDs, options,
			); err != nil {
				return err
			}
		}
		getNodes, setNodes := indexProtocolNodes(function.Body)
		if err := resolveMergedProtocolCalls(
			program,
			indexGetIndexes[uint32(functionID)],
			getNodes,
			"get",
			module,
			check,
			functionIDs,
		); err != nil {
			return fmt.Errorf(
				"semanticabi program lowering: function %s: %w",
				function.ID.Name,
				err,
			)
		}
		if err := resolveMergedProtocolCalls(
			program,
			indexSetIndexes[uint32(functionID)],
			setNodes,
			"set",
			module,
			check,
			functionIDs,
		); err != nil {
			return fmt.Errorf(
				"semanticabi program lowering: function %s: %w",
				function.ID.Name,
				err,
			)
		}
		if err := resolveFunctionRangeCalls(
			program,
			rangeIndexes[uint32(functionID)],
			function,
			module,
			check,
			functionIDs,
		); err != nil {
			return err
		}
	}
	initializerCallIndexes := make(map[uint32][]int)
	initializerIndexGetIndexes := make(map[uint32][]int)
	initializerIndexSetIndexes := make(map[uint32][]int)
	initializerRangeIndexes := make(map[uint32][]int)
	for index, call := range program.Calls {
		if call.CallerInitializer == semanticabi.NoIndex {
			continue
		}
		switch {
		case call.Flags&semanticabi.ProgramCallIndexGet != 0:
			initializerIndexGetIndexes[call.CallerInitializer] = append(
				initializerIndexGetIndexes[call.CallerInitializer],
				index,
			)
		case call.Flags&semanticabi.ProgramCallIndexSet != 0:
			initializerIndexSetIndexes[call.CallerInitializer] = append(
				initializerIndexSetIndexes[call.CallerInitializer],
				index,
			)
		case call.Flags&(semanticabi.ProgramCallRangeInclusive|
			semanticabi.ProgramCallRangeExclusive) != 0:
			initializerRangeIndexes[call.CallerInitializer] = append(
				initializerRangeIndexes[call.CallerInitializer], index,
			)
		default:
			initializerCallIndexes[call.CallerInitializer] = append(
				initializerCallIndexes[call.CallerInitializer], index,
			)
		}
	}
	for _, module := range loaded.Modules {
		localInitializer := uint32(0)
		for _, statement := range module.AST.Body {
			if !isExecutableTopLevel(statement) {
				continue
			}
			expression, ok := statement.(ast.Expression)
			if !ok {
				return fmt.Errorf("semanticabi program lowering: initializer is not an expression")
			}
			if assignment, ok := statement.(*ast.AssignmentExpression); ok {
				if _, _, global := topLevelGlobal(statement); global {
					expression = assignment.Right
				}
			}
			initializer := initializerOffsets[module] + localInitializer
			nodes := expressionCallNodes(expression)
			indexes := initializerCallIndexes[initializer]
			if len(nodes) != len(indexes) {
				return fmt.Errorf(
					"semanticabi program lowering: package %s initializer %d call catalogue mismatch: nodes=%d image=%d",
					module.Package, localInitializer, len(nodes), len(indexes),
				)
			}
			for offset, callNode := range nodes {
				if err := resolveMergedCall(
					program, &program.Calls[indexes[offset]], callNode, module, check,
					locals, functionIDs, options,
				); err != nil {
					return err
				}
			}
			getNodes, setNodes := indexProtocolNodes(expression)
			if err := resolveMergedProtocolCalls(
				program,
				initializerIndexGetIndexes[initializer],
				getNodes,
				"get",
				module,
				check,
				functionIDs,
			); err != nil {
				return fmt.Errorf(
					"semanticabi program lowering: package %s initializer %d: %w",
					module.Package,
					localInitializer,
					err,
				)
			}
			if err := resolveMergedProtocolCalls(
				program,
				initializerIndexSetIndexes[initializer],
				setNodes,
				"set",
				module,
				check,
				functionIDs,
			); err != nil {
				return fmt.Errorf(
					"semanticabi program lowering: package %s initializer %d: %w",
					module.Package,
					localInitializer,
					err,
				)
			}
			if err := resolveInitializerRangeCalls(
				program,
				initializerRangeIndexes[initializer],
				expression,
				module,
				localInitializer,
				check,
				functionIDs,
			); err != nil {
				return err
			}
			localInitializer++
		}
	}
	return nil
}

func checkedInterfaceDispatch(
	call *ast.FunctionCall,
	module *driver.Module,
	check typechecker.CheckResult,
	requireImplementationFallback bool,
) (string, string, bool) {
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return "", "", false
	}
	if requireImplementationFallback {
		if selection, selected := check.Methods[module.Package][member]; selected &&
			selection.Kind ==
				typechecker.MethodSelectionImplementation &&
			selection.Implementation != nil &&
			selection.Implementation.InterfaceName != nil {
			return selection.Implementation.InterfaceName.Name,
				typeName(selection.Implementation.TargetType),
				true
		}
	}
	if check.Inferred[module.Package] == nil {
		return "", "", false
	}
	valueType := check.Inferred[module.Package][member.Object]
	switch value := valueType.(type) {
	case typechecker.InterfaceType:
		return value.InterfaceName, "", true
	case typechecker.AppliedType:
		if interfaceType, applied := value.Base.(typechecker.InterfaceType); applied {
			return interfaceType.InterfaceName, "", true
		}
	default:
		return "", "", false
	}
	return "", "", false
}
