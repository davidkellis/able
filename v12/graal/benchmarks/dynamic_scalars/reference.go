package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

func project(word string, enabled bool, low float32, high float64) float64 {
	width := float64(len(word))
	if enabled {
		return high + float64(low) + width
	}
	return high - float64(low) + width
}

func step(n int64) int64 {
	enabled := n%2 == 0
	word := "odd"
	if enabled {
		word = "even"
	}
	return int64(project(word, enabled, float32(n%1024), float64(n))) + n
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "dynamic_scalar_context" {
		panic("usage: reference dynamic_scalar_context count expected warmups samples")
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
			for n := int64(0); n < count; n++ {
				checksum += step(n)
			}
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
