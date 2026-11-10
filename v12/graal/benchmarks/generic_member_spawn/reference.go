package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

func work(value int64) int64 { return value + 1 }
func choose() bool           { return true }

func runLoop[T ~bool](selected T, count int64) int64 {
	var total int64
	for index := int64(0); index < count; index++ {
		if selected {
			total += index
		}
	}
	return total
}

func step(name string, count int64) int64 {
	result := make(chan int64)
	if name != "generic_member_worker" {
		holder := struct{ work func(int64) int64 }{work: work}
		var total int64
		for index := int64(0); index < count; index++ {
			go func(value int64) { result <- holder.work(value) }(index)
			total += <-result
		}
		return total
	}
	selected := true
	if name == "generic_member_worker" {
		selected = choose()
	}
	holder := struct{ work func(bool, int64) int64 }{work: runLoop[bool]}
	go func() { result <- holder.work(selected, count) }()
	return <-result
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 {
		panic("usage: reference workload count expected warmups samples")
	}
	name := os.Args[1]
	if name != "generic_member_spawn" && name != "generic_member_typed" && name != "generic_member_worker" {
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
