package semanticruntime

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

type executionRaised struct {
	value executionValue
}

func (raised executionRaised) Error() string {
	return fmt.Sprintf(
		"semanticruntime: raised tag=%d payload=%d",
		raised.value.tag(),
		raised.value.payload(),
	)
}

func (executor *Executor) wrapRaisedValue(
	value executionValue,
) (executionValue, error) {
	if value.tag() == semanticabi.TagKindError {
		return value, nil
	}
	if value.tag() == semanticabi.TagKindStructInstance {
		if definition, err := executor.cellDefinition(value); err == nil &&
			executor.errorTypes[definition] {
			return executor.wrapPropagationError(value)
		}
	}
	message, err := executor.formatValue(value)
	if err != nil {
		return executionValue{}, err
	}
	payload, err := executor.materializeValue(value)
	if err != nil {
		return executionValue{}, err
	}
	fields, err := NewFields(semanticabi.LayoutError)
	if err != nil {
		return executionValue{}, err
	}
	if err := SetScalar(semanticabi.LayoutError, fields, "type", 0); err != nil {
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
		[]byte(message),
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

func (executor *Executor) iteratorNext(
	iterable executionValue,
	state executionValue,
) (executionValue, bool, executionValue, error) {
	index, err := executor.cellIndex(state)
	if err != nil {
		return executionValue{}, false, state, err
	}
	switch iterable.tag() {
	case semanticabi.TagKindIterator:
		value, done, err := executor.resumeIterator(iterable)
		return value, done, state, err
	case semanticabi.TagKindArray:
		array, err := executor.arrayObject(
			[]executionValue{iterable},
			1,
		)
		if err != nil {
			return executionValue{}, false, state, err
		}
		values := array.object.Fields[0].Cells
		if index >= len(values) {
			return nilValue(), true, state, nil
		}
		return executionCell(values[index]), false, integerValue(3, uint64(index+1)), nil
	case semanticabi.TagKindHostHandle:
		value, done, err := executor.effectScheduler().nextChannel(iterable)
		return value, done, state, err
	default:
		return executionValue{}, false, state, fmt.Errorf(
			"semanticruntime: value tag %d is not an admitted iterable",
			iterable.tag(),
		)
	}
}

func (executor *Executor) nominalRaised(
	typeName string,
	message string,
) error {
	executor.collectionDeferrals++
	defer func() { executor.collectionDeferrals-- }()

	definition, err := executor.findStructDefinition(typeName)
	if err != nil {
		return err
	}
	payload, err := executor.newStruct(
		definition,
		map[string]executionValue{},
	)
	if err != nil {
		return err
	}
	payloadCell, err := executor.materializeValue(payload)
	if err != nil {
		return err
	}
	fields, err := NewFields(semanticabi.LayoutError)
	if err != nil {
		return err
	}
	if err := SetScalar(
		semanticabi.LayoutError,
		fields,
		"type",
		uint64(definition)+1,
	); err != nil {
		return err
	}
	if err := SetCells(
		semanticabi.LayoutError,
		fields,
		"payload",
		payloadCell,
	); err != nil {
		return err
	}
	if err := SetBytes(
		semanticabi.LayoutError,
		fields,
		"message",
		[]byte(message),
	); err != nil {
		return err
	}
	if err := SetObjects(
		semanticabi.LayoutError,
		fields,
		"context",
		0,
	); err != nil {
		return err
	}
	id, err := executor.allocateLayout(semanticabi.LayoutError, fields)
	if err != nil {
		return err
	}
	cell, err := executor.instance.Heap().Cell(semanticabi.TagKindError, id)
	if err != nil {
		return err
	}
	return executionRaised{value: executionCell(cell)}
}

func nilValue() executionValue {
	value, _ := executionImmediate(semanticabi.TagKindNil, 0, 0)
	return value
}
