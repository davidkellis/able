// Matched Go program for v12/examples/benchmarks/channel_rollup.
package main

import (
	"bufio"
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

func selected(word string) bool {
	size := len(word)
	return size >= 6 && size <= 10 && strings.Contains(word, "e") &&
		(strings.Contains(word, "r") || strings.Contains(word, "t"))
}

func score(word string) int64 {
	size := int64(len(word))
	bonus := int64(3)
	if strings.Contains(word, "a") {
		bonus = 13
	} else if strings.Contains(word, "i") {
		bonus = 7
	}
	return size*11 + bonus
}

func readLinesPrefix(path string, count int) []string {
	file, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer file.Close()
	lines := make([]string, 0, count)
	scanner := bufio.NewScanner(file)
	for len(lines) < count && scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func main() {
	path := "wordlist.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	words := readLinesPrefix(path, arg(2, 16384))
	source := make(chan string, 16384)
	scores := make(chan int64, 16384)
	go func() {
		for _, word := range words {
			source <- word
		}
		close(source)
	}()
	go func() {
		for word := range source {
			if selected(word) {
				scores <- score(word)
			}
		}
		close(scores)
	}()
	selectedCount := 0
	total := int64(0)
	for value := range scores {
		selectedCount++
		total += value
	}
	fmt.Printf("%d:%d:%d\n", len(words), selectedCount, total)
}
