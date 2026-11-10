package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

var retainedValues = []int64{0, 0}

type mismatch struct{}

func (mismatch) Error() string { return "open value does not match i64" }

type indexError struct{ index, length int64 }

func (e indexError) Error() string {
	return fmt.Sprintf("index %d out of bounds for length %d", e.index, e.length)
}
func assign(values []int64, index int64, value any) (int64, error) {
	var converted int64
	switch value := value.(type) {
	case int64:
		converted = value
	case int32:
		converted = int64(value)
	default:
		return 0, mismatch{}
	}
	if index < 0 || index >= int64(len(values)) {
		return 0, indexError{index, int64(len(values))}
	}
	values[index] = converted
	return converted, nil
}
func read(values []int64, index int64) int64 {
	if index < 0 || index >= int64(len(values)) {
		panic("index out of bounds")
	}
	return values[index]
}
func known(values []int64, count int64) int64 {
	failed := int64(0)
	for i := int64(0); i < count; i++ {
		if _, err := assign(values, i&1, "wrong"); err != nil {
			failed++
		} else {
			panic("write succeeded")
		}
		if _, err := assign(values, i&1, read(values, i&1)+1); err != nil {
			panic(err)
		}
	}
	return failed
}
func step(count int64) int64 {
	values := retainedValues
	assign(values, 0, int64(0))
	assign(values, 1, int64(0))
	failed := int64(0)
	for i := int64(0); i < count; i++ {
		if _, err := assign(values, i&1, "wrong"); err != nil {
			failed++
		} else {
			panic("write succeeded")
		}
		if _, err := assign(values, i&1, read(values, i&1)+1); err != nil {
			panic(err)
		}
	}
	failed += known(values, count)
	return read(values, 0) + read(values, 1) + failed
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "index_assignments" {
		panic("usage: reference index_assignments count expected warmups samples")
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
