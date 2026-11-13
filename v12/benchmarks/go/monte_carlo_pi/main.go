// Matched Go program for v12/examples/benchmarks/monte_carlo_pi.
package main

import (
	"fmt"
	"strconv"
)

func approxPi(throws int32) float64 {
	state := int64(42)
	inside := int32(0)
	for i := int32(0); i < throws; i++ {
		state = (state * 48271) % 2147483647
		x := float64(state) / 2147483647.0
		state = (state * 48271) % 2147483647
		y := float64(state) / 2147483647.0
		if x*x+y*y <= 1.0 {
			inside++
		}
	}
	return 4.0 * float64(inside) / float64(throws)
}

func main() {
	for _, n := range []int32{1000, 10000, 100000, 1000000, 10000000} {
		fmt.Printf("%d samples: PI = %s\n", n, strconv.FormatFloat(approxPi(n), 'f', -1, 64))
	}
}
