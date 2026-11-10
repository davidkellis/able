package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type counter struct{ value int64 }

var retainedCounter = &counter{}

type mismatch struct{}

func (mismatch) Error() string { return "open value does not match i64" }

func assign(cell *counter, value any) (any, error) {
	switch value := value.(type) {
	case int64:
		cell.value = value
		return value, nil
	case int32:
		cell.value = int64(value)
		return cell.value, nil
	default:
		return nil, mismatch{}
	}
}

func step(count int64) int64 {
	cell := retainedCounter
	cell.value = 0
	failed := int64(0)
	for i := int64(0); i < count; i++ {
		if _, err := assign(cell, "wrong"); err != nil {
			failed++
		} else {
			panic("assignment succeeded")
		}
		assign(cell, cell.value+1)
	}
	return cell.value + failed
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "dynamic_assignment_failures" {
		panic("usage: reference dynamic_assignment_failures count expected warmups samples")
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
