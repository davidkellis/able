package programlower

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

func collectFunctionConstraints(
	builder *programBuilder,
	entries []functionEntry,
	imports map[string]string,
	packageName string,
) error {
	for _, entry := range entries {
		if err := collectConstraintScope(
			builder,
			entry.index,
			entry.source,
			entry.function.GenericParams,
			entry.function.InferredGenericParams,
			entry.function.WhereClause,
			imports,
			packageName,
			false,
		); err != nil {
			return fmt.Errorf("semanticabi program lowering: function %s constraints: %w", entry.qualified, err)
		}
		var nestedErr error
		ast.Walk(entry.function.Body, func(node ast.Node) bool {
			if nestedErr != nil {
				return false
			}
			lambda, ok := node.(*ast.LambdaExpression)
			if !ok {
				return true
			}
			scope, err := builder.source(lambda, semanticabi.NoIndex)
			if err != nil {
				nestedErr = err
				return false
			}
			nestedErr = collectConstraintScope(
				builder,
				entry.index,
				scope,
				lambda.GenericParams,
				nil,
				lambda.WhereClause,
				imports,
				packageName,
				true,
			)
			return nestedErr == nil
		})
		if nestedErr != nil {
			return fmt.Errorf("semanticabi program lowering: function %s lambda constraints: %w", entry.qualified, nestedErr)
		}
	}
	return nil
}

func collectConstraintScope(
	builder *programBuilder,
	owner, scope uint32,
	explicit, inferred []*ast.GenericParameter,
	where []*ast.WhereClauseConstraint,
	imports map[string]string,
	packageName string,
	lambda bool,
) error {
	parameters := make(map[string]uint32, len(explicit)+len(inferred))
	add := func(generic *ast.GenericParameter, inferredParameter bool) error {
		if generic == nil || generic.Name == nil || generic.Name.Name == "" {
			return fmt.Errorf("generic parameter has no name")
		}
		name := generic.Name.Name
		flags := uint32(0)
		if inferredParameter || generic.IsInferred {
			flags |= semanticabi.ProgramGenericParameterInferred
		}
		if lambda {
			flags |= semanticabi.ProgramGenericParameterLambda
		}
		parameter, duplicate := parameters[name]
		if duplicate {
			builder.program.GenericParameters[parameter].Flags |= flags
		} else {
			source, err := builder.source(generic, semanticabi.NoIndex)
			if err != nil {
				return err
			}
			parameter = uint32(len(builder.program.GenericParameters))
			parameters[name] = parameter
			builder.program.GenericParameters = append(
				builder.program.GenericParameters,
				semanticabi.ProgramGenericParameter{
					OwnerFunction: owner,
					Scope:         scope,
					Name:          builder.symbol(name),
					Source:        source,
					Flags:         flags,
				},
			)
		}
		for _, constraint := range generic.Constraints {
			if err := appendProgramConstraint(
				builder,
				owner,
				scope,
				parameter,
				name,
				constraint,
				imports,
				packageName,
				semanticabi.ProgramConstraintInline,
			); err != nil {
				return err
			}
		}
		return nil
	}
	for _, generic := range explicit {
		if err := add(generic, false); err != nil {
			return err
		}
	}
	for _, generic := range inferred {
		if err := add(generic, true); err != nil {
			return err
		}
	}
	for _, clause := range where {
		if clause == nil {
			continue
		}
		subject := typeName(clause.TypeParam)
		parameter, ok := parameters[subject]
		if !ok {
			base := programBaseTypeName(subject)
			parameter, ok = parameters[base]
			if !ok {
				source, err := builder.source(clause.TypeParam, semanticabi.NoIndex)
				if err != nil {
					return err
				}
				flags := semanticabi.ProgramGenericParameterInferred |
					semanticabi.ProgramGenericParameterAmbient
				if lambda {
					flags |= semanticabi.ProgramGenericParameterLambda
				}
				parameter = uint32(len(builder.program.GenericParameters))
				parameters[base] = parameter
				builder.program.GenericParameters = append(
					builder.program.GenericParameters,
					semanticabi.ProgramGenericParameter{
						OwnerFunction: owner, Scope: scope,
						Name: builder.symbol(base), Source: source, Flags: flags,
					},
				)
				ok = true
			}
		}
		if !ok {
			return fmt.Errorf("where-clause subject %s is not a generic parameter", subject)
		}
		for _, constraint := range clause.Constraints {
			if err := appendProgramConstraint(
				builder,
				owner,
				scope,
				parameter,
				subject,
				constraint,
				imports,
				packageName,
				0,
			); err != nil {
				return err
			}
		}
	}
	return nil
}

