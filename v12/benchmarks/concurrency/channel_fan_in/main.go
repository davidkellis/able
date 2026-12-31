// Many producers, one consumer: 8 goroutines each send 250_000 pointers to
// structs into one channel of capacity 64. 10 rounds.
package main

import (
	"fmt"
	"sync"
	"time"
)

type reading struct{ source, value int64 }

func fanIn(tasks, perTask int64) int64 {
	readings := make(chan *reading, 64)
	var group sync.WaitGroup
	for t := int64(0); t < tasks; t++ {
		group.Add(1)
		go func() {
			for i := int64(0); i < perTask; i++ {
				readings <- &reading{t, i}
			}
			group.Done()
		}()
	}
	go func() {
		group.Wait()
		close(readings)
	}()
	total := int64(0)
	for r := range readings {
		total += r.source * r.value
	}
	return total
}

func main() {
	check := int64(0)
	for round := 0; round < 10; round++ {
		start := time.Now()
		check += fanIn(8, 250000)
		fmt.Printf("round %d ns %d\n", round, time.Since(start).Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
