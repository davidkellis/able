package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type number struct {
	width uint8
	value int64
}

func make32(value int64) int32 {
	if value < -2147483648 || value > 2147483647 {
		panic("i32 overflow")
	}
	return int32(value)
}
func make64(value int64) int64 { return value }

type callable struct {
	narrow func(int64) int32
	wide   func(int64) int64
}

func (f callable) call(value int64) number {
	if f.narrow != nil {
		return number{32, int64(f.narrow(value))}
	}
	return number{64, f.wide(value)}
}
func step(count int64) int64 {
	if count < 0 || count > 1000000 {
		panic("count out of range")
	}
	selected := callable{narrow: make32}
	read := func(value int64) int64 {
		result := selected.call(value)
		if result.width == 32 {
			return result.value * 3
		}
		return result.value * 5
	}
	total := int64(0)
	for index := int64(0); index < count; index++ {
		if index&1 == 0 {
			selected = callable{narrow: make32}
		} else {
			selected = callable{wide: make64}
		}
		total += read(index)
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "dynamic_callable_storage" {
		panic("usage: reference dynamic_callable_storage count expected warmups samples")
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
