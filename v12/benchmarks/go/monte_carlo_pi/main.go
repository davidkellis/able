// Matched Go program for v12/examples/benchmarks/monte_carlo_pi.
package main

import (
	"fmt"
	"os"
	"strconv"
)

// arg returns command-line argument i as an int, or fallback when it is absent.
func arg(i, fallback int) int {
	if len(os.Args) <= i {
		return fallback
	}
	n, err := strconv.Atoi(os.Args[i])
	if err != nil {
		os.Exit(2)
	}
	return n
}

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
	top := int32(arg(1, 10000000))
	for n := int32(1000); n < top; n *= 10 {
		fmt.Printf("%d samples: PI = %s\n", n, strconv.FormatFloat(approxPi(n), 'f', -1, 64))
	}
	fmt.Printf("%d samples: PI = %s\n", top, strconv.FormatFloat(approxPi(top), 'f', -1, 64))
}
