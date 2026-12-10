// JSON encode/decode benchmark matching main.able: encoding/json Marshal of a
// map/slice tree and Unmarshal into interface{} values.
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

func record(i int64) any {
	return map[string]any{
		"active": i%3 == 0,
		"id":     i * 7919,
		"name":   fmt.Sprintf("user-%d \"quoted\"", i),
		"nested": map[string]any{"x": float64(i)*0.125 + 0.1, "y": -i},
		"score":  float64(i) / 7.0,
		"tags":   []any{"alpha", "beta", fmt.Sprintf("t%d", i%97)},
	}
}

func main() {
	const count = 80000
	items := make([]any, count)
	for i := int64(0); i < count; i++ {
		items[i] = record(i)
	}
	text, err := json.Marshal(items)
	if err != nil {
		panic(err)
	}
	fmt.Printf("bytes %d\n", len(text))
	var encodeTimes, decodeTimes []float64
	for round := 0; round < 12; round++ {
		started := time.Now()
		encoded, err := json.Marshal(items)
		if err != nil {
			panic(err)
		}
		encodeMs := float64(time.Since(started).Nanoseconds()) / 1e6
		started = time.Now()
		var decoded any
		if err := json.Unmarshal(encoded, &decoded); err != nil {
			panic(err)
		}
		decodeMs := float64(time.Since(started).Nanoseconds()) / 1e6
		if round >= 2 {
			encodeTimes = append(encodeTimes, encodeMs)
			decodeTimes = append(decodeTimes, decodeMs)
		}
	}
	sort.Float64s(encodeTimes)
	sort.Float64s(decodeTimes)
	middle := len(encodeTimes) / 2
	fmt.Printf("encode_ms best %.3f median %.3f\n", encodeTimes[0], encodeTimes[middle])
	fmt.Printf("decode_ms best %.3f median %.3f\n", decodeTimes[0], decodeTimes[middle])
}
