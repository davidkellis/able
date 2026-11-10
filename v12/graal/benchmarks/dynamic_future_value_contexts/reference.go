package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync/atomic"
	"time"
)

type future[T any] struct {
	done   chan struct{}
	ready  atomic.Bool
	result T
}

func makeFuture[T any](value T) *future[T] {
	task := &future[T]{done: make(chan struct{})}
	go func() { task.result = value; task.ready.Store(true); close(task.done) }()
	return task
}

func choose(task *future[bool]) *future[bool] { return task }
func read(task *future[int32]) *future[int32] { return task }
func observe[T any](task *future[T]) T {
	if !task.ready.Load() {
		<-task.done
	}
	return task.result
}

func step(count int64) int64 {
	if count < 0 || count > 1000000 {
		panic("count out of range")
	}
	flag := makeFuture(false)
	number := makeFuture(int32(7))
	total := int64(0)
	for index := int64(0); index < count; index++ {
		if observe(choose(flag)) {
			total += index
		} else {
			total += index + int64(observe(read(number)))
		}
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "dynamic_future_value_contexts" {
		panic("usage: reference dynamic_future_value_contexts count expected warmups samples")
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
			checksum := step(count)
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
