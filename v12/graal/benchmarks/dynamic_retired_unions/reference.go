package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type counter[T any] struct{ value T }

// The closed union retains its original tag and shared counter payload.
// Select the alternative once, as in the Able match around the hot loop.
type choice struct {
	tag    uint8
	number *counter[int64]
	text   string
}

var payload = &counter[int64]{}
var state = choice{tag: 0, number: payload}

func step(count int64) int64 {
	if count < 0 || count > 1000000 {
		panic("count out of range")
	}
	if state.tag != 0 {
		return -1
	}
	value := state.number
	value.value = 0
	for index := int64(0); index < count; index++ {
		value.value += index + 7
	}
	return value.value
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "dynamic_retired_unions" {
		panic("usage: reference dynamic_retired_unions count expected warmups samples")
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
