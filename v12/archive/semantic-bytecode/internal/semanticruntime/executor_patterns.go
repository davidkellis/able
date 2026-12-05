package semanticruntime

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"able/interpreter-go/internal/semanticabi"
)

func (executor *Executor) matchClausePattern(
	code *executableCode,
	siteID uint32,
	clauseOffset uint32,
	subject executionValue,
	values []executionValue,
) ([]executionValue, bool, error) {
	if int(siteID) >= len(code.image.MatchSites) {
		return nil, false, fmt.Errorf(
			"semanticruntime: match site %d is outside image",
			siteID,
		)
	}
	site := code.image.MatchSites[siteID]
	if clauseOffset >= site.ClauseCount {
		return nil, false, fmt.Errorf(
			"semanticruntime: match clause %d is outside site %d",
			clauseOffset,
			siteID,
		)
	}
	clause := code.image.MatchClauses[site.ClauseStart+clauseOffset]
	bindingCount := int(clause.BindingCount)
	if cap(values) < bindingCount {
		values = make([]executionValue, bindingCount)
	} else {
		values = values[:bindingCount]
		clear(values)
	}
	matched, err := executor.matchPattern(
		code,
		clause,
		clause.Pattern,
		subject,
		values,
	)
	if err != nil || !matched {
		clear(values)
		return values[:0], matched, err
	}
	return values, true, nil
}

func (executor *Executor) matchPattern(
	code *executableCode,
	clause semanticabi.MatchClauseRecord,
	patternID uint32,
	subject executionValue,
	bindings []executionValue,
) (bool, error) {
	pattern := code.image.Patterns[patternID]
	switch pattern.Kind {
	case semanticabi.PatternWildcard:
		return true, nil
	case semanticabi.PatternBinding:
		return executor.setPatternBinding(
			clause,
			pattern.Binding,
			subject,
			bindings,
		)
	case semanticabi.PatternLiteral:
		return executor.matchPatternLiteral(
			code.image.Constants[pattern.Constant],
			subject,
		)
	case semanticabi.PatternTyped:
		matched, err := executor.typeTest(
			subject,
			code.typeName(pattern.Type),
		)
		if err != nil || !matched {
			return matched, err
		}
		return executor.matchPattern(
			code,
			clause,
			pattern.Child,
			subject,
			bindings,
		)
	case semanticabi.PatternStruct:
		return executor.matchStructPattern(
			code,
			clause,
			pattern,
			subject,
			bindings,
		)
	case semanticabi.PatternArray:
		return executor.matchArrayPattern(
			code,
			clause,
			pattern,
			subject,
			bindings,
		)
	default:
		return false, fmt.Errorf(
			"semanticruntime: unsupported pattern kind %d",
			pattern.Kind,
		)
	}
}

func (executor *Executor) setPatternBinding(
	clause semanticabi.MatchClauseRecord,
	binding uint32,
	value executionValue,
	values []executionValue,
) (bool, error) {
	if binding == semanticabi.NoIndex {
		return true, nil
	}
	if binding < clause.BindingStart ||
		binding >= clause.BindingStart+clause.BindingCount {
		return false, fmt.Errorf(
			"semanticruntime: pattern binding %d escapes clause",
			binding,
		)
	}
	values[binding-clause.BindingStart] = value
	return true, nil
}

func (executor *Executor) matchPatternLiteral(
	constant semanticabi.ConstantRecord,
	subject executionValue,
) (bool, error) {
	switch constant.Tag {
	case semanticabi.TagKindNil:
		return subject.tag() == semanticabi.TagKindNil, nil
	case semanticabi.TagKindBool:
		expected := len(constant.Data) != 0 && constant.Data[0] != 0
		return subject.tag() == semanticabi.TagKindBool &&
			(subject.payload() != 0) == expected, nil
	case semanticabi.TagKindString:
		if subject.tag() != semanticabi.TagKindString {
			return false, nil
		}
		value, err := executor.stringValue(subject)
		return value == string(constant.Data), err
	case semanticabi.TagKindChar:
		if subject.tag() != semanticabi.TagKindChar {
			return false, nil
		}
		value, size := utf8.DecodeRune(constant.Data)
		if value == utf8.RuneError && size == 0 {
			return false, fmt.Errorf("semanticruntime: empty char pattern")
		}
		return subject.payload() == uint64(value), nil
	case semanticabi.TagKindInteger, semanticabi.TagKindFloat:
		expected, err := executor.loadConstant(constant)
		if err != nil {
			return false, err
		}
		equal, err := executor.binary("==", "bool", subject, expected)
		if err != nil {
			return false, nil
		}
		return valueBool(equal)
	default:
		return false, fmt.Errorf(
			"semanticruntime: unsupported literal pattern tag %d",
			constant.Tag,
		)
	}
}

