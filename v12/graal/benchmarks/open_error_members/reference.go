package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type ableError interface {
	Message() string
	Cause() ableError
}
type problem struct{ code int64 }

func (p *problem) Message() string  { return "payload" }
func (p *problem) Cause() ableError { return nil }

var retainedError ableError = &problem{code: 41}

func retained() (int64, ableError) { return 0, retainedError }
func step(count int64) int64 {
	_, failure := retained()
	if failure == nil {
		panic("expected error")
	}
	message, cause := failure.Message, failure.Cause
	var sum int64
	for i := int64(0); i < count; i++ {
		if message() == "payload" {
			sum++
		}
		if cause() == nil {
			sum++
		}
	}
	return sum
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "open_error_members" {
		panic("usage: reference open_error_members count expected warmups samples")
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
