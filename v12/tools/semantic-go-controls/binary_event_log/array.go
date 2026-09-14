package main

import "fmt"

type array[T any] struct {
	elements []T
}

func arrayWithCapacity[T any](capacity int32) (*array[T], *control) {
	if capacity < 0 {
		return nil, &control{
			kind:    controlIndex,
			message: "capacity must be a non-negative integer",
		}
	}
	return &array[T]{elements: make([]T, 0, int(capacity))}, nil
}

func arrayFromSlice[T any](values []T) *array[T] {
	return &array[T]{elements: values}
}

func (values *array[T]) len() int32 {
	if values == nil {
		return 0
	}
	return int32(len(values.elements))
}

func (values *array[T]) push(value T) {
	values.elements = append(values.elements, value)
}

func (values *array[T]) readSlot(index int32) (T, *control) {
	if values != nil && index >= 0 && int(index) < len(values.elements) {
		return values.elements[index], nil
	}
	var zero T
	length := 0
	if values != nil {
		length = len(values.elements)
	}
	return zero, indexControl(index, length)
}

func (values *array[T]) writeSlot(index int32, value T) *control {
	if values != nil && index >= 0 && int(index) < len(values.elements) {
		values.elements[index] = value
		return nil
	}
	length := 0
	if values != nil {
		length = len(values.elements)
	}
	return indexControl(index, length)
}

// Keep formatting and allocation on the cold failure path.
//
//go:noinline
func indexControl(index int32, length int) *control {
	return &control{
		kind:    controlIndex,
		message: fmt.Sprintf("index %d out of bounds for length %d", index, length),
	}
}
