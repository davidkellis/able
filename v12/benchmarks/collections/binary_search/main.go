// slices.BinarySearch: 5 * 10^6 lookups in a sorted slice of 10^6 int64
// values, 10 rounds.
package main

import (
	"fmt"
	"slices"
	"time"
)

func main() {
	n := 1000000
	queries := 5000000
	xs := make([]int64, 0, n)
	var state int64 = 7
	for i := 0; i < n; i++ {
		state = (state*1103515245 + 12345) % 2147483648
		xs = append(xs, state%2000000)
	}
	slices.Sort(xs)
	var check int64
	for round := 0; round < 10; round++ {
		q := int64(round) + 11
		var found int64
		start := time.Now()
		for j := 0; j < queries; j++ {
			q = (q*1103515245 + 12345) % 2147483648
			if index, ok := slices.BinarySearch(xs, q%2000000); ok {
				found += 1 + int64(index)
			}
		}
		elapsed := time.Since(start)
		check += found
		fmt.Printf("round %d ns %d\n", round, elapsed.Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
