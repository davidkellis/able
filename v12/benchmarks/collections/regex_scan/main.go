// Regex scan benchmark paired with main.able: count `\d+` and `\b\w+\b`
// matches over the same generated text with Go's regexp.
package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func argOr(index int, fallback int64) int64 {
	if index+1 >= len(os.Args) {
		return fallback
	}
	v, err := strconv.ParseInt(os.Args[index+1], 10, 64)
	if err != nil {
		return fallback
	}
	return v
}

func generate(tokens int64) string {
	words := []string{"alpha", "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta"}
	var out strings.Builder
	state := int64(12345)
	for i := int64(0); i < tokens; i++ {
		state = (state*1103515245 + 12345) % 2147483648
		if state%4 == 0 {
			out.WriteString(strconv.FormatInt(state%100000, 10))
		} else {
			out.WriteString(words[state%8])
		}
		if state%7 == 0 {
			out.WriteString(", ")
		} else {
			out.WriteString(" ")
		}
	}
	return out.String()
}

func main() {
	reps := argOr(0, 1)
	text := generate(argOr(1, 20000))
	digits := regexp.MustCompile(`\d+`)
	words := regexp.MustCompile(`\b\w+\b`)
	total := int64(0)
	for r := int64(0); r < reps; r++ {
		total += int64(len(digits.FindAllStringIndex(text, -1)))
		total += int64(len(words.FindAllStringIndex(text, -1)))
	}
	fmt.Printf("%d %d\n", len(text), total)
}
