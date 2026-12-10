// The map/filter/sum chain as plain loops over a counter and over a slice
// of 10^7 values, 10 rounds each.
package main

import (
	"fmt"
	"time"
)

func main() {
	n := 10000000
	values := make([]int64, 0, n)
	for i := 0; i < n; i++ {
		values = append(values, int64(i))
	}
	var check int64
	for round := 0; round < 10; round++ {
		start := time.Now()
		var total int64
		for x := 0; x < n; x++ {
			y := int64(x) * 3
			if y%2 == 0 {
				total += y
			}
		}
		mid := time.Now()
		var again int64
		for _, x := range values {
			y := x * 3
			if y%2 == 0 {
				again += y
			}
		}
		done := time.Now()
		check += total + again
		fmt.Printf("round %d range_ns %d array_ns %d\n", round, mid.Sub(start).Nanoseconds(), done.Sub(mid).Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
