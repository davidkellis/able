// Iteration over a map[int64]int64 and a map[int64]struct{} set of 10^6
// entries, 10 rounds: range over entries, over keys, a callback per entry
// and range over the set. An optional argument replaces 10^6.
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type entry struct{ key, value int64 }

//go:noinline
func each(m map[int64]int64, visit func(entry)) {
	for k, v := range m {
		visit(entry{k, v})
	}
}

func main() {
	n := 1000000
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil && v > 0 {
			n = v
		}
	}
	m := map[int64]int64{}
	set := map[int64]struct{}{}
	for i := 0; i < n; i++ {
		m[int64(i)] = int64(i) * 3
		set[int64(i)*7] = struct{}{}
	}
	var check int64
	for round := 0; round < 10; round++ {
		start := time.Now()
		var total int64
		for k, v := range m {
			total += k + v
		}
		afterFor := time.Now()
		for k := range m {
			total += k
		}
		afterKeys := time.Now()
		each(m, func(e entry) { total += e.value })
		afterEach := time.Now()
		for v := range set {
			total += v
		}
		done := time.Now()
		check += total
		fmt.Printf("round %d for_ns %d keys_ns %d each_ns %d set_ns %d\n", round, afterFor.Sub(start).Nanoseconds(),
			afterKeys.Sub(afterFor).Nanoseconds(), afterEach.Sub(afterKeys).Nanoseconds(), done.Sub(afterEach).Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
