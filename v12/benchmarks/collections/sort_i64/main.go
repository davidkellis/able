// slices.Sort (pdqsort, unstable) and slices.SortStableFunc on 10^6
// pseudo-random int64 values, 10 rounds each.
package main

import (
	"cmp"
	"fmt"
	"slices"
	"time"
)

func fill(n int, seed int64) []int64 {
	xs := make([]int64, 0, n)
	state := seed
	for i := 0; i < n; i++ {
		state = (state*1103515245 + 12345) % 2147483648
		xs = append(xs, state)
	}
	return xs
}

func main() {
	n := 1000000
	var check int64
	for round := 0; round < 10; round++ {
		xs := fill(n, int64(round)+1)
		start := time.Now()
		slices.Sort(xs)
		elapsed := time.Since(start)
		ys := fill(n, int64(round)+1)
		start = time.Now()
		slices.SortStableFunc(ys, cmp.Compare[int64])
		stable := time.Since(start)
		check += xs[0] + xs[n/2] + xs[n-1]
		fmt.Printf("round %d ns %d stable_ns %d\n", round, elapsed.Nanoseconds(), stable.Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
