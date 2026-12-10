// Union and intersection of two map[int64]struct{} sets of 10^6 values
// (multiples of 2 and of 3), 10 rounds: union clones one set and adds the
// other; intersection probes one set with the other's keys.
package main

import (
	"fmt"
	"maps"
	"time"
)

func main() {
	n := 1000000
	twos := make(map[int64]struct{}, n)
	threes := make(map[int64]struct{}, n)
	for i := 0; i < n; i++ {
		twos[int64(i)*2] = struct{}{}
		threes[int64(i)*3] = struct{}{}
	}
	var check int64
	for round := 0; round < 10; round++ {
		start := time.Now()
		both := maps.Clone(twos)
		for k := range threes {
			both[k] = struct{}{}
		}
		mid := time.Now()
		common := map[int64]struct{}{}
		for k := range twos {
			if _, ok := threes[k]; ok {
				common[k] = struct{}{}
			}
		}
		done := time.Now()
		check += int64(len(both)) + int64(len(common))
		fmt.Printf("round %d union_ns %d intersection_ns %d\n", round, mid.Sub(start).Nanoseconds(), done.Sub(mid).Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
