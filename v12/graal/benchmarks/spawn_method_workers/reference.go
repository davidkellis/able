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

type runner struct {
	bias           int64
	ready, release chan bool
}
type offset struct{ value int64 }

func worker[R any](owner *runner, callback func(int64) R) R {
	owner.ready <- true
	<-owner.release
	total := int64(0)
	for index := int64(0); index < 25000; index++ {
		total += index
	}
	return callback(total + owner.bias)
}
func step(count int64) int64 {
	if count < 0 || count > 64 {
		panic("count out of range")
	}
	ready, release := make(chan bool, count), make(chan bool)
	owner := &runner{bias: 3, ready: ready, release: release}
	extra := &offset{value: 4}
	results := make([]int64, count)
	var finished sync.WaitGroup
	finished.Add(int(count))
	for index := int64(0); index < count; index++ {
		callback := func(value int64) int64 { return value + extra.value }
		go func(index int64, callback func(int64) int64) {
			defer finished.Done()
			results[index] = worker(owner, callback)
		}(index, callback)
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
	if len(os.Args) != 6 || os.Args[1] != "spawn_method_workers" {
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
