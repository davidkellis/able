package main

import (
	"fmt"
	"math"
	"os"
)

type controlKind uint8

const (
	controlOverflow controlKind = iota + 1
	controlDivision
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

func checkedMulI64(left, right int64) (int64, *control) {
	result := left * right
	if (left == math.MinInt64 && right == -1) ||
		(right == math.MinInt64 && left == -1) ||
		(right != 0 && result/right != left) {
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

func approxPi(throws int32) (float64, *control) {
	state := int64(42)
	inside := int32(0)
	for i := int32(0); i < throws; {
		next, failure := checkedMulI64(state, 48271)
		if failure != nil {
			return 0, failure
		}
		state, failure = checkedRemI64(next, 2147483647)
		if failure != nil {
			return 0, failure
		}
		x := float64(state) / 2147483647.0

		next, failure = checkedMulI64(state, 48271)
		if failure != nil {
			return 0, failure
		}
		state, failure = checkedRemI64(next, 2147483647)
		if failure != nil {
			return 0, failure
		}
		y := float64(state) / 2147483647.0

		if x*x+y*y <= 1.0 {
			inside, failure = checkedAddI32(inside, 1)
			if failure != nil {
				return 0, failure
			}
		}
		i, failure = checkedAddI32(i, 1)
		if failure != nil {
			return 0, failure
		}
	}
	return 4.0 * float64(inside) / float64(throws), nil
}

func run() *control {
	for _, samples := range [...]int32{1000, 10000, 100000, 1000000, 10000000} {
		value, failure := approxPi(samples)
		if failure != nil {
			return failure
		}
		fmt.Printf("%d samples: PI = %v\n", samples, value)
	}
	return nil
}

func main() {
	if failure := run(); failure != nil {
		fmt.Fprintln(os.Stderr, failure.message)
		os.Exit(1)
	}
}
