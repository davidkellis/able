// map insert, lookup (hits, then misses) and delete of 10^6 keys, for int64
// keys and for string keys built before timing, 5 rounds. An optional
// argument replaces 10^6.
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func scatter(i int) int64 { return (int64(i) * 2654435761) % 4294967296 }

func intRound(n int) int64 {
	m := map[int64]int64{}
	start := time.Now()
	for i := 0; i < n; i++ {
		m[scatter(i)] = int64(i)
	}
	inserted := time.Now()
	var check int64
	for i := 0; i < n; i++ {
		if v, ok := m[scatter(i)]; ok {
			check += v
		}
	}
	hits := time.Now()
	for i := 0; i < n; i++ {
		if v, ok := m[scatter(i)+4294967296]; ok {
			check += v
		}
	}
	misses := time.Now()
	for i := 0; i < n; i++ {
		k := scatter(i)
		if v, ok := m[k]; ok {
			delete(m, k)
			check += v
		}
	}
	done := time.Now()
	fmt.Printf("i64 insert_ns %d hit_ns %d miss_ns %d remove_ns %d\n", inserted.Sub(start).Nanoseconds(),
		hits.Sub(inserted).Nanoseconds(), misses.Sub(hits).Nanoseconds(), done.Sub(misses).Nanoseconds())
	return check + int64(len(m))
}

func stringRound(keys, absent []string) int64 {
	n := len(keys)
	m := map[string]int64{}
	start := time.Now()
	for i := 0; i < n; i++ {
		m[keys[i]] = int64(i)
	}
	inserted := time.Now()
	var check int64
	for i := 0; i < n; i++ {
		if v, ok := m[keys[i]]; ok {
			check += v
		}
	}
	hits := time.Now()
	for i := 0; i < n; i++ {
		if v, ok := m[absent[i]]; ok {
			check += v
		}
	}
	misses := time.Now()
	for i := 0; i < n; i++ {
		if v, ok := m[keys[i]]; ok {
			delete(m, keys[i])
			check += v
		}
	}
	done := time.Now()
	fmt.Printf("str insert_ns %d hit_ns %d miss_ns %d remove_ns %d\n", inserted.Sub(start).Nanoseconds(),
		hits.Sub(inserted).Nanoseconds(), misses.Sub(hits).Nanoseconds(), done.Sub(misses).Nanoseconds())
	return check + int64(len(m))
}

func main() {
	n := 1000000
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil && v > 0 {
			n = v
		}
	}
	keys := make([]string, 0, n)
	absent := make([]string, 0, n)
	for i := 0; i < n; i++ {
		keys = append(keys, "key-"+strconv.FormatInt(scatter(i), 10))
		absent = append(absent, "absent-"+strconv.Itoa(i))
	}
	var check int64
	for round := 0; round < 5; round++ {
		fmt.Printf("round %d\n", round)
		check += intRound(n) + stringRound(keys, absent)
	}
	fmt.Printf("check %d\n", check)
}
