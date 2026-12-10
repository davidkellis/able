// Semaphore-limited pipeline: 10^5 items; the producer takes a slot in a
// buffered channel of capacity 8 (Go's idiomatic semaphore) before starting
// each item's goroutine, which does a little work (200 LCG steps), adds the
// result to an atomic.Int64 and frees the slot. A WaitGroup joins the round.
// 10 rounds.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func work(seed int64) int64 {
	state := seed
	for i := 0; i < 200; i++ {
		state = (state*1103515245 + 12345) % 2147483648
	}
	return state
}

func pipeline(items, limit int) int64 {
	permits := make(chan struct{}, limit)
	var total atomic.Int64
	var group sync.WaitGroup
	group.Add(items)
	for i := 0; i < items; i++ {
		seed := int64(i)
		permits <- struct{}{}
		go func() {
			total.Add(work(seed))
			<-permits
			group.Done()
		}()
	}
	group.Wait()
	return total.Load()
}

func main() {
	items := 100000
	var check int64
	for round := 0; round < 10; round++ {
		start := time.Now()
		check += pipeline(items, 8)
		fmt.Printf("round %d ns %d\n", round, time.Since(start).Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
