package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type Holder struct{ callback func(int64) int64 }

func step(n int64) int64 {
	key := n % 4
	if key < 0 {
		key += 4
	}
	var selected func(int64) int64
	switch key {
	case 0:
		selected = func(value int64) int64 { return value + 1 }
	case 1:
		selected = func(value int64) int64 { return value + 2 }
	case 2:
		selected = func(value int64) int64 { return value + 3 }
	default:
		selected = func(value int64) int64 { return value + 4 }
	}
	absentKey := n % 8
	if absentKey < 0 {
		absentKey += 8
	}
	var holder *Holder
	if absentKey != 7 {
		holder = &Holder{callback: selected}
	}
	result := int64(0)
	if holder != nil {
		result = holder.callback(n)
	}
	return n + result
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "dynamic_safe_callable_fields" {
		panic("usage: reference dynamic_safe_callable_fields count expected warmups samples")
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
