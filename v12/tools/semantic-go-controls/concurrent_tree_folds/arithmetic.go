package main

import "math"

type controlKind uint8

const (
	controlOverflow controlKind = iota + 1
	controlDivision
	controlIndex
)

type control struct {
	kind    controlKind
	message string
}

func overflowControl() *control {
	return &control{kind: controlOverflow, message: "integer overflow"}
}

func checkedAddI32(left, right int32) (int32, *control) {
	result := int64(left) + int64(right)
	if result < math.MinInt32 || result > math.MaxInt32 {
		return 0, overflowControl()
	}
	return int32(result), nil
}

func checkedSubI32(left, right int32) (int32, *control) {
	result := int64(left) - int64(right)
	if result < math.MinInt32 || result > math.MaxInt32 {
		return 0, overflowControl()
	}
	return int32(result), nil
}

func checkedMulI32(left, right int32) (int32, *control) {
	result := int64(left) * int64(right)
	if result < math.MinInt32 || result > math.MaxInt32 {
		return 0, overflowControl()
	}
	return int32(result), nil
}

func checkedAddI64(left, right int64) (int64, *control) {
	if right > 0 && left > math.MaxInt64-right ||
		right < 0 && left < math.MinInt64-right {
		return 0, overflowControl()
	}
	return left + right, nil
}

func checkedMulI64(left, right int64) (int64, *control) {
	if left == 0 || right == 0 {
		return 0, nil
	}
	if left == -1 && right == math.MinInt64 ||
		right == -1 && left == math.MinInt64 {
		return 0, overflowControl()
	}
	result := left * right
	if result/right != left {
		return 0, overflowControl()
	}
	return result, nil
}

func checkedDivModI64(dividend, divisor int64) (int64, int64, *control) {
	if divisor == 0 {
		return 0, 0, &control{
			kind:    controlDivision,
			message: "division by zero",
		}
	}
	if dividend == math.MinInt64 && divisor == -1 {
		return 0, 0, overflowControl()
	}
	quotient := dividend / divisor
	remainder := dividend % divisor
	if remainder < 0 {
		if divisor > 0 {
			quotient--
			remainder += divisor
		} else {
			quotient++
			remainder -= divisor
		}
	}
	return quotient, remainder, nil
}

func checkedRemI64(dividend, divisor int64) (int64, *control) {
	_, remainder, failure := checkedDivModI64(dividend, divisor)
	return remainder, failure
}
