// Waiting for several channels: two producers send 100_000 numbers each into
// their own channel of capacity 16, and one goroutine takes whichever is ready
// with select. 10 rounds.
package main

import (
	"fmt"
	"time"
)

func produce(target chan int64, count int64) {
	for i := int64(0); i < count; i++ {
		target <- i
	}
}

func choose(count int64) int64 {
	left, right := make(chan int64, 16), make(chan int64, 16)
	go produce(left, count)
	go produce(right, count)
	total := int64(0)
	for taken := int64(0); taken < 2*count; taken++ {
		select {
		case value := <-left:
			total += value
		case value := <-right:
			total += value * 2
		}
	}
	return total
}

func main() {
	check := int64(0)
	for round := 0; round < 10; round++ {
		start := time.Now()
		check += choose(100000)
		fmt.Printf("round %d ns %d\n", round, time.Since(start).Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
