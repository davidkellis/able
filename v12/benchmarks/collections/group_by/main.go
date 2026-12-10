// Grouping 10^6 int64 values into 1000 groups with a map of slices,
// 10 rounds.
package main

import (
	"fmt"
	"time"
)

func main() {
	n := 1000000
	xs := make([]int64, 0, n)
	var state int64 = 3
	for i := 0; i < n; i++ {
		state = (state*1103515245 + 12345) % 2147483648
		xs = append(xs, state)
	}
	var check int64
	for round := 0; round < 10; round++ {
		start := time.Now()
		groups := map[int64][]int64{}
		for _, x := range xs {
			k := x % 1000
			groups[k] = append(groups[k], x)
		}
		elapsed := time.Since(start)
		var digest int64
		for k, v := range groups {
			digest += k * int64(len(v))
		}
		check += digest + int64(len(groups))
		fmt.Printf("round %d ns %d\n", round, elapsed.Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
