package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

func step(name string, count int64) int64 {
	if name == "polymorphic_profile" {
		return profileStep(count)
	}
	type holder struct{ call func(int64) int64 }
	var counter int64
	box := holder{call: func(value int64) int64 { counter += value; return counter }}
	var total int64
	for index := int64(0); index < count; index++ {
		total += box.call(index)
	}
	return total
}

func profileStep(count int64) int64 {
	type holder struct{ call func(any) int64 }
	var counter int64
	box := holder{call: func(value any) int64 { counter++; return counter }}
	var total int64
	for index := int64(0); index < count; index++ {
		var value any = int8(7)
		if index%2 != 0 {
			value = false
		}
		total += box.call(value)
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || (os.Args[1] != "polymorphic_field" && os.Args[1] != "polymorphic_profile") {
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
