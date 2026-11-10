package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type Box[T any] struct{ base T }

func choose[U any](_ *Box[int64], value U) U { return value }
func runLoop[U ~bool](_ *Box[int64], selected U, count int64) int64 {
	var total int64
	for index := int64(0); index < count; index++ {
		if selected {
			total += index
		}
	}
	return total
}
func step(name string, count int64) int64 {
	box := &Box[int64]{base: 11}
	if name == "dynamic_method_worker" {
		result := make(chan int64)
		go func() { result <- runLoop(box, true, count) }()
		return <-result
	}
	var total int64
	if name == "dynamic_method_bound" {
		saved := func(value bool) bool { return choose(box, value) }
		for index := int64(0); index < count; index++ {
			if saved(index&1 == 1) {
				total += index
			}
		}
	} else {
		for index := int64(0); index < count; index++ {
			if choose(box, index&1 == 1) {
				total += index
			}
		}
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 {
		panic("usage: reference workload count expected warmups samples")
	}
	name := os.Args[1]
	if name != "dynamic_method_call" && name != "dynamic_method_bound" && name != "dynamic_method_worker" {
		panic("unknown workload")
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
		checksum := step(name, count)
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
