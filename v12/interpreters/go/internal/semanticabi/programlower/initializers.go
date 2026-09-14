package programlower

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/flow"
	"able/interpreter-go/internal/semanticabi/shadow"
	"able/interpreter-go/pkg/ast"
)

func collectInitializers(builder *programBuilder, module *ast.Module, packageName, sourcePath string, programID uint64, options Options, imports map[string]string, locals map[string]uint32) (int, int, error) {
	flowCount, preflightCount := 0, 0
	for _, statement := range module.Body {
		if !isExecutableTopLevel(statement) {
			continue
		}
		expression, ok := statement.(ast.Expression)
		if !ok {
			return flowCount, preflightCount, fmt.Errorf(
				"semanticabi program lowering: unsupported top-level initializer %T",
				statement,
			)
		}
		globalName, globalType, isGlobal := topLevelGlobal(statement)
		bodyExpression := expression
		if assignment, ok := statement.(*ast.AssignmentExpression); ok && isGlobal {
			bodyExpression = assignment.Right
		}
		initializerIndex := uint32(len(builder.program.Initializers))
		unsupported, err := scanInitializer(
			builder, bodyExpression, initializerIndex, imports, locals, packageName, options,
		)
		if err != nil {
			return flowCount, preflightCount, err
		}
		name := fmt.Sprintf("__able_init_%d", initializerIndex)
		function := ast.Fn(
			name,
			nil,
			[]ast.Statement{bodyExpression},
			globalType,
			nil,
			nil,
			false,
			true,
		)
		wrapper := *module
		wrapper.Body = append([]ast.Statement{function}, module.Body...)
		var image *semanticabi.Image
		var flowErr error
		if !unsupported {
			image, _, flowErr = flow.LowerFunctionWithOptions(
				&wrapper,
				name,
				sourcePath,
				programID,
				toFlowOptions(options),
			)
		}
		flags := uint32(semanticabi.ProgramFunctionFlowValidated)
		if unsupported || flowErr != nil {
			var err error
			image, _, err = shadow.LowerFunction(&wrapper, name, sourcePath, programID)
			if err != nil {
				return flowCount, preflightCount, fmt.Errorf(
					"semanticabi program lowering: initializer %s: flow=%v shadow=%w",
					name,
					flowErr,
					err,
				)
			}
			flags = semanticabi.ProgramFunctionPreflightOnly
		}
		encoded, err := semanticabi.Encode(image)
		if err != nil {
			return flowCount, preflightCount, err
		}
		source, err := builder.source(statement, semanticabi.NoIndex)
		if err != nil {
			return flowCount, preflightCount, err
		}
		initializer := semanticabi.ProgramInitializer{
			Package:      builder.symbol(packageName),
			Source:       source,
			Global:       semanticabi.NoIndex,
			Code:         encoded,
			CodeIdentity: sha256.Sum256(encoded),
			Flags:        flags,
		}
		if isGlobal {
			typeID := builder.typeIndex(typeName(globalType))
			globalIndex := uint32(len(builder.program.Globals))
			builder.program.Globals = append(builder.program.Globals, semanticabi.ProgramGlobal{
				Package:     builder.symbol(packageName),
				Name:        builder.symbol(globalName),
				Type:        typeID,
				Source:      source,
				Initializer: initializerIndex,
			})
			initializer.Global = globalIndex
		}
		builder.program.Initializers = append(builder.program.Initializers, initializer)
		if flags == semanticabi.ProgramFunctionFlowValidated {
			flowCount++
		} else {
			preflightCount++
		}
	}
	return flowCount, preflightCount, nil
}

func scanInitializer(builder *programBuilder, expression ast.Expression, initializer uint32, imports map[string]string, locals map[string]uint32, packageName string, options Options) (bool, error) {
	unsupported := false
	concurrency := initializerHasConcurrency(expression)
	var scanErr error
	ast.Walk(expression, func(node ast.Node) bool {
		if scanErr != nil {
			return false
		}
		source, err := builder.source(node, semanticabi.NoIndex)
		if err != nil {
			scanErr = err
			return false
		}
		switch value := node.(type) {
		case *ast.SpawnExpression:
			builder.capability("able.host.future.spawn", semanticabi.ProgramEffectFuture)
			builder.feature(
				semanticabi.ProgramFeatureConcurrency, "able.host.future.spawn", source,
				semanticabi.NoIndex, initializer,
			)
		case *ast.AwaitExpression:
			builder.capability("able.host.future.await", semanticabi.ProgramEffectFuture)
			builder.feature(
				semanticabi.ProgramFeatureConcurrency, "able.host.future.await", source,
				semanticabi.NoIndex, initializer,
			)
		case *ast.DynImportStatement:
			builder.feature(
				semanticabi.ProgramFeatureDynamic, importPath(value.PackagePath), source,
				semanticabi.NoIndex, initializer,
			)
		case *ast.FunctionCall:
			if err := addInitializerCall(
				builder, initializer, value, source, imports, locals, packageName,
				options, concurrency, &unsupported,
			); err != nil {
				scanErr = err
				return false
			}
		case *ast.IndexExpression:
			addIndexProtocolCall(
				builder,
				semanticabi.NoIndex,
				initializer,
				source,
				"get",
				1,
				semanticabi.ProgramCallIndexGet,
			)
		case *ast.AssignmentExpression:
			if _, ok := value.Left.(*ast.IndexExpression); ok {
				addIndexProtocolCall(
					builder,
					semanticabi.NoIndex,
					initializer,
					source,
					"set",
					2,
					semanticabi.ProgramCallIndexSet,
				)
			}
		case *ast.RangeExpression:
			addRangeProtocolCall(
				builder,
				semanticabi.NoIndex,
				initializer,
				source,
				value,
			)
		}
		return true
	})
	return unsupported, scanErr
}

