// String operation benchmark matched to main.able: trim, split, to_upper,
// index_of (reported in runes) and number parsing over a generated text.
// Usage: main <op> <iterations> [lines].
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

func buildText(lines int) string {
	var b strings.Builder
	b.Grow(lines * 48)
	for i := 0; i < lines; i++ {
		fmt.Fprintf(&b, "  item%d,%d,%d.%d,  Wörd%d tail \n", i, (i*7919)%100000, i%1000, i%97, i%13)
	}
	return b.String()
}

func run(op string, lines []string, text string) int64 {
	var sum int64
	switch op {
	case "trim":
		for _, line := range lines {
			if strings.HasSuffix(strings.TrimSpace(line), "tail") {
				sum++
			}
		}
	case "split":
		for _, line := range lines {
			sum += int64(len(strings.Split(line, ",")))
		}
	case "upper":
		sum += int64(len(strings.ToUpper(text)))
	case "index":
		for _, line := range lines {
			if at := strings.Index(line, "Wörd"); at >= 0 {
				sum += int64(utf8.RuneCountInString(line[:at]))
			}
		}
	case "parse":
		for _, line := range lines {
			fields := strings.Split(line, ",")
			if v, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
				sum += v
			}
			if v, err := strconv.ParseFloat(fields[2], 64); err == nil {
				sum += int64(v * 100.0)
			}
		}
	}
	return sum
}

func main() {
	op, iterations, count := "trim", 1, 200000
	if len(os.Args) > 1 {
		op = os.Args[1]
	}
	if len(os.Args) > 2 {
		iterations, _ = strconv.Atoi(os.Args[2])
	}
	if len(os.Args) > 3 {
		count, _ = strconv.Atoi(os.Args[3])
	}
	text := buildText(count)
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	var total int64
	for i := 0; i < iterations; i++ {
		total += run(op, lines, text)
	}
	fmt.Printf("%s %d\n", op, total)
}
