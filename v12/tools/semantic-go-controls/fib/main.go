package main

import (
	"fmt"
	"math"
	"os"
)

type controlKind uint8

const (
	controlOverflow controlKind = iota + 1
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

func checkedMulI32(left, right int32) (int32, *control) {
	result := int64(left) * int64(right)
	if result < math.MinInt32 || result > math.MaxInt32 {
		return 0, overflowControl()
	}
	return int32(result), nil
}

func fib(n int32) (int32, *control) {
	if n <= 2 {
		return 1, nil
	}

	left, failure := fib(n - 1)
	if failure != nil {
		return 0, failure
	}
	right, failure := fib(n - 2)
	if failure != nil {
		return 0, failure
	}
	return checkedAddI32(left, right)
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

func requestedN(args []string) (int32, *control) {
	if len(args) > 1 {
		n, failure := parsePositiveI32(args[1])
		if failure != nil {
			return 0, failure
		}
		if n > 0 {
			return n, nil
		}
	}
	return 45, nil
}

func main() {
	n, failure := requestedN(os.Args)
	if failure == nil {
		var result int32
		result, failure = fib(n)
		if failure == nil {
			fmt.Println(result)
			return
		}
	}

	fmt.Fprintln(os.Stderr, failure.message)
	os.Exit(1)
}
