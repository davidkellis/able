// slices.Sort and slices.SortStableFunc on 2 * 10^5 pseudo-random strings
// (8 to 15 letters), 10 rounds each.
package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

func fill(n int, seed int64) []string {
	xs := make([]string, 0, n)
	state := seed
	letters := "abcdefghijklmnop"
	for i := 0; i < n; i++ {
		state = (state*1103515245 + 12345) % 2147483648
		count := 8 + state%8
		var b strings.Builder
		for k := int64(0); k < count; k++ {
			state = (state*1103515245 + 12345) % 2147483648
			b.WriteByte(letters[(state/65536)%16])
		}
		xs = append(xs, b.String())
	}
	return xs
}

func main() {
	n := 200000
	var check int64
	for round := 0; round < 10; round++ {
		xs := fill(n, int64(round)+1)
		start := time.Now()
		slices.Sort(xs)
		elapsed := time.Since(start)
		ys := fill(n, int64(round)+1)
		start = time.Now()
		slices.SortStableFunc(ys, strings.Compare)
		stable := time.Since(start)
		check += int64(len(xs[0]) + len(xs[n/2]) + len(xs[n-1]))
		fmt.Printf("round %d ns %d stable_ns %d\n", round, elapsed.Nanoseconds(), stable.Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
