package main

type nullableValue[T any] struct {
	value   T
	present bool
}

type selectionValue[T any] struct {
	value   T
	present bool
}

func makeNullable[T any](value T, present bool) nullableValue[T] {
	return nullableValue[T]{value: value, present: present}
}

func makeSelection[T any](value nullableValue[T]) selectionValue[T] {
	return selectionValue[T]{value: value.value, present: value.present}
}

func restoreNullable[T any](value selectionValue[T]) nullableValue[T] {
	return nullableValue[T]{value: value.value, present: value.present}
}

func outcomeUnions(n int64) int64 {
	value := restoreNullable(makeSelection(makeNullable(n+1, n%3 != 0)))
	number := int64(2)
	if value.present {
		number = value.value
	}
	return number + n
}
