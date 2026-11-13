// Matched Go program for v12/examples/benchmarks/word_frequency.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	path := "corpus.md"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	file, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<24)
	counts := make(map[string]int32, 1024)
	checksum := int64(0)
	lines := 0
	for scanner.Scan() {
		lines++
		for _, word := range strings.Split(scanner.Text(), " ") {
			if len(word) > 0 {
				next := counts[word] + 1
				counts[word] = next
				checksum += int64(next) * (int64(len(word)) + 17)
			}
		}
	}
	fmt.Printf("%d:%d\n", lines, checksum)
}
