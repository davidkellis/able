// map[int64]int64: insert 10^6 keys, then delete them all in insertion
// order, 5 rounds. An optional argument replaces 10^6.
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	n := 1000000
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil && v > 0 {
			n = v
		}
	}
	var check int64
	for round := 0; round < 5; round++ {
		m := map[int64]int64{}
		start := time.Now()
		for i := 0; i < n; i++ {
			m[int64(i)] = int64(i) * 3
		}
		mid := time.Now()
		for i := 0; i < n; i++ {
			if v, ok := m[int64(i)]; ok {
				delete(m, int64(i))
				check += v
			}
		}
		done := time.Now()
		check += int64(len(m))
		fmt.Printf("round %d insert_ns %d remove_ns %d\n", round, mid.Sub(start).Nanoseconds(), done.Sub(mid).Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
