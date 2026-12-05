package programlower

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/flow"
	"able/interpreter-go/internal/semanticabi/shadow"
	"able/interpreter-go/pkg/ast"
)

func LowerModule(module *ast.Module, sourcePath string, programID uint64, options Options) (*semanticabi.ProgramImage, Coverage, error) {
	if module == nil {
		return nil, Coverage{}, fmt.Errorf("semanticabi program lowering: nil module")
	}
	if sourcePath == "" || programID == 0 {
		return nil, Coverage{}, fmt.Errorf("semanticabi program lowering: source path and nonzero program id are required")
	}
	builder := newProgramBuilder(sourcePath, programID)
	builder.interfaceDefaults = options.InterfaceDefaults
	packageName := modulePackageName(module)
	coverage := Coverage{Package: packageName}
	imports, err := collectImports(builder, module)
	if err != nil {
		return nil, coverage, err
	}
	entries, err := collectDefinitionsAndFunctions(builder, module, packageName)
	if err != nil {
		return nil, coverage, err
	}
	localFunctions, err := indexFunctions(builder, entries, packageName)
	if err != nil {
		return nil, coverage, err
	}
	if err := collectFunctionConstraints(builder, entries, imports, packageName); err != nil {
		return nil, coverage, err
	}
	if err := collectDefinitionMembers(builder, entries); err != nil {
		return nil, coverage, err
	}
	flatModule := flattenFunctions(module, entries)
	for index := range entries {
		unsupported, astNodes, err := scanFunction(builder, &entries[index], imports, localFunctions, packageName, options)
		if err != nil {
			return nil, coverage, err
		}
		coverage.ASTNodes += astNodes
		preflightOnly, flowErr, err := lowerFunction(
			builder,
			flatModule,
			entries[index],
			sourcePath,
			programID,
			options,
			unsupported,
		)
		if err != nil {
			return nil, coverage, err
		}
		if preflightOnly {
			coverage.PreflightFunctions++
			if flowErr != nil {
				coverage.FlowRejections = append(
					coverage.FlowRejections,
					classifyFlowRejection(
						packageName,
						entries[index].qualified,
						sourcePath,
						flowErr,
					),
				)
			} else {
				coverage.FlowRejections = append(
					coverage.FlowRejections,
					dynamicFlowRejection(
						packageName,
						entries[index].qualified,
						sourcePath,
						dynamicFeaturesForFunction(
							builder.program,
							entries[index].index,
						),
					),
				)
			}
		} else {
			coverage.FlowFunctions++
		}
	}
	flowInitializers, preflightInitializers, err := collectInitializers(
		builder,
		module,
		packageName,
		sourcePath,
		programID,
		options,
		imports,
		localFunctions,
	)
	if err != nil {
		return nil, coverage, err
	}
	coverage.Functions = len(entries)
	coverage.Definitions = len(builder.program.Definitions)
	coverage.Globals = len(builder.program.Globals)
	coverage.Initializers = len(builder.program.Initializers)
	coverage.FlowInitializers = flowInitializers
	coverage.PreflightInitializers = preflightInitializers
	coverage.Imports = len(builder.program.Imports)
	coverage.Calls = len(builder.program.Calls)
	coverage.Capabilities = len(builder.program.Capabilities)
	coverage.Features = len(builder.program.Features)
	if !coverage.Complete() {
		return nil, coverage, fmt.Errorf("semanticabi program lowering: incomplete function coverage")
	}
	sortFlowRejections(coverage.FlowRejections)
	if err := validateFlowRejections(
		coverage.PreflightFunctions,
		coverage.FlowRejections,
	); err != nil {
		return nil, coverage, err
	}
	markLocalProgramRequired(builder.program)
	if err := semanticabi.ValidateProgram(builder.program); err != nil {
		return nil, coverage, err
	}
	return builder.program, coverage, nil
}

// A standalone module image has no dependency graph with which to narrow
// reachability, so every catalogued function and function-owned feature is
// conservatively required. LowerProgram clears these marks before performing
// its exact whole-program call-graph walk.
func markLocalProgramRequired(program *semanticabi.ProgramImage) {
	for index := range program.Functions {
		program.Functions[index].Flags |= semanticabi.ProgramFunctionReachable
	}
	for index := range program.Features {
		feature := &program.Features[index]
		if feature.OwnerFunction != semanticabi.NoIndex ||
			feature.OwnerInitializer != semanticabi.NoIndex {
			feature.Flags |= semanticabi.ProgramFeatureRequired
		}
	}
}

