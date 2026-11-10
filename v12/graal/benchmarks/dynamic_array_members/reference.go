package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

func step(name string, count int64) int64 {
	values := []int64{0}
	var total int64
	if name == "dynamic_array_bound" {
		appendValue := func(value int64) { values = append(values, value) }
		take := func() int64 { n := len(values) - 1; value := values[n]; values = values[:n]; return value }
		for index := int64(0); index < count; index++ {
			appendValue(index)
			total += take()
		}
	} else {
		for index := int64(0); index < count; index++ {
			values = append(values, index)
			n := len(values) - 1
			value := values[n]
			values = values[:n]
			total += value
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
	if name != "dynamic_array_call" && name != "dynamic_array_bound" {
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
