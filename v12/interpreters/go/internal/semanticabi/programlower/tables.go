package programlower

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

type sourceKey struct {
	startLine, startColumn uint32
	endLine, endColumn     uint32
	callsite               uint32
}

type definitionNode struct {
	node ast.Node
}

type programBuilder struct {
	program           *semanticabi.ProgramImage
	symbols           map[string]uint32
	types             map[string]uint32
	sources           map[sourceKey]uint32
	capabilities      map[string]uint32
	sourceFile        uint32
	definitionNodes   []definitionNode
	defaultFunctions  map[*ast.FunctionSignature]*ast.FunctionDefinition
	interfaceDefaults map[string]bool
}

func newProgramBuilder(sourcePath string, programID uint64) *programBuilder {
	builder := &programBuilder{
		program: &semanticabi.ProgramImage{
			Header: semanticabi.CurrentProgramHeader(programID),
		},
		symbols:      make(map[string]uint32),
		types:        make(map[string]uint32),
		sources:      make(map[sourceKey]uint32),
		capabilities: make(map[string]uint32),
		defaultFunctions: make(
			map[*ast.FunctionSignature]*ast.FunctionDefinition,
		),
	}
	builder.sourceFile = builder.symbol(sourcePath)
	builder.typeIndex("dynamic")
	builder.typeIndex("void")
	builder.typeIndex("bool")
	return builder
}

func (builder *programBuilder) symbol(value string) uint32 {
	if index, ok := builder.symbols[value]; ok {
		return index
	}
	index := uint32(len(builder.program.Strings))
	builder.program.Strings = append(builder.program.Strings, value)
	builder.symbols[value] = index
	return index
}

func (builder *programBuilder) typeIndex(name string) uint32 {
	if name == "" {
		name = "dynamic"
	}
	if index, ok := builder.types[name]; ok {
		return index
	}
	index := uint32(len(builder.program.Types))
	builder.program.Types = append(builder.program.Types, semanticabi.TypeRecord{
		Name: builder.symbol(name),
	})
	builder.types[name] = index
	return index
}

func (builder *programBuilder) source(node ast.Node, callsite uint32) (uint32, error) {
	span := node.Span()
	positions := []int{span.Start.Line, span.Start.Column, span.End.Line, span.End.Column}
	for _, position := range positions {
		if position < 0 {
			return 0, fmt.Errorf("semanticabi program lowering: negative source position for %s", node.NodeType())
		}
	}
	key := sourceKey{
		startLine: uint32(span.Start.Line), startColumn: uint32(span.Start.Column),
		endLine: uint32(span.End.Line), endColumn: uint32(span.End.Column),
		callsite: callsite,
	}
	if index, ok := builder.sources[key]; ok {
		return index, nil
	}
	index := uint32(len(builder.program.Sources))
	builder.program.Sources = append(builder.program.Sources, semanticabi.ProgramSource{
		File: builder.sourceFile, StartLine: key.startLine, StartColumn: key.startColumn,
		EndLine: key.endLine, EndColumn: key.endColumn, Callsite: callsite,
	})
	builder.sources[key] = index
	return index, nil
}

func (builder *programBuilder) capability(name string, effectKind semanticabi.ProgramEffectKind) uint32 {
	if index, ok := builder.capabilities[name]; ok {
		return index
	}
	index := uint32(len(builder.program.Capabilities))
	builder.program.Capabilities = append(builder.program.Capabilities, semanticabi.ProgramCapability{
		Name: builder.symbol(name), EffectKind: effectKind,
	})
	builder.capabilities[name] = index
	return index
}

func (builder *programBuilder) feature(kind semanticabi.ProgramFeatureKind, name string, source, ownerFunction, ownerInitializer uint32) {
	nameID := builder.symbol(name)
	for _, current := range builder.program.Features {
		if current.Kind == kind && current.Name == nameID && current.Source == source &&
			current.OwnerFunction == ownerFunction && current.OwnerInitializer == ownerInitializer {
			return
		}
	}
	builder.program.Features = append(builder.program.Features, semanticabi.ProgramFeature{
		Kind: kind, Name: nameID, Source: source,
		OwnerFunction: ownerFunction, OwnerInitializer: ownerInitializer,
	})
}
