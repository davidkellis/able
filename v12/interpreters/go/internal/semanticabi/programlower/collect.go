package programlower

import (
	"fmt"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func collectImports(builder *programBuilder, module *ast.Module) (map[string]string, error) {
	qualifiers := make(map[string]string)
	for _, statement := range module.Imports {
		pathParts := make([]string, 0, len(statement.PackagePath))
		for _, part := range statement.PackagePath {
			if part != nil {
				pathParts = append(pathParts, part.Name)
			}
		}
		path := strings.Join(pathParts, ".")
		if path == "" {
			return nil, fmt.Errorf("semanticabi program lowering: empty import path")
		}
		defaultQualifier := pathParts[len(pathParts)-1]
		if statement.Alias != nil {
			defaultQualifier = statement.Alias.Name
		}
		if len(statement.Selectors) == 0 {
			qualifiers[defaultQualifier] = path
			builder.program.Imports = append(builder.program.Imports, semanticabi.ProgramImport{
				Path:         builder.symbol(path),
				Qualifier:    builder.symbol(defaultQualifier),
				ImportedName: semanticabi.NoIndex,
				IsWildcard:   statement.IsWildcard,
			})
			continue
		}
		for _, selector := range statement.Selectors {
			if selector == nil || selector.Name == nil {
				return nil, fmt.Errorf("semanticabi program lowering: import %s has empty selector", path)
			}
			qualifier := selector.Name.Name
			if selector.Alias != nil {
				qualifier = selector.Alias.Name
			}
			qualifiers[qualifier] = path
			builder.program.Imports = append(builder.program.Imports, semanticabi.ProgramImport{
				Path:         builder.symbol(path),
				Qualifier:    builder.symbol(qualifier),
				ImportedName: builder.symbol(selector.Name.Name),
			})
		}
	}
	return qualifiers, nil
}

func collectDefinitionsAndFunctions(builder *programBuilder, module *ast.Module, packageName string) ([]functionEntry, error) {
	entries := make([]functionEntry, 0)
	for _, statement := range module.Body {
		switch value := statement.(type) {
		case *ast.FunctionDefinition:
			entry, err := makeFunctionEntry(builder, value, "")
			if err != nil {
				return nil, err
			}
			entries = append(entries, entry)
		case *ast.StructDefinition:
			if err := addNamedDefinition(builder, packageName, semanticabi.ProgramDefinitionStruct, value.ID, value, "", value.IsPrivate); err != nil {
				return nil, err
			}
		case *ast.UnionDefinition:
			if err := addNamedDefinition(builder, packageName, semanticabi.ProgramDefinitionUnion, value.ID, value, "", value.IsPrivate); err != nil {
				return nil, err
			}
		case *ast.TypeAliasDefinition:
			if err := addNamedDefinition(builder, packageName, semanticabi.ProgramDefinitionTypeAlias, value.ID, value, typeName(value.TargetType), value.IsPrivate); err != nil {
				return nil, err
			}
		case *ast.InterfaceDefinition:
			if err := addNamedDefinition(builder, packageName, semanticabi.ProgramDefinitionInterface, value.ID, value, typeName(value.SelfTypePattern), value.IsPrivate); err != nil {
				return nil, err
			}
			for _, signature := range value.Signatures {
				if signature == nil || signature.Name == nil {
					return nil, fmt.Errorf("semanticabi program lowering: interface signature has no name")
				}
				if err := addDefinition(builder, packageName, semanticabi.ProgramDefinitionFunctionSignature, qualifiedName(value.ID.Name, signature.Name.Name), signature, typeName(signature.ReturnType), false); err != nil {
					return nil, err
				}
				if signature.DefaultImpl != nil &&
					builder.interfaceDefaults[programBaseTypeName(value.ID.Name)] {
					defaultFunction := ast.NewFunctionDefinition(
						signature.Name,
						signature.Params,
						signature.DefaultImpl,
						signature.ReturnType,
						signature.GenericParams,
						signature.WhereClause,
						false,
						false,
					)
					builder.defaultFunctions[signature] = defaultFunction
					entry, err := makeFunctionEntry(
						builder,
						defaultFunction,
						value.ID.Name,
					)
					if err != nil {
						return nil, err
					}
					entry.qualified = "default:" +
						qualifiedName(value.ID.Name, signature.Name.Name)
					entries = append(entries, entry)
				}
			}
		case *ast.ImplementationDefinition:
			owner := typeName(value.TargetType)
			provenance := implementationProvenance(value)
			name := provenance
			if value.ImplName != nil {
				name = value.ImplName.Name
			}
			if err := addDefinition(builder, packageName, semanticabi.ProgramDefinitionImplementation, name, value, owner, value.IsPrivate); err != nil {
				return nil, err
			}
			nested, err := makeFunctionEntries(builder, value.Definitions, owner, provenance)
			if err != nil {
				return nil, err
			}
			entries = append(entries, nested...)
		case *ast.MethodsDefinition:
			owner := typeName(value.TargetType)
			if err := addDefinition(builder, packageName, semanticabi.ProgramDefinitionMethods, "methods:"+owner, value, owner, false); err != nil {
				return nil, err
			}
			nested, err := makeFunctionEntries(builder, value.Definitions, owner, owner)
			if err != nil {
				return nil, err
			}
			entries = append(entries, nested...)
		case *ast.ExternFunctionBody:
			if value.Signature == nil || value.Signature.ID == nil {
				return nil, fmt.Errorf("semanticabi program lowering: extern has no signature")
			}
			if err := addDefinition(builder, packageName, semanticabi.ProgramDefinitionExtern, value.Signature.ID.Name, value, typeName(value.Signature.ReturnType), false); err != nil {
				return nil, err
			}
			source, err := builder.source(value, semanticabi.NoIndex)
			if err != nil {
				return nil, err
			}
			builder.feature(
				semanticabi.ProgramFeatureExtern, string(value.Target), source,
				semanticabi.NoIndex, semanticabi.NoIndex,
			)
		}
	}
	return entries, nil
}

func makeFunctionEntries(builder *programBuilder, functions []*ast.FunctionDefinition, owner, qualification string) ([]functionEntry, error) {
	result := make([]functionEntry, 0, len(functions))
	for _, function := range functions {
		entry, err := makeFunctionEntry(builder, function, owner)
		if err != nil {
			return nil, err
		}
		entry.qualified = qualifiedName(qualification, entry.name)
		result = append(result, entry)
	}
	return result, nil
}

func makeFunctionEntry(builder *programBuilder, function *ast.FunctionDefinition, owner string) (functionEntry, error) {
	if function == nil || function.ID == nil {
		return functionEntry{}, fmt.Errorf("semanticabi program lowering: function has no name")
	}
	source, err := builder.source(function, semanticabi.NoIndex)
	if err != nil {
		return functionEntry{}, err
	}
	return functionEntry{
		function:  function,
		name:      function.ID.Name,
		qualified: qualifiedName(owner, function.ID.Name),
		owner:     owner,
		source:    source,
	}, nil
}

func addNamedDefinition(builder *programBuilder, packageName string, kind semanticabi.ProgramDefinitionKind, identifier *ast.Identifier, node ast.Node, target string, private bool) error {
	if identifier == nil {
		return fmt.Errorf("semanticabi program lowering: %s has no name", node.NodeType())
	}
	return addDefinition(builder, packageName, kind, identifier.Name, node, target, private)
}

func addDefinition(builder *programBuilder, packageName string, kind semanticabi.ProgramDefinitionKind, name string, node ast.Node, target string, private bool) error {
	source, err := builder.source(node, semanticabi.NoIndex)
	if err != nil {
		return err
	}
	targetType := semanticabi.NoIndex
	if target != "" {
		targetType = builder.typeIndex(target)
	}
	flags := uint32(0)
	if private {
		flags = 1
	}
	builder.program.Definitions = append(builder.program.Definitions, semanticabi.ProgramDefinition{
		Kind: kind, Package: builder.symbol(packageName), Name: builder.symbol(name),
		Source: source, TargetType: targetType, MemberStart: uint32(len(builder.program.DefinitionMembers)),
		Flags: flags,
	})
	builder.definitionNodes = append(builder.definitionNodes, definitionNode{node: node})
	return nil
}
