// One producer, one consumer: 5 * 10^6 numbers through a channel of capacity
// 128. 10 rounds.
package main

import (
	"fmt"
	"time"
)

func pair(count int64) int64 {
	numbers := make(chan int64, 128)
	go func() {
		for i := int64(0); i < count; i++ {
			numbers <- i
		}
		close(numbers)
	}()
	total := int64(0)
	for value := range numbers {
		total += value
	}
	return total
}

func main() {
	check := int64(0)
	for round := 0; round < 10; round++ {
		start := time.Now()
		check += pair(5000000)
		fmt.Printf("round %d ns %d\n", round, time.Since(start).Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
