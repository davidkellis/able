package programlower

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func collectDefinitionMembers(builder *programBuilder, entries []functionEntry) error {
	if len(builder.definitionNodes) != len(builder.program.Definitions) {
		return fmt.Errorf("semanticabi program lowering: definition node catalogue mismatch")
	}
	definitions := make(map[ast.Node]uint32, len(builder.definitionNodes))
	for index, entry := range builder.definitionNodes {
		definitions[entry.node] = uint32(index)
	}
	functions := make(map[*ast.FunctionDefinition]uint32, len(entries))
	for _, entry := range entries {
		functions[entry.function] = entry.index
	}
	for index, entry := range builder.definitionNodes {
		definition := &builder.program.Definitions[index]
		definition.MemberStart = uint32(len(builder.program.DefinitionMembers))
		if err := addGenericMembers(builder, entry.node, definition.Source); err != nil {
			return err
		}
		switch value := entry.node.(type) {
		case *ast.StructDefinition:
			for _, field := range value.Fields {
				if field == nil {
					return fmt.Errorf("semanticabi program lowering: struct %s has nil field", identifierName(value.ID))
				}
				name := semanticabi.NoIndex
				if field.Name != nil {
					name = builder.symbol(field.Name.Name)
				}
				if err := appendDefinitionMember(builder, semanticabi.ProgramDefinitionMember{
					Kind: semanticabi.ProgramDefinitionMemberField, Name: name,
					Type:       builder.typeIndex(typeName(field.FieldType)),
					Definition: semanticabi.NoIndex, Function: semanticabi.NoIndex,
				}, field, definition.Source); err != nil {
					return err
				}
			}
		case *ast.UnionDefinition:
			for _, variant := range value.Variants {
				if err := appendDefinitionMember(builder, semanticabi.ProgramDefinitionMember{
					Kind: semanticabi.ProgramDefinitionMemberUnionVariant, Name: semanticabi.NoIndex,
					Type:       builder.typeIndex(typeName(variant)),
					Definition: semanticabi.NoIndex, Function: semanticabi.NoIndex,
				}, variant, definition.Source); err != nil {
					return err
				}
			}
		case *ast.InterfaceDefinition:
			for _, base := range value.BaseInterfaces {
				if err := appendDefinitionMember(builder, semanticabi.ProgramDefinitionMember{
					Kind: semanticabi.ProgramDefinitionMemberBaseInterface, Name: semanticabi.NoIndex,
					Type:       builder.typeIndex(typeName(base)),
					Definition: semanticabi.NoIndex, Function: semanticabi.NoIndex,
				}, base, definition.Source); err != nil {
					return err
				}
			}
			for _, signature := range value.Signatures {
				if signature == nil || signature.Name == nil {
					return fmt.Errorf("semanticabi program lowering: interface %s has unnamed signature", identifierName(value.ID))
				}
				defaultFunction := semanticabi.NoIndex
				if function := builder.defaultFunctions[signature]; function != nil {
					if index, ok := functions[function]; ok {
						defaultFunction = index
					}
				}
				if err := appendDefinitionMember(builder, semanticabi.ProgramDefinitionMember{
					Kind: semanticabi.ProgramDefinitionMemberInterfaceSignature,
					Name: builder.symbol(signature.Name.Name), Type: builder.typeIndex(typeName(signature.ReturnType)),
					Definition: definitions[signature], Function: defaultFunction,
				}, signature, definition.Source); err != nil {
					return err
				}
			}
		case *ast.ImplementationDefinition:
			if err := appendDefinitionMember(builder, semanticabi.ProgramDefinitionMember{
				Kind:       semanticabi.ProgramDefinitionMemberImplementationInterface,
				Name:       builder.symbol(identifierName(value.InterfaceName)),
				Type:       builder.typeIndex(typeName(value.TargetType)),
				Definition: semanticabi.NoIndex, Function: semanticabi.NoIndex,
			}, value.InterfaceName, definition.Source); err != nil {
				return err
			}
			for _, argument := range value.InterfaceArgs {
				if err := appendDefinitionMember(builder, semanticabi.ProgramDefinitionMember{
					Kind: semanticabi.ProgramDefinitionMemberInterfaceArgument, Name: semanticabi.NoIndex,
					Type:       builder.typeIndex(typeName(argument)),
					Definition: semanticabi.NoIndex, Function: semanticabi.NoIndex,
				}, argument, definition.Source); err != nil {
					return err
				}
			}
			if err := addMethodMembers(builder, value.Definitions, functions, definition.Source); err != nil {
				return err
			}
		case *ast.MethodsDefinition:
			if err := addMethodMembers(builder, value.Definitions, functions, definition.Source); err != nil {
				return err
			}
		case *ast.FunctionSignature:
			for _, parameter := range value.Params {
				if parameter == nil {
					return fmt.Errorf("semanticabi program lowering: signature has nil parameter")
				}
				if err := appendDefinitionMember(builder, semanticabi.ProgramDefinitionMember{
					Kind:       semanticabi.ProgramDefinitionMemberSignatureParameter,
					Name:       builder.symbol(patternName(parameter.Name)),
					Type:       builder.typeIndex(typeName(parameter.ParamType)),
					Definition: semanticabi.NoIndex, Function: semanticabi.NoIndex,
				}, parameter, definition.Source); err != nil {
					return err
				}
			}
		}
		definition.MemberCount = uint32(len(builder.program.DefinitionMembers)) - definition.MemberStart
	}
	return nil
}

