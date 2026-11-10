package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

var counter int64
var original = item{7}

type lens interface {
	step(int64) int64
	read() int64
}
type item struct{ value int64 }

func advance(amount int64) int64           { counter += amount; return counter }
func (self *item) step(amount int64) int64 { self.value += advance(amount); return self.value }
func (self *item) read() int64             { return self.value }
func step(name string, count int64) int64 {
	if name != "captured_override" && name != "merged_override" && name != "static_dependency" {
		panic("unknown workload")
	}
	counter = 0
	original.value = 7
	var value lens = &original
	var total int64
	for index := int64(0); index < count; index++ {
		total += value.step(index)
	}
	return total + value.read()
}
func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 {
		panic("usage: reference workload count expected warmups samples")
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
	for sample := -warmups; sample < samples; sample++ {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		checksum := step(os.Args[1], count)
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
}