func (executor *Executor) matchStructPattern(
	code *executableCode,
	clause semanticabi.MatchClauseRecord,
	pattern semanticabi.PatternRecord,
	subject executionValue,
	bindings []executionValue,
) (bool, error) {
	value, err := executor.patternStructSubject(subject)
	if err != nil {
		return false, err
	}
	if pattern.Type != semanticabi.NoIndex {
		matched, err := executor.typeTest(value, code.typeName(pattern.Type))
		if err != nil || !matched {
			return matched, err
		}
	}
	if value.tag() == semanticabi.TagKindTypeRef {
		return pattern.EdgeCount == 0, nil
	}
	if value.tag() == semanticabi.TagKindIteratorEnd {
		return pattern.EdgeCount == 0, nil
	}
	if value.tag() != semanticabi.TagKindStructInstance {
		return false, nil
	}
	slot, err := executor.instance.Heap().resolveSlot(
		semanticabi.ObjectID(value.payload()),
	)
	if err != nil {
		return false, err
	}
	if slot.object.LayoutID != semanticabi.LayoutStructInstance ||
		len(slot.object.Fields) < 2 {
		return false, fmt.Errorf("semanticruntime: malformed struct pattern subject")
	}
	fields := slot.object.Fields[1].Cells
	if pattern.EdgeCount != 0 &&
		code.image.PatternEdges[pattern.EdgeStart].Kind ==
			semanticabi.PatternSelectorPositionalField &&
		int(pattern.EdgeCount) != len(fields) {
		return false, nil
	}
	for edgeIndex := pattern.EdgeStart; edgeIndex < pattern.EdgeStart+pattern.EdgeCount; edgeIndex++ {
		edge := code.image.PatternEdges[edgeIndex]
		var field executionValue
		switch edge.Kind {
		case semanticabi.PatternSelectorNamedField:
			field, err = executor.getMember(
				value,
				code.image.Strings[edge.Selector],
			)
		case semanticabi.PatternSelectorPositionalField:
			if int(edge.Selector) >= len(fields) {
				return false, nil
			}
			field = executionCell(fields[edge.Selector])
		default:
			return false, fmt.Errorf(
				"semanticruntime: selector %d is not a struct field",
				edge.Kind,
			)
		}
		if err != nil {
			return false, nil
		}
		if edge.Type != semanticabi.NoIndex {
			matched, typeErr := executor.typeTest(
				field,
				code.typeName(edge.Type),
			)
			if typeErr != nil || !matched {
				return matched, typeErr
			}
		}
		matched, matchErr := executor.matchPattern(
			code,
			clause,
			edge.Pattern,
			field,
			bindings,
		)
		if matchErr != nil || !matched {
			return matched, matchErr
		}
		if _, bindErr := executor.setPatternBinding(
			clause,
			edge.Binding,
			field,
			bindings,
		); bindErr != nil {
			return false, bindErr
		}
	}
	return true, nil
}

func (executor *Executor) patternStructSubject(
	value executionValue,
) (executionValue, error) {
	if value.tag() != semanticabi.TagKindError {
		return value, nil
	}
	slot, err := executor.instance.Heap().resolveSlot(
		semanticabi.ObjectID(value.payload()),
	)
	if err != nil {
		return executionValue{}, err
	}
	if slot.object.LayoutID != semanticabi.LayoutError ||
		len(slot.object.Fields) < 2 ||
		len(slot.object.Fields[1].Cells) == 0 {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: malformed Error pattern subject",
		)
	}
	return executionCell(slot.object.Fields[1].Cells[0]), nil
}

func (executor *Executor) matchArrayPattern(
	code *executableCode,
	clause semanticabi.MatchClauseRecord,
	pattern semanticabi.PatternRecord,
	subject executionValue,
	bindings []executionValue,
) (bool, error) {
	if subject.tag() != semanticabi.TagKindArray {
		return false, nil
	}
	array, err := executor.arrayObject([]executionValue{subject}, 1)
	if err != nil {
		return false, err
	}
	elements := array.object.Fields[0].Cells
	required := int(pattern.EdgeCount)
	hasRest := pattern.Flags&semanticabi.PatternFlagHasRest != 0
	if len(elements) < required || !hasRest && len(elements) != required {
		return false, nil
	}
	for edgeIndex := pattern.EdgeStart; edgeIndex < pattern.EdgeStart+pattern.EdgeCount; edgeIndex++ {
		edge := code.image.PatternEdges[edgeIndex]
		if edge.Kind != semanticabi.PatternSelectorArrayElement ||
			int(edge.Selector) >= len(elements) {
			return false, nil
		}
		matched, matchErr := executor.matchPattern(
			code,
			clause,
			edge.Pattern,
			executionCell(elements[edge.Selector]),
			bindings,
		)
		if matchErr != nil || !matched {
			return matched, matchErr
		}
	}
	if pattern.RestBinding != semanticabi.NoIndex {
		rest := executionCells(elements[required:])
		restValue, restErr := executor.newArrayFrom(rest, len(rest))
		if restErr != nil {
			return false, restErr
		}
		return executor.setPatternBinding(
			clause,
			pattern.RestBinding,
			restValue,
			bindings,
		)
	}
	return true, nil
}

func (executor *Executor) patternAssignmentMismatch() (executionValue, error) {
	fields, err := NewFields(semanticabi.LayoutError)
	if err != nil {
		return executionValue{}, err
	}
	if err := SetScalar(semanticabi.LayoutError, fields, "type", 0); err != nil {
		return executionValue{}, err
	}
	payload, err := executor.materializeValue(nilValue())
	if err != nil {
		return executionValue{}, err
	}
	if err := SetCells(
		semanticabi.LayoutError,
		fields,
		"payload",
		payload,
	); err != nil {
		return executionValue{}, err
	}
	if err := SetBytes(
		semanticabi.LayoutError,
		fields,
		"message",
		[]byte("array pattern mismatch"),
	); err != nil {
		return executionValue{}, err
	}
	if err := SetObjects(
		semanticabi.LayoutError,
		fields,
		"context",
		0,
	); err != nil {
		return executionValue{}, err
	}
	id, err := executor.allocateLayout(semanticabi.LayoutError, fields)
	if err != nil {
		return executionValue{}, err
	}
	cell, err := executor.instance.Heap().Cell(semanticabi.TagKindError, id)
	return executionCell(cell), err
}

func splitUnionType(name string) []string {
	if !strings.Contains(name, "|") {
		return nil
	}
	parts := strings.Split(name, "|")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
