package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"time"
)

func contextIdentity[T any](value T) T { return value }

func contextBias() (float32, bool) { return float32(16777217), true }

func floatLiteralContext(n int64) int64 {
	base := contextIdentity(float32(16777217))
	zero := math.Float32frombits(0x80000000)
	offset := float32(n % 1024)
	bias, present := contextBias()
	if !present {
		bias = 0
	}
	result := base + offset + bias - float32(16777216) + zero
	return int64(result)*(2*(n%8)+1) + n
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "float_literal_context" {
		panic("usage: reference float_literal_context count expected warmups samples")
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
	// The whole measured suite runs in one spawned task in both runtimes.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for sample := -warmups; sample < samples; sample++ {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			checksum := int64(0)
			for value := int64(0); value < count; value++ {
				checksum += floatLiteralContext(value)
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
