package semanticruntime

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

func (executor *Executor) newArrayFrom(values []executionValue, capacity int) (executionValue, error) {
	if capacity < len(values) {
		capacity = len(values)
	}
	if capacity < 0 {
		return executionValue{}, fmt.Errorf("semanticruntime: negative Array capacity")
	}
	elements := make([]semanticabi.Cell, len(values), capacity)
	for index, value := range values {
		materialized, err := executor.materializeValue(value)
		if err != nil {
			return executionValue{}, err
		}
		elements[index] = materialized
	}
	fields, err := NewFields(semanticabi.LayoutArray)
	if err != nil {
		return executionValue{}, err
	}
	if err := setCellsOwned(semanticabi.LayoutArray, fields, "elements", elements...); err != nil {
		return executionValue{}, err
	}
	if err := SetScalar(semanticabi.LayoutArray, fields, "element_type", 0); err != nil {
		return executionValue{}, err
	}
	if err := SetScalar(semanticabi.LayoutArray, fields, "revision", 0); err != nil {
		return executionValue{}, err
	}
	id, err := executor.allocateLayout(semanticabi.LayoutArray, fields)
	if err != nil {
		return executionValue{}, err
	}
	cell, err := executor.instance.Heap().Cell(semanticabi.TagKindArray, id)
	return executionCell(cell), err
}

func (executor *Executor) arrayBuiltin(name string, arguments []executionValue) (executionValue, error) {
	switch name {
	case "__able_array_new":
		return executor.newArrayFrom(nil, 0)
	case "__able_array_with_capacity":
		if len(arguments) != 1 {
			return executionValue{}, fmt.Errorf("semanticruntime: Array.with_capacity expects one argument")
		}
		capacity, err := executor.cellIndex(arguments[0])
		if err != nil {
			return executionValue{}, err
		}
		return executor.newArrayFrom(nil, capacity)
	case "__able_array_size":
		array, err := executor.arrayObject(arguments, 1)
		if err != nil {
			return executionValue{}, err
		}
		return integerValue(3, uint64(len(array.object.Fields[0].Cells))), nil
	case "__able_array_capacity":
		array, err := executor.arrayObject(arguments, 1)
		if err != nil {
			return executionValue{}, err
		}
		return integerValue(3, uint64(cap(array.object.Fields[0].Cells))), nil
	case "__able_array_read":
		array, err := executor.arrayObject(arguments, 2)
		if err != nil {
			return executionValue{}, err
		}
		index, err := executor.cellIndex(arguments[1])
		if err != nil {
			return executionValue{}, err
		}
		values := array.object.Fields[0].Cells
		if index < 0 || index >= len(values) {
			return executionValue{}, fmt.Errorf("Array index %d outside length %d", index, len(values))
		}
		return executionCell(values[index]), nil
	case "__able_array_write":
		array, err := executor.arrayObject(arguments, 3)
		if err != nil {
			return executionValue{}, err
		}
		index, err := executor.cellIndex(arguments[1])
		if err != nil {
			return executionValue{}, err
		}
		if index < 0 {
			return executionValue{}, fmt.Errorf("negative Array index %d", index)
		}
		values := array.object.Fields[0].Cells
		nilCell, _ := semanticabi.ImmediateCell(semanticabi.TagKindNil, 0, 0)
		for len(values) <= index {
			values = append(values, nilCell)
		}
		value, err := executor.materializeValue(arguments[2])
		if err != nil {
			return executionValue{}, err
		}
		values[index] = value
		array.object.Fields[0].Cells = values
		array.object.Fields[2].Scalar++
		array.object.Revision++
		return voidValue(), nil
	case "__able_array_set_len":
		array, err := executor.arrayObject(arguments, 2)
		if err != nil {
			return executionValue{}, err
		}
		length, err := executor.cellIndex(arguments[1])
		if err != nil {
			return executionValue{}, err
		}
		values := array.object.Fields[0].Cells
		if length < 0 || length > len(values) {
			return executionValue{}, fmt.Errorf("Array length %d outside storage", length)
		}
		array.object.Fields[0].Cells = values[:length]
		array.object.Fields[2].Scalar++
		array.object.Revision++
		return voidValue(), nil
	case "__able_array_reserve":
		array, err := executor.arrayObject(arguments, 2)
		if err != nil {
			return executionValue{}, err
		}
		capacity, err := executor.cellIndex(arguments[1])
		if err != nil {
			return executionValue{}, err
		}
		values := array.object.Fields[0].Cells
		if capacity > cap(values) {
			replacement := make([]semanticabi.Cell, len(values), capacity)
			copy(replacement, values)
			array.object.Fields[0].Cells = replacement
			array.object.Revision++
		}
		return arguments[0], nil
	case "__able_array_clone":
		array, err := executor.arrayObject(arguments, 1)
		if err != nil {
			return executionValue{}, err
		}
		values := array.object.Fields[0].Cells
		return executor.newArrayFrom(executionCells(values), cap(values))
	default:
		return executionValue{}, fmt.Errorf("semanticruntime: unsupported Array kernel operation %s", name)
	}
}

