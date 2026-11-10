package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type reader interface{ Read(int64, int64) int64 }
type box struct{ bias int64 }

func (b box) Base(index int64) int64      { return b.bias + index }
func (b box) Read(tag, index int64) int64 { return b.Base(index) }
func makeReader() reader                  { return box{bias: 7} }
func stepView(count int64) int64 {
	if count < 0 || count > 1000000 {
		panic("count out of range")
	}
	value := makeReader()
	total := int64(0)
	for index := int64(0); index < count; index++ {
		total += value.Read(index, index)
	}
	return total
}
func stepCalls(count int64) int64 {
	if count < 0 || count > 1000000 {
		panic("count out of range")
	}
	total := int64(0)
	for index := int64(0); index < count; index++ {
		value := makeReader()
		total += value.Read(index, index)
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || (os.Args[1] != "dynamic_late_interface_view" && os.Args[1] != "dynamic_late_interface_calls") {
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
	done := make(chan struct{})
	go func() {
		defer close(done)
		for sample := -warmups; sample < samples; sample++ {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			checksum := int64(0)
			if os.Args[1] == "dynamic_late_interface_view" {
				checksum = stepView(count)
			} else {
				checksum = stepCalls(count)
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
