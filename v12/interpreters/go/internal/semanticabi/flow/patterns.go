package flow

import (
	"encoding/binary"
	"fmt"
	"math"
	"unicode"
	"unicode/utf8"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func emptyPatternRecord(kind semanticabi.PatternKind) semanticabi.PatternRecord {
	return semanticabi.PatternRecord{
		Kind:        kind,
		Type:        semanticabi.NoIndex,
		Constant:    semanticabi.NoIndex,
		Binding:     semanticabi.NoIndex,
		Child:       semanticabi.NoIndex,
		RestBinding: semanticabi.NoIndex,
	}
}

func (lower *lowerer) freezePattern(
	pattern ast.Pattern,
	expectedType uint32,
) (uint32, error) {
	if pattern == nil {
		return 0, fmt.Errorf("semanticabi flow: nil match pattern")
	}
	index := uint32(len(lower.image.Patterns))
	lower.image.Patterns = append(
		lower.image.Patterns,
		emptyPatternRecord(semanticabi.PatternWildcard),
	)
	record := emptyPatternRecord(semanticabi.PatternWildcard)
	switch value := pattern.(type) {
	case *ast.WildcardPattern:
		record.Kind = semanticabi.PatternWildcard
	case *ast.Identifier:
		if value == nil || value.Name == "" || value.Name == "_" {
			record.Kind = semanticabi.PatternWildcard
			break
		}
		first, _ := utf8.DecodeRuneInString(value.Name)
		if unicode.IsUpper(first) {
			// A type-style identifier in pattern position is the canonical
			// singleton/zero-field nominal pattern, not a new binding.
			record.Kind = semanticabi.PatternStruct
			record.Type = lower.tables.typeIndex(value.Name)
			break
		}
		record.Kind = semanticabi.PatternBinding
		record.Binding = lower.addPatternBinding(value.Name, expectedType)
	case *ast.LiteralPattern:
		if value == nil || value.Literal == nil {
			return 0, fmt.Errorf("semanticabi flow: empty literal match pattern")
		}
		constant, err := lower.patternLiteralConstant(value.Literal)
		if err != nil {
			return 0, err
		}
		record.Kind = semanticabi.PatternLiteral
		record.Constant = constant
	case *ast.TypedPattern:
		if value == nil || value.Pattern == nil || value.TypeAnnotation == nil {
			return 0, fmt.Errorf("semanticabi flow: incomplete typed match pattern")
		}
		record.Kind = semanticabi.PatternTyped
		record.Type = lower.tables.typeIndex(
			lower.normalizedTypeName(value.TypeAnnotation),
		)
		child, err := lower.freezePattern(value.Pattern, record.Type)
		if err != nil {
			return 0, err
		}
		record.Child = child
	case *ast.StructPattern:
		if value == nil {
			return 0, fmt.Errorf("semanticabi flow: nil struct match pattern")
		}
		record.Kind = semanticabi.PatternStruct
		if value.StructType != nil && value.StructType.Name != "" {
			record.Type = lower.tables.typeIndex(value.StructType.Name)
		}
		edges, err := lower.freezeStructPatternEdges(value)
		if err != nil {
			return 0, err
		}
		record.EdgeStart = uint32(len(lower.image.PatternEdges))
		record.EdgeCount = uint32(len(edges))
		lower.image.PatternEdges = append(lower.image.PatternEdges, edges...)
	case *ast.ArrayPattern:
		if value == nil {
			return 0, fmt.Errorf("semanticabi flow: nil Array match pattern")
		}
		record.Kind = semanticabi.PatternArray
		record.Type = lower.tables.typeIndex("Array")
		edges, err := lower.freezeArrayPatternEdges(value)
		if err != nil {
			return 0, err
		}
		record.EdgeStart = uint32(len(lower.image.PatternEdges))
		record.EdgeCount = uint32(len(edges))
		lower.image.PatternEdges = append(lower.image.PatternEdges, edges...)
		if value.RestPattern != nil {
			record.Flags |= semanticabi.PatternFlagHasRest
			switch rest := value.RestPattern.(type) {
			case *ast.WildcardPattern:
			case *ast.Identifier:
				if rest != nil && rest.Name != "" && rest.Name != "_" {
					record.RestBinding = lower.addPatternBinding(
						rest.Name,
						record.Type,
					)
				}
			default:
				return 0, fmt.Errorf(
					"semanticabi flow: unsupported Array rest pattern %T",
					value.RestPattern,
				)
			}
		}
	default:
		return 0, fmt.Errorf(
			"semanticabi flow: unsupported match pattern %T",
			pattern,
		)
	}
	lower.image.Patterns[index] = record
	return index, nil
}

func (lower *lowerer) freezeStructPatternEdges(
	pattern *ast.StructPattern,
) ([]semanticabi.PatternEdge, error) {
	edges := make([]semanticabi.PatternEdge, 0, len(pattern.Fields))
	for index, field := range pattern.Fields {
		if field == nil || field.Pattern == nil {
			return nil, fmt.Errorf(
				"semanticabi flow: incomplete struct pattern field %d",
				index,
			)
		}
		edge := semanticabi.PatternEdge{
			Kind:     semanticabi.PatternSelectorPositionalField,
			Selector: uint32(index),
			Binding:  semanticabi.NoIndex,
			Type:     semanticabi.NoIndex,
		}
		if !pattern.IsPositional {
			name := ""
			if field.FieldName != nil {
				name = field.FieldName.Name
			}
			if name == "" {
				name, _ = patternFieldBindingName(field.Pattern)
			}
			if name == "" {
				return nil, fmt.Errorf(
					"semanticabi flow: named struct pattern field %d has no name",
					index,
				)
			}
			edge.Kind = semanticabi.PatternSelectorNamedField
			edge.Selector = lower.tables.symbol(name)
		}
		expectedType := lower.dynamicType()
		if field.TypeAnnotation != nil {
			edge.Type = lower.tables.typeIndex(
				lower.normalizedTypeName(field.TypeAnnotation),
			)
			expectedType = edge.Type
		}
		child, err := lower.freezePattern(field.Pattern, expectedType)
		if err != nil {
			return nil, err
		}
		edge.Pattern = child
		if field.Binding != nil &&
			field.Binding.Name != "" &&
			field.Binding.Name != "_" {
			edge.Binding = lower.addPatternBinding(
				field.Binding.Name,
				expectedType,
			)
		}
		edges = append(edges, edge)
	}
	return edges, nil
}

func (lower *lowerer) freezeArrayPatternEdges(
	pattern *ast.ArrayPattern,
) ([]semanticabi.PatternEdge, error) {
	edges := make([]semanticabi.PatternEdge, 0, len(pattern.Elements))
	for index, element := range pattern.Elements {
		if element == nil {
			return nil, fmt.Errorf(
				"semanticabi flow: empty Array pattern element %d",
				index,
			)
		}
		child, err := lower.freezePattern(element, lower.dynamicType())
		if err != nil {
			return nil, err
		}
		edges = append(edges, semanticabi.PatternEdge{
			Kind:     semanticabi.PatternSelectorArrayElement,
			Selector: uint32(index),
			Pattern:  child,
			Binding:  semanticabi.NoIndex,
			Type:     semanticabi.NoIndex,
		})
	}
	return edges, nil
}

func (lower *lowerer) addPatternBinding(name string, typeID uint32) uint32 {
	index := uint32(len(lower.image.PatternBinds))
	lower.image.PatternBinds = append(
		lower.image.PatternBinds,
		semanticabi.PatternBindingRecord{
			Name: lower.tables.symbol(name),
			Type: typeID,
		},
	)
	return index
}

func patternFieldBindingName(pattern ast.Pattern) (string, bool) {
	switch value := pattern.(type) {
	case *ast.Identifier:
		if value != nil && value.Name != "" && value.Name != "_" {
			return value.Name, true
		}
	case *ast.TypedPattern:
		if value != nil {
			return patternFieldBindingName(value.Pattern)
		}
	}
	return "", false
}

func (lower *lowerer) patternLiteralConstant(literal ast.Literal) (uint32, error) {
	var tag, aux uint32
	var data []byte
	switch value := literal.(type) {
	case *ast.IntegerLiteral:
		tag, aux, data = semanticabi.TagKindInteger,
			integerAux(value.IntegerType),
			signedMagnitude(value.Value)
	case *ast.FloatLiteral:
		tag, aux = semanticabi.TagKindFloat, floatAux(value.FloatType)
		data = make([]byte, 8)
		binary.LittleEndian.PutUint64(data, math.Float64bits(value.Value))
	case *ast.StringLiteral:
		tag, data = semanticabi.TagKindString, []byte(value.Value)
	case *ast.BooleanLiteral:
		tag, data = semanticabi.TagKindBool, []byte{0}
		if value.Value {
			data[0] = 1
		}
	case *ast.CharLiteral:
		tag, data = semanticabi.TagKindChar, []byte(value.Value)
	case *ast.NilLiteral:
		tag = semanticabi.TagKindNil
	default:
		return 0, fmt.Errorf(
			"semanticabi flow: unsupported literal match value %T",
			literal,
		)
	}
	return lower.tables.constant(tag, aux, data), nil
}
