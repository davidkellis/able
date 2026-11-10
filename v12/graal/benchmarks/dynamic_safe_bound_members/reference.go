package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type Advance interface {
	advance(int64) int64
	record(int64)
}
type Counter struct{ value int64 }

func (c *Counter) advance(amount int64) int64 { return c.value + amount }
func (c *Counter) record(amount int64)        { c.value += amount }

func step(n int64) int64 {
	counter := &Counter{value: n}
	var view Advance = counter
	var receiver Advance
	if n%8 != 0 {
		receiver = view
	}
	var candidate func(int64) int64
	var action func(int64)
	if receiver != nil {
		candidate = receiver.advance
		action = receiver.record
	}
	selected := candidate
	if selected == nil {
		selected = func(amount int64) int64 { return 0 }
	}
	write := action
	if write == nil {
		write = func(amount int64) {}
	}
	write(3)
	return selected(7)
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "dynamic_safe_bound_members" {
		panic("usage: reference dynamic_safe_bound_members count expected warmups samples")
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
