// sort.SliceStable and slices.SortStableFunc on 10^6 records by an int64
// key with many duplicates, 10 rounds each.
package main

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"time"
)

type Rec struct {
	key int64
	id  int64
}

func fill(n int, seed int64) []Rec {
	xs := make([]Rec, 0, n)
	state := seed
	for i := 0; i < n; i++ {
		state = (state*1103515245 + 12345) % 2147483648
		xs = append(xs, Rec{key: state % 100000, id: int64(i)})
	}
	return xs
}

func main() {
	n := 1000000
	var check int64
	for round := 0; round < 10; round++ {
		xs := fill(n, int64(round)+1)
		start := time.Now()
		sort.SliceStable(xs, func(i, j int) bool { return xs[i].key < xs[j].key })
		elapsed := time.Since(start)
		ys := fill(n, int64(round)+1)
		start = time.Now()
		slices.SortStableFunc(ys, func(a, b Rec) int { return cmp.Compare(a.key, b.key) })
		other := time.Since(start)
		var digest int64
		for _, r := range xs {
			digest = (digest*31 + r.id) % 1000000007
		}
		check = (check + digest) % 1000000007
		fmt.Printf("round %d ns %d slices_ns %d\n", round, elapsed.Nanoseconds(), other.Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
