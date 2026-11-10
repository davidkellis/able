package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type optionalI32 struct {
	present bool
	value   int32
}

type optionalI64 struct {
	present bool
	value   int64
}

type callbackBox[T any] struct{ value T }

func callbackIdentity[T any](value T) T { return value }

func step(count int64) int64 {
	if count < 0 || count > 1000000 {
		panic("count out of range")
	}
	small := callbackBox[func(optionalI32) int64]{value: callbackIdentity(func(value optionalI32) int64 {
		if value.present {
			return int64(value.value)
		}
		return 3
	})}
	large := callbackBox[func(optionalI64) int64]{value: callbackIdentity(func(value optionalI64) int64 {
		if value.present {
			return value.value
		}
		return 5
	})}
	total := int64(0)
	for index := int64(0); index < count; index++ {
		if index&1 == 0 {
			total += small.value(optionalI32{present: true, value: int32(index)})
		} else {
			total += large.value(optionalI64{present: true, value: index})
		}
		total += small.value(optionalI32{}) + large.value(optionalI64{})
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "dynamic_callback_keys" {
		panic("usage: reference dynamic_callback_keys count expected warmups samples")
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
