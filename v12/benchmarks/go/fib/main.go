// Matched Go program for v12/examples/benchmarks/fib.able.
package main

import (
	"fmt"
	"os"
	"strconv"
)

func fib(n int32) int32 {
	if n <= 2 {
		return 1
	}
	return fib(n-1) + fib(n-2)
}

func main() {
	n := int32(45)
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil && v > 0 {
			n = int32(v)
		}
	}
	fmt.Println(fib(n))
}