func appendProgramConstraint(
	builder *programBuilder,
	owner, scope, parameter uint32,
	subject string,
	constraint *ast.InterfaceConstraint,
	imports map[string]string,
	packageName string,
	flags uint32,
) error {
	if constraint == nil || constraint.InterfaceType == nil {
		return fmt.Errorf("generic constraint has no interface type")
	}
	source, err := builder.source(constraint, semanticabi.NoIndex)
	if err != nil {
		return err
	}
	interfaceType := typeName(constraint.InterfaceType)
	for _, existing := range builder.program.Constraints {
		if existing.OwnerFunction == owner && existing.Scope == scope &&
			existing.GenericParameter == parameter &&
			builder.program.Strings[builder.program.Types[existing.SubjectType].Name] == subject &&
			builder.program.Strings[builder.program.Types[existing.InterfaceType].Name] == interfaceType {
			return nil
		}
	}
	interfacePackage := constraintInterfacePackage(interfaceType, imports, packageName)
	builder.program.Constraints = append(
		builder.program.Constraints,
		semanticabi.ProgramConstraint{
			OwnerFunction:       owner,
			Scope:               scope,
			GenericParameter:    parameter,
			SubjectType:         builder.typeIndex(subject),
			InterfacePackage:    builder.symbol(interfacePackage),
			InterfaceType:       builder.typeIndex(interfaceType),
			InterfaceDefinition: semanticabi.NoIndex,
			Source:              source,
			Flags:               flags,
		},
	)
	return nil
}

func constraintInterfacePackage(name string, imports map[string]string, packageName string) string {
	base := programBaseTypeName(name)
	if imported := imports[base]; imported != "" {
		return imported
	}
	if qualifier, _, ok := splitQualified(name); ok {
		if imported := imports[qualifier]; imported != "" {
			return imported
		}
	}
	return packageName
}

func (merger *programMerger) mergeFunctionConstraints(
	source *semanticabi.ProgramImage,
	stringMap, typeMap []uint32,
	sourceOffset, functionOffset uint32,
) {
	genericOffset := uint32(len(merger.program.GenericParameters))
	for _, value := range source.GenericParameters {
		merger.program.GenericParameters = append(
			merger.program.GenericParameters,
			semanticabi.ProgramGenericParameter{
				OwnerFunction: functionOffset + value.OwnerFunction,
				Scope:         sourceOffset + value.Scope,
				Name:          stringMap[value.Name],
				Source:        sourceOffset + value.Source,
				Flags:         value.Flags,
			},
		)
	}
	for _, value := range source.Constraints {
		merger.program.Constraints = append(
			merger.program.Constraints,
			semanticabi.ProgramConstraint{
				OwnerFunction:       functionOffset + value.OwnerFunction,
				Scope:               sourceOffset + value.Scope,
				GenericParameter:    genericOffset + value.GenericParameter,
				SubjectType:         typeMap[value.SubjectType],
				InterfacePackage:    stringMap[value.InterfacePackage],
				InterfaceType:       typeMap[value.InterfaceType],
				InterfaceDefinition: semanticabi.NoIndex,
				Source:              sourceOffset + value.Source,
				Flags:               value.Flags &^ semanticabi.ProgramConstraintResolved,
			},
		)
	}
}

