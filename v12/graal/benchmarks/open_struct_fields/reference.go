package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type left struct{ value int64 }
type right struct {
	value int64
	tag   int32
}

type failure interface {
	message() string
	cause() failure
}

func (*left) message() string  { return "left" }
func (*left) cause() failure   { return nil }
func (*right) message() string { return "right" }
func (*right) cause() failure  { return nil }

func read(item failure) int64 {
	var value int64
	switch item := item.(type) {
	case *left:
		value = item.value
	case *right:
		value = item.value
	default:
		panic("invalid choice")
	}
	if value%7 == 0 {
		return value + 5
	}
	return value + 1
}

func step(n int64) int64 {
	var item failure
	if n%2 == 0 {
		item = &left{value: n + 1}
	} else {
		item = &right{value: 2*n + 3, tag: 1}
	}
	return read(item)
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "open_struct_fields" {
		panic("usage: reference open_struct_fields count expected warmups samples")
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
