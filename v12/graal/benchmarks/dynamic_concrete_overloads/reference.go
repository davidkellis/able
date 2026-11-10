package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

// These Go functions implement the selected concrete signatures. Go has no
// source overloads; both paths use ordinary native calls and the same values.
func integerIdentity(value int64) int64 { return value + 1 }
func booleanIdentity(value bool) bool   { return value }
func flag(value int64) bool             { return value&1 == 1 }
func step(name string, count int64) int64 {
	var total int64
	if name == "dynamic_concrete_spawn" {
		result := make(chan int64)
		for index := int64(0); index < count; index++ {
			go func(value int64) { result <- integerIdentity(value) }(index)
			total += <-result
		}
		return total
	}
	for index := int64(0); index < count; index++ {
		if booleanIdentity(flag(index)) {
			total += index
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
	if name != "dynamic_concrete_overloads" && name != "dynamic_concrete_open" && name != "dynamic_concrete_spawn" {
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
