package main

import (
	"fmt"
	"math"
	"os"
)

type controlKind uint8

const (
	controlOverflow controlKind = iota + 1
	controlCapacity
	controlIndex
)

type control struct {
	kind    controlKind
	message string
}

type array[T any] struct {
	elements []T
}

func newControl(kind controlKind, message string) *control {
	return &control{kind: kind, message: message}
}

func checkedAddI32(left, right int32) (int32, *control) {
	result := int64(left) + int64(right)
	if result < math.MinInt32 || result > math.MaxInt32 {
		return 0, newControl(controlOverflow, "integer overflow")
	}
	return int32(result), nil
}

func checkedMulI32(left, right int32) (int32, *control) {
	result := int64(left) * int64(right)
	if result < math.MinInt32 || result > math.MaxInt32 {
		return 0, newControl(controlOverflow, "integer overflow")
	}
	return int32(result), nil
}

func withCapacity[T any](capacity int32) (*array[T], *control) {
	if capacity < 0 {
		return nil, newControl(controlCapacity, "capacity must be a non-negative integer")
	}
	return &array[T]{elements: make([]T, 0, int(capacity))}, nil
}

func arrayGet[T any](values *array[T], index int32) (T, *control) {
	if values != nil && index >= 0 && int(index) < len(values.elements) {
		return values.elements[index], nil
	}
	var zero T
	length := 0
	if values != nil {
		length = len(values.elements)
	}
	return zero, indexFailure(index, length)
}

//go:noinline
func indexFailure(index int32, length int) *control {
	return newControl(controlIndex, fmt.Sprintf("index %d out of bounds for length %d", index, length))
}

func (values *array[T]) push(value T) {
	values.elements = append(values.elements, value)
}

func parsePositiveI32(text string) (int32, *control) {
	var result int32
	for index := 0; index < len(text); index++ {
		digit := text[index]
		if digit < '0' || digit > '9' {
			return 0, nil
		}
		next, failure := checkedMulI32(result, 10)
		if failure != nil {
			return 0, failure
		}
		result, failure = checkedAddI32(next, int32(digit-'0'))
		if failure != nil {
			return 0, failure
		}
	}
	return result, nil
}

func requestedSize(args []string) (int32, *control) {
	if len(args) > 1 {
		n, failure := parsePositiveI32(args[1])
		if failure != nil {
			return 0, failure
		}
		if n > 0 {
			return n, nil
		}
	}
	return 1000, nil
}

func buildMatrix(n int32) (*array[*array[float64]], *control) {
	t := 1.0 / float64(n) / float64(n)
	matrix, failure := withCapacity[*array[float64]](n)
	if failure != nil {
		return nil, failure
	}
	for i := int32(0); i < n; i++ {
		row, rowFailure := withCapacity[float64](n)
		if rowFailure != nil {
			return nil, rowFailure
		}
		for j := int32(0); j < n; j++ {
			sum, sumFailure := checkedAddI32(i, j)
			if sumFailure != nil {
				return nil, sumFailure
			}
			row.push(t * float64(i-j) * float64(sum))
		}
		matrix.push(row)
	}
	return matrix, nil
}

func matmul(
	a *array[*array[float64]],
	b *array[*array[float64]],
) (*array[*array[float64]], *control) {
	n := int32(len(a.elements))
	transposed, failure := withCapacity[*array[float64]](n)
	if failure != nil {
		return nil, failure
	}
	for i := int32(0); i < n; i++ {
		row, rowFailure := withCapacity[float64](n)
		if rowFailure != nil {
			return nil, rowFailure
		}
		for j := int32(0); j < n; j++ {
			if j < 0 || int(j) >= len(b.elements) {
				return nil, indexFailure(j, len(b.elements))
			}
			sourceRow := b.elements[j]
			if i < 0 || int(i) >= len(sourceRow.elements) {
				return nil, indexFailure(i, len(sourceRow.elements))
			}
			row.push(sourceRow.elements[i])
		}
		transposed.push(row)
	}

	result, failure := withCapacity[*array[float64]](n)
	if failure != nil {
		return nil, failure
	}
	for i := int32(0); i < n; i++ {
		row, rowFailure := withCapacity[float64](n)
		if rowFailure != nil {
			return nil, rowFailure
		}
		if i < 0 || int(i) >= len(a.elements) {
			return nil, indexFailure(i, len(a.elements))
		}
		left := a.elements[i]
		for j := int32(0); j < n; j++ {
			if j < 0 || int(j) >= len(transposed.elements) {
				return nil, indexFailure(j, len(transposed.elements))
			}
			right := transposed.elements[j]
			sum := 0.0
			for k := int32(0); k < n; k++ {
				if k < 0 || int(k) >= len(left.elements) {
					return nil, indexFailure(k, len(left.elements))
				}
				if k < 0 || int(k) >= len(right.elements) {
					return nil, indexFailure(k, len(right.elements))
				}
				sum += left.elements[k] * right.elements[k]
			}
			row.push(sum)
		}
		result.push(row)
	}
	return result, nil
}

func evenSize(n int32) (int32, *control) {
	half := math.Trunc(float64(n) / 2.0)
	if math.IsNaN(half) || math.IsInf(half, 0) || half < math.MinInt32 || half > math.MaxInt32 {
		return 0, newControl(controlOverflow, "integer overflow")
	}
	return checkedMulI32(int32(half), 2)
}

func calculate(n int32) (float64, *control) {
	n, failure := evenSize(n)
	if failure != nil {
		return 0, failure
	}
	a, failure := buildMatrix(n)
	if failure != nil {
		return 0, failure
	}
	b, failure := buildMatrix(n)
	if failure != nil {
		return 0, failure
	}
	result, failure := matmul(a, b)
	if failure != nil {
		return 0, failure
	}
	half := n / 2
	row, failure := arrayGet(result, half)
	if failure != nil {
		return 0, failure
	}
	return arrayGet(row, half)
}

func main() {
	n, failure := requestedSize(os.Args)
	if failure == nil {
		var result float64
		result, failure = calculate(n)
		if failure == nil {
			fmt.Println(result)
			return
		}
	}

	fmt.Fprintln(os.Stderr, failure.message)
	os.Exit(1)
}
