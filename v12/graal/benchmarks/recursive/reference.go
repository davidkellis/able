package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

func quicksort(values []int64, low, high int64) {
	if low >= high {
		return
	}
	pivot := values[(low+high)/2]
	left, right := low, high
	for left <= right {
		for values[left] < pivot {
			left++
		}
		for values[right] > pivot {
			right--
		}
		if left <= right {
			saved := values[left]
			values[left] = values[right]
			values[right] = saved
			left++
			right--
		}
	}
	if low < right {
		quicksort(values, low, right)
	}
	if left < high {
		quicksort(values, left, high)
	}
}

func step(seed int64) int64 {
	values := make([]int64, 0, 64)
	value := seed % 10007
	for index := int64(0); index < 64; index++ {
		value = (value*73 + 19) % 10007
		values = append(values, value)
	}
	quicksort(values, 0, 63)
	hash := int64(0)
	for _, item := range values {
		hash = (hash*131 + item) % 1000000007
	}
	return hash
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "recursive_quicksort" {
		panic("usage: reference recursive_quicksort count expected warmups samples")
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
		checksum := int64(0)
		for seed := int64(0); seed < count; seed++ {
			checksum += step(seed)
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
}