func (executor *Executor) arrayObject(arguments []executionValue, count int) (*slot, error) {
	if len(arguments) != count {
		return nil, fmt.Errorf("semanticruntime: Array operation expects %d arguments", count)
	}
	if arguments[0].tag() != semanticabi.TagKindArray {
		return nil, fmt.Errorf("semanticruntime: Array handle tag %d is invalid", arguments[0].tag())
	}
	slot, err := executor.instance.Heap().resolveSlot(semanticabi.ObjectID(arguments[0].payload()))
	if err != nil {
		return nil, err
	}
	if slot.object.LayoutID != semanticabi.LayoutArray {
		return nil, fmt.Errorf("semanticruntime: Array handle layout %d is invalid", slot.object.LayoutID)
	}
	return slot, nil
}

func (executor *Executor) nativeArrayMember(
	value executionValue,
	name string,
) (executionValue, bool, error) {
	if value.tag() != semanticabi.TagKindArray {
		return executionValue{}, false, nil
	}
	array, err := executor.arrayObject([]executionValue{value}, 1)
	if err != nil {
		return executionValue{}, true, err
	}
	switch name {
	case "length":
		return integerValue(3, uint64(len(array.object.Fields[0].Cells))), true, nil
	case "capacity":
		return integerValue(3, uint64(cap(array.object.Fields[0].Cells))), true, nil
	case "storage_handle":
		return value, true, nil
	default:
		return executionValue{}, true, fmt.Errorf(
			"semanticruntime: native Array has no field %s",
			name,
		)
	}
}

func (executor *Executor) setNativeArrayMember(
	receiver executionValue,
	name string,
	value executionValue,
) (executionValue, bool, error) {
	if receiver.tag() != semanticabi.TagKindArray {
		return executionValue{}, false, nil
	}
	switch name {
	case "length", "capacity":
		if _, err := executor.cellIndex(value); err != nil {
			return executionValue{}, true, err
		}
		// Static Array metadata is derived from its native carrier. Kernel
		// methods refresh these fields after mutating storage, so no second
		// boxed metadata owner is required.
		return value, true, nil
	case "storage_handle":
		if value.tag() != semanticabi.TagKindArray {
			return executionValue{}, true, fmt.Errorf(
				"semanticruntime: native Array storage handle tag %d is invalid",
				value.tag(),
			)
		}
		// Array reserve mutates its carrier and clone construction returns the
		// new carrier directly. The language-level handle assignment therefore
		// has no separate state to update.
		return value, true, nil
	default:
		return executionValue{}, true, fmt.Errorf(
			"semanticruntime: native Array has no field %s",
			name,
		)
	}
}

func (executor *Executor) cellIndex(cell executionValue) (int, error) {
	if cell.tag() != semanticabi.TagKindInteger ||
		cell.isWide() || cell.cell.IsIndirectImmediate() {
		return 0, fmt.Errorf("semanticruntime: Array index is not a small integer")
	}
	kind := integerKind(cell.aux())
	if kind.signed {
		return int(signedValue(cell.payload(), kind.bits)), nil
	}
	return int(cell.payload()), nil
}

func integerValue(aux uint32, value uint64) executionValue {
	cell, _ := executionImmediate(semanticabi.TagKindInteger, aux, value)
	return cell
}

func (executor *Executor) nativeIndexBuiltin(
	name string,
	arguments []executionValue,
) (executionValue, error) {
	count := 2
	if name == "__able_index_set" {
		count = 3
	}
	array, err := executor.arrayObject(arguments, count)
	if err != nil {
		return executionValue{}, err
	}
	index, err := executor.cellIndex(arguments[1])
	if err != nil {
		return executionValue{}, err
	}
	values := array.object.Fields[0].Cells
	if index < 0 || index >= len(values) {
		return executor.newNativeIndexError(index, len(values))
	}
	switch name {
	case "__able_index_get":
		return executionCell(values[index]), nil
	case "__able_index_set":
		value, materializeErr := executor.materializeValue(arguments[2])
		if materializeErr != nil {
			return executionValue{}, materializeErr
		}
		values[index] = value
		array.object.Fields[2].Scalar++
		array.object.Revision++
		return voidValue(), nil
	default:
		return executionValue{}, fmt.Errorf(
			"semanticruntime: unsupported native index operation %s",
			name,
		)
	}
}

func (executor *Executor) newNativeIndexError(
	index, length int,
) (executionValue, error) {
	definition, err := executor.findStructDefinition("IndexError")
	if err != nil {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: native index failure requires IndexError: %w",
			err,
		)
	}
	return executor.newStruct(
		definition,
		map[string]executionValue{
			"index":  integerValue(4, uint64(int64(index))),
			"length": integerValue(4, uint64(int64(length))),
		},
	)
}
