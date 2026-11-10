package main

func foldValues[T any](values []T, initial T, combine func(T, T) T) T {
	result := initial
	for _, value := range values {
		result = combine(result, value)
	}
	return result
}

func addValues(left, right int64) int64 { return left + right }

func arrayMethodFold(n int64) int64 {
	values := []int64{n, n + 1, n + 2, n + 3}
	return foldValues(values, int64(0), addValues)
}

type maybeValue[T any] struct {
	present bool
	value   T
}

func unfoldValue[T any](value maybeValue[T], fallback T) T {
	if value.present {
		return value.value
	}
	return fallback
}

func applyValue[T, U any](value T, callback func(T) U) U { return callback(value) }
func incrementValue(value int64) int64                   { return value + 3 }

func ufcsPattern(n int64) int64 {
	value := maybeValue[int64]{present: n%5 != 0, value: n}
	unfolded := unfoldValue(value, n+1)
	return applyValue(unfolded, incrementValue)
}

type scalarValue struct {
	boolean bool
	flag    bool
	integer int64
}

func selectScalar(n int64) scalarValue {
	if n%5 == 0 {
		return scalarValue{boolean: true, flag: n%2 == 0}
	}
	return scalarValue{integer: n}
}

func unionPayload(n int64) int64 {
	value := selectScalar(n)
	if value.boolean {
		if value.flag {
			return n + 1
		}
		return n + 2
	}
	return value.integer + 3
}

type envelope[T any] struct{ value T }

func chooseGeneral[T any](value T) int64         { return 1 }
func chooseInteger(value int64) int64            { return value + 3 }
func chooseEnvelope[T any](value *envelope[T]) T { return value.value }
func functionOverloads(n int64) int64 {
	return chooseInteger(n) + chooseEnvelope(&envelope[int64]{value: n}) + chooseGeneral(true)
}

type partialAccumulator struct{ bias int64 }

func partialPlus(left, right int64) int64 { return left + right }
func (a *partialAccumulator) add(left, right int64) int64 {
	return a.bias + left + right
}
func partialCallables(n int64) int64 {
	add := func(right int64) int64 { return partialPlus(n, right) }
	accumulator := &partialAccumulator{bias: n}
	bound := accumulator.add
	partial := func(right int64) int64 { return accumulator.add(3, right) }
	return add(2) + bound(1, 2) + partial(4)
}
