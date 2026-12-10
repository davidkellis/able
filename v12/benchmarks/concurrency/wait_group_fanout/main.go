// WaitGroup fan-out/fan-in: start 10^5 goroutines that each add their index
// to an atomic.Int64 and call Done; wait for all. 10 rounds.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func fanOut(count int) int64 {
	var total atomic.Int64
	var group sync.WaitGroup
	group.Add(count)
	for i := 0; i < count; i++ {
		value := int64(i)
		go func() {
			total.Add(value)
			group.Done()
		}()
	}
	group.Wait()
	return total.Load()
}

func main() {
	count := 100000
	var check int64
	for round := 0; round < 10; round++ {
		start := time.Now()
		check += fanOut(count)
		fmt.Printf("round %d ns %d\n", round, time.Since(start).Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
