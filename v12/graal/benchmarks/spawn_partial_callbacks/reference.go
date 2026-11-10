package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type worker struct{ bias int64 }

func (owner *worker) run(seed, extra int64) int64 {
	total := int64(0)
	for index := int64(0); index < 25000; index++ {
		total += index + seed
	}
	return total + owner.bias + extra
}

func partial(owner *worker, seed int64) func(int64) int64 {
	return func(extra int64) int64 { return owner.run(seed, extra) }
}

func step(count int64) int64 {
	if count < 0 || count > 64 {
		panic("count out of range")
	}
	owner := &worker{bias: 3}
	callbacks := make([]func(int64) int64, 0, count)
	for index := int64(0); index < count; index++ {
		callbacks = append(callbacks, partial(owner, index))
	}
	total := int64(0)
	for _, callback := range callbacks {
		total += callback(4)
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "spawn_partial_callbacks" {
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
}
