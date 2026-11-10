package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

type ratio struct{ num, den int64 }

func normalizeRatio(num, den int64) ratio {
	if den == 0 {
		panic("division by zero")
	}
	if den < 0 {
		num, den = -num, -den
	}
	a, b := num, den
	if a < 0 {
		a = -a
	}
	for b != 0 {
		a, b = b, a%b
	}
	if a == 0 {
		a = 1
	}
	return ratio{num / a, den / a}
}

func euclidean(value, divisor int64) int64 {
	result := value % divisor
	if result < 0 {
		result += divisor
	}
	return result
}

func step(n int64) int64 {
	// Modulo bounds every input: intermediate numerators stay <= 2706 and
	// denominators <= 105, so int64 arithmetic is exact throughout this kernel.
	left := normalizeRatio(euclidean(n, 127)+1, 3)
	right := normalizeRatio(euclidean(n, 89)+1, 5)
	sum := normalizeRatio(left.num*right.den+right.num*left.den, left.den*right.den)
	factor := normalizeRatio(3, 7)
	result := normalizeRatio(sum.num*factor.num, sum.den*factor.den)
	return result.num + result.den
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 || os.Args[1] != "canonical_ratio" {
		panic("usage: reference canonical_ratio count expected warmups samples")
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
			for n := int64(0); n < count; n++ {
				checksum += step(n)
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
