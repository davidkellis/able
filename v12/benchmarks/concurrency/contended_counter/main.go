// Contended counter: 8 goroutines each add 1 to one shared counter 250_000
// times (2 * 10^6 updates per round), first with atomic.Int64.Add, then with
// a sync.Mutex-guarded field. 10 rounds of each.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func atomicRound(tasks, perTask int) int64 {
	var counter atomic.Int64
	var group sync.WaitGroup
	for t := 0; t < tasks; t++ {
		group.Add(1)
		go func() {
			for i := 0; i < perTask; i++ {
				counter.Add(1)
			}
			group.Done()
		}()
	}
	group.Wait()
	return counter.Load()
}

func mutexRound(tasks, perTask int) int64 {
	var lock sync.Mutex
	var value int64
	var group sync.WaitGroup
	for t := 0; t < tasks; t++ {
		group.Add(1)
		go func() {
			for i := 0; i < perTask; i++ {
				lock.Lock()
				value++
				lock.Unlock()
			}
			group.Done()
		}()
	}
	group.Wait()
	return value
}

func main() {
	tasks, perTask := 8, 250000
	var check int64
	for round := 0; round < 10; round++ {
		start := time.Now()
		check += atomicRound(tasks, perTask)
		fmt.Printf("atomic round %d ns %d\n", round, time.Since(start).Nanoseconds())
	}
	for round := 0; round < 10; round++ {
		start := time.Now()
		check += mutexRound(tasks, perTask)
		fmt.Printf("mutex round %d ns %d\n", round, time.Since(start).Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
