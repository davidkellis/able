package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type counter struct{ n int64 }

func helper(delta int64) int64 { return delta*3 + 1 }

func (state *counter) advance(delta int64) int64 { state.n += helper(delta); return state.n }

func keep(task <-chan int64) <-chan int64 { return task }

func (state *counter) retain(task <-chan int64) <-chan int64 { return keep(task) }

func step(_ string, count int64) int64 {
	state := &counter{}
	gate := make(chan int64)
	done := make(chan int64, 1)
	go func() { done <- <-gate }()
	handle := state.retain(done)
	gate <- count
	count = <-handle
	var total int64
	for index := int64(0); index < count; index++ {
		total += state.advance(index)
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "producer_future" {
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
	for sample := -warmups; sample < samples; sample++ {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		checksum := step(os.Args[1], count)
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
}
