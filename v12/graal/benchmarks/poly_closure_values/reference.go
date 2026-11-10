package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

func step(n int64) int64 {
	delta := n % 17
	firstInt := func(value int64) int64 { delta++; return value }
	firstString := func(value string) string { delta++; return value }
	secondInt := func(value int64) int64 { delta += 2; return value }
	secondString := func(value string) string { delta += 2; return value }
	currentInt, currentString := firstInt, firstString
	if n%2 != 0 {
		currentInt, currentString = secondInt, secondString
	}
	a := currentInt(n)
	snapshot := currentInt
	currentInt, currentString = firstInt, firstString
	b := currentInt(n + 1)
	c := snapshot(n + 2)
	text := currentString("able")
	check := int64(0)
	if text == "able" {
		check = 1
	}
	return a + b + c + delta + check
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "poly_closure_values" {
		panic("usage: reference poly_closure_values count expected warmups samples")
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
		for value := int64(0); value < count; value++ {
			checksum += step(value)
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
