package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type box[T any] struct{ value T }

func from[T any](value T) *box[T] { return &box[T]{value: value} }

type problem struct{ code int64 }

func (*problem) Error() string { return "payload" }

func get(values []error, index int32) error {
	if index < 0 || int(index) >= len(values) {
		return nil
	}
	return values[index]
}

func set(values []error, index int32, value error) error {
	if index < 0 || int(index) >= len(values) {
		return fmt.Errorf("index %d out of bounds for length %d", index, len(values))
	}
	values[index] = value
	return nil
}

func step(name string, count int64) int64 {
	var total int64
	if name == "definition_factory" {
		factory := from[int64]
		for index := int64(0); index < count; index++ {
			value := factory(index)
			total += value.value
		}
	} else {
		issue := &problem{}
		values := []error{issue}
		for index := int64(0); index < count; index++ {
			issue.code = index
			if err := set(values, 0, issue); err != nil {
				panic(err)
			}
			saved := get(values, 0)
			value, ok := saved.(*problem)
			if !ok {
				panic("wrong payload")
			}
			total += value.code
		}
	}
	return total
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 {
		panic("usage: reference workload count expected warmups samples")
	}
	name := os.Args[1]
	if name != "definition_factory" && name != "canonical_array_completion" {
		panic("unknown workload")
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
		checksum := step(name, count)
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
