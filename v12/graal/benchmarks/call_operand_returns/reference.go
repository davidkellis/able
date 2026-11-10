package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

// The first Able argument is a side-effect-free read. Returning from the second
// argument exits increment before add is invoked, so no call remains in Go.
func increment(value int64) int64 { return value + 1 }

func step(count int64) int64 {
	var total int64
	for index := int64(0); index < count; index++ {
		total += increment(index)
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "call_operand_returns" {
		panic("usage: reference call_operand_returns count expected warmups samples")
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
