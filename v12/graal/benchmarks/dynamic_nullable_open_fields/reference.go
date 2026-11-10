package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type First struct{ value int64 }
type Second struct{ value int64 }

func step(count int64) int64 {
	first, second := &First{}, &Second{}
	h := make(chan any, 2)
	h <- first
	h <- second
	left, right := <-h, <-h
	close(h)
	total := int64(0)
	for index := int64(0); index < count; index++ {
		first.value, second.value = index, index+1
		selected := left
		if index%2 != 0 {
			selected = right
		}
		if index%8 == 0 {
			selected = nil
		}
		switch value := selected.(type) {
		case nil:
		case *First:
			total += value.value
		case *Second:
			total += value.value
		default:
			panic("invalid payload")
		}
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "dynamic_nullable_open_fields" {
		panic("usage: reference dynamic_nullable_open_fields count expected warmups samples")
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
