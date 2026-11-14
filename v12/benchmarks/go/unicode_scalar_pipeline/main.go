// Matched Go program for v12/examples/benchmarks/unicode_scalar_pipeline.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// arg returns command-line argument i as an int, or fallback when it is absent.
func arg(i, fallback int) int {
	if len(os.Args) <= i {
		return fallback
	}
	n, err := strconv.Atoi(os.Args[i])
	if err != nil {
		os.Exit(2)
	}
	return n
}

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
	for round, rounds := 0, arg(1, 16); round < rounds; round++ {
		result = scalarChecksum(text)
	}
	fmt.Println(result)
	fmt.Println(len(text))
}
