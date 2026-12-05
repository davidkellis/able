package semanticruntime

import (
	"fmt"
	"unicode/utf8"

	"able/interpreter-go/internal/semanticabi"
)

func (executor *Executor) stringToBuiltin(
	arguments []executionValue,
) (executionValue, error) {
	if len(arguments) != 1 {
		return executionValue{}, fmt.Errorf(
			"__able_String_to_builtin expects one argument",
		)
	}
	value := arguments[0]
	if value.tag() == semanticabi.TagKindInterfaceValue {
		var err error
		value, err = executor.unwrapPrimitiveBridgeInterface(
			value,
			make(map[semanticabi.ObjectID]bool),
		)
		if err != nil {
			return executionValue{}, err
		}
	}
	if value.tag() != semanticabi.TagKindArray {
		return executionValue{}, fmt.Errorf("argument must be an array")
	}
	array, err := executor.arrayObject([]executionValue{value}, 1)
	if err != nil {
		return executionValue{}, err
	}
	if array.object == nil || len(array.object.Fields) != 3 {
		return executionValue{}, fmt.Errorf("semanticruntime: malformed Array")
	}
	elements := array.object.Fields[0].Cells
	bytes := make([]byte, len(elements))
	for index, element := range elements {
		if element.Tag != semanticabi.TagKindInteger ||
			element.IsIndirectImmediate() ||
			integerKind(element.Aux).aux != 6 ||
			element.Payload > 0xff {
			return executionValue{}, fmt.Errorf(
				"array element %d must be an immediate u8",
				index,
			)
		}
		bytes[index] = byte(element.Payload)
	}
	if !utf8.Valid(bytes) {
		return executionValue{}, fmt.Errorf("invalid UTF-8 byte sequence")
	}
	cell, err := executor.newString(string(bytes))
	return executionCell(cell), err
}

func (executor *Executor) stringFromBuiltin(
	arguments []executionValue,
) (executionValue, error) {
	if len(arguments) != 1 {
		return executionValue{}, fmt.Errorf(
			"__able_String_from_builtin expects one argument",
		)
	}
	value := arguments[0]
	if value.tag() == semanticabi.TagKindInterfaceValue {
		var err error
		value, err = executor.unwrapPrimitiveBridgeInterface(
			value,
			make(map[semanticabi.ObjectID]bool),
		)
		if err != nil {
			return executionValue{}, err
		}
	}
	if value.tag() != semanticabi.TagKindString {
		return executionValue{}, fmt.Errorf("argument must be a string")
	}
	object, actualLayout, err := executor.instance.Heap().resolveImmutableLayout(
		semanticabi.ObjectID(value.payload()),
		semanticabi.LayoutString,
	)
	if err != nil {
		return executionValue{}, err
	}
	if object == nil {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: String handle layout %d is invalid",
			actualLayout,
		)
	}
	if len(object.Fields) != 1 {
		return executionValue{}, fmt.Errorf("semanticruntime: malformed String")
	}
	bytes := object.Fields[0].Bytes
	elements := make([]executionValue, len(bytes))
	for index, current := range bytes {
		elements[index] = integerValue(6, uint64(current))
	}
	return executor.newArrayFrom(elements, len(elements))
}

func (executor *Executor) unwrapPrimitiveBridgeInterface(
	value executionValue,
	seen map[semanticabi.ObjectID]bool,
) (executionValue, error) {
	if value.tag() != semanticabi.TagKindInterfaceValue {
		return value, nil
	}
	id := semanticabi.ObjectID(value.payload())
	if seen[id] {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: cyclic InterfaceValue",
		)
	}
	seen[id] = true
	defer delete(seen, id)
	object, _, err := executor.instance.Heap().resolveImmutableLayout(
		id,
		semanticabi.LayoutInterfaceValue,
	)
	if err != nil {
		return executionValue{}, err
	}
	if object == nil || len(object.Fields) != 4 ||
		len(object.Fields[0].Objects) != 1 ||
		len(object.Fields[1].Cells) != 1 ||
		object.Fields[3].Scalar == 0 {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: malformed InterfaceValue",
		)
	}
	return executor.unwrapPrimitiveBridgeInterface(
		executionCell(object.Fields[1].Cells[0]),
		seen,
	)
}