func addMethodMembers(builder *programBuilder, methods []*ast.FunctionDefinition, functions map[*ast.FunctionDefinition]uint32, fallback uint32) error {
	for _, method := range methods {
		if method == nil || method.ID == nil {
			return fmt.Errorf("semanticabi program lowering: unnamed method")
		}
		function, ok := functions[method]
		if !ok {
			return fmt.Errorf("semanticabi program lowering: method %s has no function id", method.ID.Name)
		}
		if err := appendDefinitionMember(builder, semanticabi.ProgramDefinitionMember{
			Kind: semanticabi.ProgramDefinitionMemberMethod,
			Name: builder.symbol(method.ID.Name), Type: builder.typeIndex(typeName(method.ReturnType)),
			Definition: semanticabi.NoIndex, Function: function,
		}, method, fallback); err != nil {
			return err
		}
	}
	return nil
}

func addGenericMembers(builder *programBuilder, node ast.Node, fallback uint32) error {
	generics, where := definitionGenerics(node)
	for _, generic := range generics {
		if generic == nil || generic.Name == nil {
			return fmt.Errorf("semanticabi program lowering: definition has unnamed generic parameter")
		}
		flags := uint32(0)
		if generic.IsInferred {
			flags = 1
		}
		if err := appendDefinitionMember(builder, semanticabi.ProgramDefinitionMember{
			Kind: semanticabi.ProgramDefinitionMemberGenericParameter,
			Name: builder.symbol(generic.Name.Name), Type: semanticabi.NoIndex,
			Definition: semanticabi.NoIndex, Function: semanticabi.NoIndex, Flags: flags,
		}, generic, fallback); err != nil {
			return err
		}
		for _, constraint := range generic.Constraints {
			if constraint == nil {
				continue
			}
			if err := appendDefinitionMember(builder, semanticabi.ProgramDefinitionMember{
				Kind:       semanticabi.ProgramDefinitionMemberConstraint,
				Name:       builder.symbol(generic.Name.Name),
				Type:       builder.typeIndex(typeName(constraint.InterfaceType)),
				Definition: semanticabi.NoIndex, Function: semanticabi.NoIndex,
			}, constraint, fallback); err != nil {
				return err
			}
		}
	}
	for _, clause := range where {
		if clause == nil {
			continue
		}
		subject := typeName(clause.TypeParam)
		for _, constraint := range clause.Constraints {
			if constraint == nil {
				continue
			}
			if err := appendDefinitionMember(builder, semanticabi.ProgramDefinitionMember{
				Kind: semanticabi.ProgramDefinitionMemberConstraint,
				Name: builder.symbol(subject), Type: builder.typeIndex(typeName(constraint.InterfaceType)),
				Definition: semanticabi.NoIndex, Function: semanticabi.NoIndex,
			}, constraint, fallback); err != nil {
				return err
			}
		}
	}
	return nil
}

func definitionGenerics(node ast.Node) ([]*ast.GenericParameter, []*ast.WhereClauseConstraint) {
	switch value := node.(type) {
	case *ast.StructDefinition:
		return value.GenericParams, value.WhereClause
	case *ast.UnionDefinition:
		return value.GenericParams, value.WhereClause
	case *ast.TypeAliasDefinition:
		return value.GenericParams, value.WhereClause
	case *ast.InterfaceDefinition:
		return value.GenericParams, value.WhereClause
	case *ast.ImplementationDefinition:
		return value.GenericParams, value.WhereClause
	case *ast.MethodsDefinition:
		return value.GenericParams, value.WhereClause
	case *ast.FunctionSignature:
		return value.GenericParams, value.WhereClause
	default:
		return nil, nil
	}
}

func appendDefinitionMember(builder *programBuilder, member semanticabi.ProgramDefinitionMember, node ast.Node, fallback uint32) error {
	source := fallback
	if node != nil {
		var err error
		source, err = builder.source(node, semanticabi.NoIndex)
		if err != nil {
			return err
		}
	}
	member.Source = source
	builder.program.DefinitionMembers = append(builder.program.DefinitionMembers, member)
	return nil
}
