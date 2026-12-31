// Unbuffered hand-over: 500_000 numbers pass through two goroutines over
// unbuffered channels. 10 rounds.
package main

import (
	"fmt"
	"time"
)

func handOver(count int64) int64 {
	numbers, doubled := make(chan int64), make(chan int64)
	go func() {
		for i := int64(0); i < count; i++ {
			numbers <- i
		}
		close(numbers)
	}()
	go func() {
		for value := range numbers {
			doubled <- value * 2
		}
		close(doubled)
	}()
	total := int64(0)
	for value := range doubled {
		total += value
	}
	return total
}

func main() {
	check := int64(0)
	for round := 0; round < 10; round++ {
		start := time.Now()
		check += handOver(500000)
		fmt.Printf("round %d ns %d\n", round, time.Since(start).Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
