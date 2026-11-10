package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type Addend struct{ value int64 }

func (a *Addend) apply(amount int64) int64 { return a.value + amount }

type Holder struct {
	seed     int64
	callback *Addend
}

func callback(self *Holder, amount int64) int64 { return self.seed - amount }

func step(n int64) int64 {
	holder := Holder{seed: n}
	if n%8 != 0 {
		holder.callback = &Addend{value: n}
	}
	selected := holder.callback
	if selected != nil {
		return selected.apply(7)
	}
	return callback(&holder, 7)
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "dynamic_apply_collision" {
		panic("usage: reference dynamic_apply_collision count expected warmups samples")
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