func initializerHasConcurrency(expression ast.Expression) bool {
	found := false
	ast.Walk(expression, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.SpawnExpression, *ast.AwaitExpression:
			found = true
			return false
		}
		return true
	})
	return found
}

func addInitializerCall(builder *programBuilder, initializer uint32, call *ast.FunctionCall, source uint32, imports map[string]string, locals map[string]uint32, packageName string, options Options, concurrencyContext bool, unsupported *bool) error {
	fullName := expressionName(call.Callee)
	if fullName == "" {
		fullName = "<dynamic-call>"
		builder.feature(
			semanticabi.ProgramFeatureDynamic, fullName, source,
			semanticabi.NoIndex, initializer,
		)
		*unsupported = true
	}
	record := semanticabi.ProgramCall{
		Caller: semanticabi.NoIndex, CallerInitializer: initializer,
		Source: source, Kind: semanticabi.CallTargetBuiltin,
		PackageName: semanticabi.NoIndex, OwnerType: semanticabi.NoIndex,
		Name: builder.symbol(fullName), Arity: uint32(len(call.Arguments)),
		TargetFunction: semanticabi.NoIndex, Capability: semanticabi.NoIndex,
		InterfaceDefinition:  semanticabi.NoIndex,
		InterfaceSourceType:  semanticabi.NoIndex,
		InterfaceUpcast:      semanticabi.NoIndex,
		InterfaceUpcastCount: 0,
		Constraint:           semanticabi.NoIndex,
	}
	if target, ok := locals[fullName]; ok {
		record.Kind = semanticabi.CallTargetLocal
		record.PackageName = builder.symbol(packageName)
		record.TargetFunction = target
	} else if qualifier, member, ok := splitQualified(fullName); ok {
		record.Name = builder.symbol(member)
		if imported, exists := imports[qualifier]; exists {
			record.Kind = semanticabi.CallTargetImported
			record.PackageName = builder.symbol(imported)
			record.OwnerType = builder.typeIndex(qualifier)
		} else {
			record.Kind = semanticabi.CallTargetMember
			record.OwnerType = builder.typeIndex("dynamic")
		}
	}
	if name, effectKind, ok := hostCapabilityName(fullName, imports, options); ok {
		record.Capability = builder.capability(name, effectKind)
		builder.feature(
			semanticabi.ProgramFeatureHostEffect, name, source,
			semanticabi.NoIndex, initializer,
		)
	}
	if name, effectKind, ok := concurrencyCapabilityName(fullName, imports, concurrencyContext); ok {
		record.Capability = builder.capability(name, effectKind)
		builder.feature(
			semanticabi.ProgramFeatureConcurrency, name, source,
			semanticabi.NoIndex, initializer,
		)
	}
	builder.program.Calls = append(builder.program.Calls, record)
	return nil
}

func isExecutableTopLevel(statement ast.Statement) bool {
	switch statement.(type) {
	case *ast.FunctionDefinition,
		*ast.StructDefinition,
		*ast.UnionDefinition,
		*ast.TypeAliasDefinition,
		*ast.InterfaceDefinition,
		*ast.ImplementationDefinition,
		*ast.MethodsDefinition,
		*ast.ExternFunctionBody,
		*ast.ExportStatement:
		return false
	default:
		_, ok := statement.(ast.Expression)
		return ok
	}
}

func topLevelGlobal(statement ast.Statement) (string, ast.TypeExpression, bool) {
	assignment, ok := statement.(*ast.AssignmentExpression)
	if !ok || assignment.Operator != ast.AssignmentDeclare {
		return "", nil, false
	}
	switch target := assignment.Left.(type) {
	case *ast.Identifier:
		return target.Name, inferredInitializerType(assignment.Right), true
	case *ast.TypedPattern:
		name, ok := patternNameFromAST(target.Pattern)
		return name, target.TypeAnnotation, ok
	default:
		return "", nil, false
	}
}

func patternNameFromAST(pattern ast.Pattern) (string, bool) {
	identifier, ok := pattern.(*ast.Identifier)
	if !ok || identifier == nil {
		return "", false
	}
	return identifier.Name, true
}

func inferredInitializerType(expression ast.Expression) ast.TypeExpression {
	switch value := expression.(type) {
	case *ast.IntegerLiteral:
		if value.IntegerType != nil {
			return ast.Ty(string(*value.IntegerType))
		}
		return ast.Ty("i32")
	case *ast.FloatLiteral:
		if value.FloatType != nil {
			return ast.Ty(string(*value.FloatType))
		}
		return ast.Ty("f64")
	case *ast.StringLiteral:
		return ast.Ty("String")
	case *ast.BooleanLiteral:
		return ast.Ty("bool")
	case *ast.CharLiteral:
		return ast.Ty("char")
	default:
		return ast.Ty("dynamic")
	}
}