func indexFunctions(builder *programBuilder, entries []functionEntry, packageName string) (map[string]uint32, error) {
	locals := make(map[string]uint32)
	localCounts := make(map[string]int)
	for index := range entries {
		if entries[index].owner == "" {
			localCounts[entries[index].name]++
		}
	}
	for index := range entries {
		entry := &entries[index]
		entry.index = uint32(index)
		if entry.owner == "" && localCounts[entry.name] == 1 {
			locals[entry.name] = entry.index
		}
		parameterStart := uint32(len(builder.program.Parameters))
		parameterCount := uint32(len(entry.function.Params))
		if entry.function.IsMethodShorthand {
			if entry.owner == "" {
				return nil, fmt.Errorf(
					"semanticabi program lowering: shorthand method %s has no owner",
					entry.qualified,
				)
			}
			builder.program.Parameters = append(
				builder.program.Parameters,
				semanticabi.ProgramParameter{
					Name: builder.symbol("self"),
					Type: builder.typeIndex(entry.owner),
				},
			)
			parameterCount++
		}
		for _, parameter := range entry.function.Params {
			builder.program.Parameters = append(builder.program.Parameters, semanticabi.ProgramParameter{
				Name: builder.symbol(patternName(parameter.Name)),
				Type: builder.typeIndex(typeName(parameter.ParamType)),
			})
		}
		builder.program.Functions = append(builder.program.Functions, semanticabi.ProgramFunction{
			Package:        builder.symbol(packageName),
			Name:           builder.symbol(entry.name),
			QualifiedName:  builder.symbol(entry.qualified),
			Source:         entry.source,
			ReturnType:     builder.typeIndex(typeName(entry.function.ReturnType)),
			ParameterStart: parameterStart,
			ParameterCount: parameterCount,
		})
	}
	return locals, nil
}

func flattenFunctions(module *ast.Module, entries []functionEntry) *ast.Module {
	flat := *module
	flat.Body = make([]ast.Statement, 0, len(entries)+len(module.Body))
	for _, entry := range entries {
		flat.Body = append(flat.Body, entry.function)
	}
	for _, statement := range module.Body {
		if _, ok := statement.(*ast.FunctionDefinition); !ok {
			flat.Body = append(flat.Body, statement)
		}
	}
	return &flat
}

func lowerFunction(builder *programBuilder, module *ast.Module, entry functionEntry, sourcePath string, programID uint64, options Options, unsupported bool) (bool, error, error) {
	module = prioritizeFunction(module, entry.function)
	var image *semanticabi.Image
	var rejection error
	if !unsupported {
		flowOptions := toFlowOptions(options)
		if entry.function.IsMethodShorthand {
			flowOptions.ImplicitReceiverType = entry.owner
		}
		flowImage, _, flowErr := flow.LowerFunctionWithOptions(
			module, entry.name, sourcePath, programID, flowOptions,
		)
		if flowErr == nil {
			image = flowImage
		} else {
			unsupported = true
			rejection = flowErr
		}
	}
	if unsupported {
		shadowImage, coverage, err := shadow.LowerFunction(module, entry.name, sourcePath, programID)
		if err != nil {
			return false, nil, fmt.Errorf("semanticabi program lowering: preflight function %s: %w; coverage=%#v", entry.qualified, err, coverage)
		}
		image = shadowImage
	}
	encoded, err := semanticabi.Encode(image)
	if err != nil {
		return false, nil, fmt.Errorf("semanticabi program lowering: encode function %s: %w", entry.qualified, err)
	}
	record := &builder.program.Functions[entry.index]
	record.Code = encoded
	record.CodeIdentity = sha256.Sum256(encoded)
	record.Flags = semanticabi.ProgramFunctionFlowValidated
	if unsupported {
		record.Flags = semanticabi.ProgramFunctionPreflightOnly
	}
	return unsupported, rejection, nil
}

func dynamicFeaturesForFunction(
	program *semanticabi.ProgramImage,
	function uint32,
) []string {
	result := make([]string, 0)
	for _, feature := range program.Features {
		if feature.Kind != semanticabi.ProgramFeatureDynamic ||
			feature.OwnerFunction != function {
			continue
		}
		if int(feature.Name) < len(program.Strings) {
			result = append(result, program.Strings[feature.Name])
		}
	}
	return result
}

func toFlowOptions(options Options) flow.Options {
	effects := make(map[string]flow.HostEffectSpec, len(options.HostEffects))
	for name, effect := range options.HostEffects {
		effects[name] = flow.HostEffectSpec{
			ReturnType: effect.ReturnType,
			EffectKind: effect.EffectKind,
		}
	}
	return flow.Options{
		HostFunctions:                options.HostFunctions,
		HostEffects:                  effects,
		InterfaceTypes:               options.InterfaceTypes,
		UnionTypes:                   copyUnionTypeSpecs(options.UnionTypes),
		CheckedPrimitiveLiteralTypes: options.checkedPrimitiveLiteralTypes,
		InterfaceConformances: copyProgramStringSlices(
			options.InterfaceConformances,
		),
	}
}

func prioritizeFunction(module *ast.Module, target *ast.FunctionDefinition) *ast.Module {
	prioritized := *module
	prioritized.Body = make([]ast.Statement, 0, len(module.Body))
	prioritized.Body = append(prioritized.Body, target)
	for _, statement := range module.Body {
		function, isFunction := statement.(*ast.FunctionDefinition)
		if isFunction && function == target {
			continue
		}
		prioritized.Body = append(prioritized.Body, statement)
	}
	return &prioritized
}