func freezeProgramConstraints(program *semanticabi.ProgramImage) {
	for index := range program.Constraints {
		record := &program.Constraints[index]
		record.InterfaceDefinition = semanticabi.NoIndex
		record.Flags &^= semanticabi.ProgramConstraintResolved
		name := programTypeName(program, record.InterfaceType)
		definition, err := findProgramInterface(program, name, record.InterfacePackage)
		if err != nil {
			continue
		}
		// A constraint can be named through an imported type alias (the core
		// interface facade does this for kernel interfaces). Freeze the package
		// of the resolved interface definition so later validation and dispatch
		// use canonical provenance rather than the source-level import facade.
		record.InterfacePackage = program.Definitions[definition].Package
		record.InterfaceDefinition = definition
		record.Flags |= semanticabi.ProgramConstraintResolved
	}
}

func checkedConstraintDispatch(
	program *semanticabi.ProgramImage,
	owner uint32,
	call *ast.FunctionCall,
	module *driver.Module,
	check typechecker.CheckResult,
) (uint32, string, bool) {
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || member.Member == nil || module == nil || check.Inferred[module.Package] == nil {
		return semanticabi.NoIndex, "", false
	}
	typeParameter, ok := check.Inferred[module.Package][member.Object].(typechecker.TypeParameterType)
	if !ok || typeParameter.ParameterName == "" {
		return semanticabi.NoIndex, "", false
	}
	method := expressionName(member.Member)
	bestScope := semanticabi.NoIndex
	var candidates []uint32
	for index, constraint := range program.Constraints {
		if constraint.OwnerFunction != owner ||
			constraint.Flags&semanticabi.ProgramConstraintResolved == 0 ||
			program.Strings[program.GenericParameters[constraint.GenericParameter].Name] != typeParameter.ParameterName ||
			!programSourceContainsNode(program.Sources[constraint.Scope], call) ||
			!programInterfaceHasMethod(program, constraint.InterfaceDefinition, method) {
			continue
		}
		if bestScope == semanticabi.NoIndex || programSourceStrictlyContains(
			program.Sources[bestScope],
			program.Sources[constraint.Scope],
		) {
			bestScope = constraint.Scope
			candidates = candidates[:0]
		}
		if constraint.Scope == bestScope {
			candidates = append(candidates, uint32(index))
		}
	}
	if len(candidates) != 1 {
		return semanticabi.NoIndex, "", false
	}
	constraint := program.Constraints[candidates[0]]
	return candidates[0], program.Strings[program.Definitions[constraint.InterfaceDefinition].Name], true
}

func programInterfaceHasMethod(program *semanticabi.ProgramImage, definition uint32, name string) bool {
	closure, err := programInterfaceClosure(program, definition, nil)
	if err != nil {
		return false
	}
	for _, current := range closure {
		for _, signature := range programInterfaceSignatures(program, current) {
			if program.Strings[signature.Name] == name {
				return true
			}
		}
	}
	return false
}

func programSourceContainsNode(source semanticabi.ProgramSource, node ast.Node) bool {
	span := node.Span()
	return sourcePositionLessOrEqual(
		int(source.StartLine), int(source.StartColumn), span.Start.Line, span.Start.Column,
	) && sourcePositionLessOrEqual(
		span.End.Line, span.End.Column, int(source.EndLine), int(source.EndColumn),
	)
}

func programSourceStrictlyContains(outer, inner semanticabi.ProgramSource) bool {
	if outer.File != inner.File {
		return false
	}
	contains := sourcePositionLessOrEqual(
		int(outer.StartLine), int(outer.StartColumn), int(inner.StartLine), int(inner.StartColumn),
	) && sourcePositionLessOrEqual(
		int(inner.EndLine), int(inner.EndColumn), int(outer.EndLine), int(outer.EndColumn),
	)
	return contains && (outer.StartLine != inner.StartLine || outer.StartColumn != inner.StartColumn ||
		outer.EndLine != inner.EndLine || outer.EndColumn != inner.EndColumn)
}

func sourcePositionLessOrEqual(leftLine, leftColumn, rightLine, rightColumn int) bool {
	return leftLine < rightLine || leftLine == rightLine && leftColumn <= rightColumn
}
