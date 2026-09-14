package semanticruntime

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

func (executor *Executor) isErrorResult(
	value executionValue,
) (bool, error) {
	switch value.tag() {
	case semanticabi.TagKindError:
		return true, nil
	case semanticabi.TagKindStructInstance:
		definition, err := executor.cellDefinition(value)
		if err != nil {
			return false, err
		}
		return executor.errorTypes[definition], nil
	case semanticabi.TagKindInterfaceValue:
		slot, err := executor.instance.Heap().resolveSlot(
			semanticabi.ObjectID(value.payload()),
		)
		if err != nil {
			return false, err
		}
		if slot.object.LayoutID != semanticabi.LayoutInterfaceValue ||
			len(slot.object.Fields) < 2 ||
			len(slot.object.Fields[1].Cells) != 1 {
			return false, fmt.Errorf(
				"semanticruntime: malformed interface error candidate",
			)
		}
		return executor.isErrorResult(
			executionCell(slot.object.Fields[1].Cells[0]),
		)
	default:
		return false, nil
	}
}

func (executor *Executor) wrapPropagationError(
	value executionValue,
) (executionValue, error) {
	if value.tag() == semanticabi.TagKindError {
		return value, nil
	}
	definition, err := executor.cellDefinition(value)
	if err != nil {
		return executionValue{}, err
	}
	if !executor.errorTypes[definition] {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: nominal value is not an Error implementation",
		)
	}
	message := baseTypeName(
		executor.symbol(executor.program.Definitions[definition].Name),
	)
	if target, ok := executor.errorMessages[definition]; ok {
		messageValue, callErr := executor.callFunction(
			target,
			[]executionValue{value},
		)
		if callErr != nil {
			return executionValue{}, callErr
		}
		message, err = executor.stringValue(messageValue)
		if err != nil {
			return executionValue{}, err
		}
	}
	payload, err := executor.materializeValue(value)
	if err != nil {
		return executionValue{}, err
	}
	fields, err := NewFields(semanticabi.LayoutError)
	if err != nil {
		return executionValue{}, err
	}
	if err := SetScalar(
		semanticabi.LayoutError,
		fields,
		"type",
		uint64(definition)+1,
	); err != nil {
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
	cell, err := executor.instance.Heap().Cell(
		semanticabi.TagKindError,
		id,
	)
	return executionCell(cell), err
}
