package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"
)

func worker(tag int64, ready, release chan int64) int64 {
	if tag < 0 || tag > 63 {
		panic("count out of range")
	}
	ready <- tag
	<-release
	total := int64(0)
	for index := int64(0); index < 25000; index++ {
		total += index + tag
	}
	return total
}
func step(count int64) int64 {
	if count < 0 || count > 64 {
		panic("count out of range")
	}
	ready, release := make(chan int64, count), make(chan int64)
	results := make([]int64, count)
	var finished sync.WaitGroup
	finished.Add(int(count))
	for index := int64(0); index < count; index++ {
		go func(index int64) { defer finished.Done(); results[index] = worker(index, ready, release) }(index)
	}
	for index := int64(0); index < count; index++ {
		<-ready
	}
	close(release)
	finished.Wait()
	total := int64(0)
	for _, value := range results {
		total += value
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "fiber_worker_batches" {
		panic("usage: reference workload count expected warmups samples")
	}
	arguments := make([]int64, 4)
	for index, text := range os.Args[2:] {
		value, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			panic(err)
		}
		arguments[index] = value
	}
	count, expected, warmups, samples := arguments[0], arguments[1], arguments[2], arguments[3]
	output := json.NewEncoder(os.Stdout)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for sample := -warmups; sample < samples; sample++ {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			checksum := int64(0)
			checksum = step(count)
			elapsed := time.Since(start).Nanoseconds()
			runtime.ReadMemStats(&after)
			if checksum != expected {
				panic(fmt.Sprintf("checksum %d, expected %d", checksum, expected))
			}
			phase := "sample"
			if sample < 0 {
				phase = "warmup"
			}
			if err := output.Encode(map[string]any{"phase": phase, "ns": elapsed, "checksum": checksum, "allocated_bytes": after.TotalAlloc - before.TotalAlloc}); err != nil {
				panic(err)
			}
		}
	}()
	<-done
}
