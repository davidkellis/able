package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type Cell struct{ value int64 }

func versioned(seed int64) int64 {
	state0 := seed
	remainder := state0 % 1021
	if remainder < 0 {
		remainder += 1021
	}
	state1 := &Cell{value: remainder}
	alias := state1
	state1.value++
	state2 := alias.value
	return state2
}

func step(count int64) int64 {
	if count < 0 || count > 1000000 {
		panic("count out of range")
	}
	total := int64(0)
	for index := int64(0); index < count; index++ {
		total += versioned(index)
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "local_versions" {
		panic("usage: reference local_versions count expected warmups samples")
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
