// Matched Go program for v12/examples/benchmarks/future_pipeline: a producer,
// four workers and a cancelled task, joined like the Able futures.
package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strconv"
)

// arg returns command-line argument i as an int, or fallback when it is absent.
func arg(i, fallback int) int {
	if len(os.Args) <= i {
		return fallback
	}
	n, err := strconv.Atoi(os.Args[i])
	if err != nil {
		os.Exit(2)
	}
	return n
}

func blockScore(job int64) int64 {
	offset, total := job*64, int64(0)
	for index := int64(0); index < 64; index++ {
		value := offset + index
		total += value * ((value % 17) + 3)
	}
	return total
}

func main() {
	jobCount, workerCount := int64(arg(1, 8192)), int64(4)
	jobs := make(chan int64, 8192)
	results := make(chan int64, 8196)
	cancellationReady := make(chan int64, 1)

	produced := make(chan int64, 1)
	go func() {
		index := int64(0)
		for ; index < jobCount; index++ {
			jobs <- index
		}
		close(jobs)
		produced <- index
	}()
	workerTotals := make(chan int64, workerCount)
	for w := int64(0); w < workerCount; w++ {
		go func() {
			processed := int64(0)
			for job := range jobs {
				results <- blockScore(job)
				processed++
			}
			results <- -1
			workerTotals <- processed
		}()
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancelledDone := make(chan bool, 1)
	go func() {
		cancellationReady <- 1
		for ctx.Err() == nil {
			runtime.Gosched()
		}
		cancelledDone <- true
	}()
	cancellerDone := make(chan bool, 1)
	go func() {
		<-cancellationReady
		cancel()
		cancellerDone <- true
	}()

	completed, finished, total := int64(0), int64(0), int64(0)
	for finished < workerCount {
		value := <-results
		if value == -1 {
			finished++
		} else {
			completed++
			total += value
		}
	}
	producedCount := <-produced
	workerTotal := int64(0)
	for w := int64(0); w < workerCount; w++ {
		workerTotal += <-workerTotals
	}
	<-cancellerDone
	cancellationState := int64(0)
	if <-cancelledDone {
		cancellationState = 1
	}
	fmt.Printf("%d:%d:%d:%d:%d:%d\n", jobCount, completed, total, producedCount, workerTotal, cancellationState)
}
