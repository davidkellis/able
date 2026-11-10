package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type offset struct{ value int64 }
type runner[T any] struct {
	offset int64
	item   T
}

func feed[T, R any](owner *runner[T], value int64, callback func(int64) R) R {
	return callback(value + owner.offset)
}

func step(count int64) int64 {
	if count < 0 || count > 1000000 {
		panic("count out of range")
	}
	owner := &runner[int64]{offset: 3, item: 0}
	base := &offset{value: 4}
	total := int64(0)
	for index := int64(0); index < count; index++ {
		total += feed[int64, int64](owner, index, func(value int64) int64 { return value + base.value })
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "hkt_namespaces" {
		panic("usage: reference hkt_namespaces count expected warmups samples")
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
