package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

var bounds = errors.New("index out of bounds")

func get(values []int64, index int32) (int64, bool) {
	if index < 0 || int64(index) >= int64(len(values)) {
		return 0, false
	}
	return values[index], true
}

func set(values []int64, index int32, value int64) error {
	if index < 0 || int64(index) >= int64(len(values)) {
		return bounds
	}
	values[index] = value
	return nil
}

func step(name string, count int64) int64 {
	values := []int64{0}
	var total int64
	if name == "scoped_generic_bound" {
		write := func(index int32, value int64) error { return set(values, index, value) }
		read := func(index int32) (int64, bool) { return get(values, index) }
		for index := int64(0); index < count; index++ {
			if err := write(0, index); err != nil {
				panic(err)
			}
			value, ok := read(0)
			if !ok {
				panic("missing element")
			}
			total += value
		}
	} else {
		for index := int64(0); index < count; index++ {
			if err := set(values, 0, index); err != nil {
				panic(err)
			}
			value, ok := get(values, 0)
			if !ok {
				panic("missing element")
			}
			total += value
		}
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "scoped_generic_call" && os.Args[1] != "scoped_generic_bound" {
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
