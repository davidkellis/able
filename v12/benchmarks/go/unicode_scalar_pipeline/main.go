// Matched Go program for v12/examples/benchmarks/unicode_scalar_pipeline.
package main

import (
	"fmt"
	"strings"
)

func buildText(repetitions int) string {
	var builder strings.Builder
	builder.Grow(repetitions * 48)
	for i := 0; i < repetitions; i++ {
		builder.WriteString("Able café Καλημέρα 日本語 😀 K\n")
	}
	return builder.String()
}

func scalarChecksum(text string) string {
	count, checksum := int64(0), int64(0)
	for _, r := range text {
		if rune(int32(r)) != r {
			return "roundtrip-error"
		}
		weight := count%97 + 1
		checksum = (checksum + int64(r)*weight) % 1_000_000_007
		count++
	}
	return fmt.Sprintf("%d:%d", count, checksum)
}

func main() {
	text := buildText(4096)
	result := ""
	for round := 0; round < 16; round++ {
		result = scalarChecksum(text)
	}
	fmt.Println(result)
	fmt.Println(len(text))
}
