// Matched Go program for v12/examples/benchmarks/k_nucleotide.
package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strings"
)

type countEntry struct {
	key   uint64
	count int32
}

func nucleotideCode(b byte) uint64 {
	if b == 'A' || b == 'a' {
		return 0
	}
	if b == 'C' || b == 'c' {
		return 1
	}
	if b == 'G' || b == 'g' {
		return 2
	}
	return 3
}

func codeByte(code uint64) byte {
	if code == 0 {
		return 'A'
	}
	if code == 1 {
		return 'C'
	}
	if code == 2 {
		return 'G'
	}
	return 'T'
}

func readTargetSequence(path string) []byte {
	file, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer file.Close()
	var lines []string
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<24)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	var bytes []byte
	inTarget := false
	for _, line := range lines {
		if strings.HasPrefix(line, ">THREE") {
			inTarget = true
			continue
		}
		if inTarget {
			if strings.HasPrefix(line, ">") {
				break
			}
			bytes = append(bytes, line...)
		}
	}
	return bytes
}

func encodeWindow(bytes []byte, start, k int32) uint64 {
	value := uint64(0)
	for i := int32(0); i < k; i++ {
		value = (value << 2) | nucleotideCode(bytes[start+i])
	}
	return value
}

func windowMask(k int32) uint64 {
	mask := uint64(0)
	for i := int32(0); i < k; i++ {
		mask = (mask << 2) | 3
	}
	return mask
}

func countWindows(bytes []byte, k int32) map[uint64]int32 {
	counts := make(map[uint64]int32, 1024)
	total := int32(len(bytes))
	if total < k {
		return counts
	}
	key := encodeWindow(bytes, 0, k)
	counts[key]++
	mask := windowMask(k)
	for i := k; i < total; i++ {
		key = ((key << 2) & mask) | nucleotideCode(bytes[i])
		counts[key]++
	}
	return counts
}

func decodeKey(key uint64, k int32) string {
	bytes := make([]byte, k)
	for i := k - 1; i >= 0; i-- {
		bytes[i] = codeByte(key & 3)
		key >>= 2
	}
	return string(bytes)
}

func entryBefore(left, right countEntry) bool {
	if left.count > right.count {
		return true
	}
	if left.count < right.count {
		return false
	}
	return left.key < right.key
}

func sortedEntries(counts map[uint64]int32) []countEntry {
	entries := make([]countEntry, 0, len(counts))
	for key, count := range counts {
		entries = append(entries, countEntry{key, count})
	}
	for i := 1; i < len(entries); i++ {
		current := entries[i]
		j := i
		for j > 0 {
			prev := entries[j-1]
			if entryBefore(prev, current) {
				break
			}
			entries[j] = prev
			j--
		}
		entries[j] = current
	}
	return entries
}

func formatPercent(count, total int32) string {
	scaled := int32(math.Round(float64(count) * 100000.0 / float64(total)))
	return fmt.Sprintf("%d.%03d", scaled/1000, scaled%1000)
}

func printFrequencyTable(w *bufio.Writer, bytes []byte, k int32) {
	entries := sortedEntries(countWindows(bytes, k))
	total := int32(len(bytes)) - k + 1
	for _, entry := range entries {
		fmt.Fprintf(w, "%s %s\n", decodeKey(entry.key, k), formatPercent(entry.count, total))
	}
}

func targetCount(bytes []byte, target string) int32 {
	targetBytes := []byte(target)
	total := int32(len(bytes))
	k := int32(len(targetBytes))
	if total < k {
		return 0
	}
	targetKey := encodeWindow(targetBytes, 0, k)
	key := encodeWindow(bytes, 0, k)
	matches := int32(0)
	if key == targetKey {
		matches = 1
	}
	mask := windowMask(k)
	for i := k; i < total; i++ {
		key = ((key << 2) & mask) | nucleotideCode(bytes[i])
		if key == targetKey {
			matches++
		}
	}
	return matches
}

func main() {
	path := "knucleotide-input.fasta"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	bytes := readTargetSequence(path)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	printFrequencyTable(w, bytes, 1)
	fmt.Fprintln(w)
	printFrequencyTable(w, bytes, 2)
	fmt.Fprintln(w)
	for _, target := range []string{"GGT", "GGTA", "GGTATT", "GGTATTTTAATT", "GGTATTTTAATTTATAGT"} {
		fmt.Fprintf(w, "%d %s\n", targetCount(bytes, target), target)
	}
}
