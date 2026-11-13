// Matched Go program for v12/examples/benchmarks/reverse_complement.
package main

import (
	"fmt"
	"os"
)

func buildComplementTable() []byte {
	table := make([]byte, 256)
	for i := range table {
		table[i] = byte(i)
	}
	pairs := "ATCGGCTAUAMKRYWWSSYRKMVBHDDHBVNN"
	for i := 0; i < len(pairs); i += 2 {
		table[pairs[i]] = pairs[i+1]
		table[pairs[i]+32] = pairs[i+1] + 32
	}
	return table
}

func appendWrappedReverseComplement(sequence, table, out []byte) []byte {
	lineWidth := 0
	for idx := len(sequence) - 1; idx >= 0; idx-- {
		out = append(out, table[sequence[idx]])
		lineWidth++
		if lineWidth == 60 {
			out = append(out, '\n')
			lineWidth = 0
		}
	}
	if lineWidth > 0 {
		out = append(out, '\n')
	}
	return out
}

func reverseComplementFasta(data []byte) []byte {
	table := buildComplementTable()
	out := make([]byte, 0, len(data)+128)
	sequence := make([]byte, 0, 4096)
	inRecord := false
	for idx := 0; idx < len(data); {
		b := data[idx]
		if b == '>' {
			if inRecord {
				out = appendWrappedReverseComplement(sequence, table, out)
				sequence = sequence[:0]
			}
			inRecord = true
			for idx < len(data) {
				header := data[idx]
				out = append(out, header)
				idx++
				if header == '\n' {
					break
				}
			}
			continue
		}
		if b != '\n' && b != '\r' {
			sequence = append(sequence, b)
		}
		idx++
	}
	if inRecord {
		out = appendWrappedReverseComplement(sequence, table, out)
	}
	return out
}

func main() {
	path := "reverse-complement-input.fasta"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Stdout.Write(reverseComplementFasta(data))
}
