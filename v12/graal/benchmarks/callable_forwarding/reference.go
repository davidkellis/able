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
type runner struct{ offset, value int64 }

type holder struct{ action *runner }

func (owner *runner) apply(callback func(int64) int64) int64 {
	return callback(owner.value + owner.offset)
}

func relay(owner *holder, callback func(int64) int64) int64 {
	return owner.action.apply(callback)
}

func step(count int64) int64 {
	if count < 0 || count > 1000000 {
		panic("count out of range")
	}
	owner := &holder{action: &runner{offset: 3}}
	base := &offset{value: 4}
	saved := func(value int64) int64 { return value + base.value }
	total := int64(0)
	for index := int64(0); index < count; index++ {
		owner.action.value = index
		total += relay(owner, saved)
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "callable_forwarding" {
		panic("usage: reference callable_forwarding count expected warmups samples")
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
