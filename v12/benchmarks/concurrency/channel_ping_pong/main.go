// Request and reply: 4 clients each ask one server 50_000 questions over
// buffered channels and wait for every answer. 10 rounds.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type question struct {
	value  int64
	answer chan int64
}

func ask(clients, perClient int64) int64 {
	questions := make(chan *question, 16)
	var total atomic.Int64
	var group sync.WaitGroup
	for c := int64(0); c < clients; c++ {
		group.Add(1)
		go func() {
			answer := make(chan int64, 1)
			sum := int64(0)
			for i := int64(0); i < perClient; i++ {
				questions <- &question{i, answer}
				sum += <-answer
			}
			total.Add(sum)
			group.Done()
		}()
	}
	go func() {
		for q := range questions {
			q.answer <- q.value + 1
		}
	}()
	group.Wait()
	close(questions)
	return total.Load()
}

func main() {
	check := int64(0)
	for round := 0; round < 10; round++ {
		start := time.Now()
		check += ask(4, 50000)
		fmt.Printf("round %d ns %d\n", round, time.Since(start).Nanoseconds())
	}
	fmt.Printf("check %d\n", check)
}
