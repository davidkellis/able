// Matched Go program for v12/examples/benchmarks/fasta_generation.
package main

import (
	"bufio"
	"os"
	"strconv"
)

const (
	n         = 100000
	im        = 139968
	ia        = 3877
	ic        = 29573
	lineWidth = 60
)

func appendRepeated(out, source []byte, count int32) []byte {
	linePos := int32(0)
	for idx := int32(0); idx < count; idx++ {
		out = append(out, source[idx%int32(len(source))])
		linePos++
		if linePos == lineWidth {
			out = append(out, '\n')
			linePos = 0
		}
	}
	if linePos > 0 {
		out = append(out, '\n')
	}
	return out
}

func nextSeed(seed int32) int32 { return (seed*ia + ic) % im }

func iubBase(v int32) byte {
	switch {
	case v < 37792:
		return 'a'
	case v < 54588:
		return 'c'
	case v < 71384:
		return 'g'
	case v < 109176:
		return 't'
	case v < 111975:
		return 'B'
	case v < 114774:
		return 'D'
	case v < 117574:
		return 'H'
	case v < 120373:
		return 'K'
	case v < 123172:
		return 'M'
	case v < 125972:
		return 'N'
	case v < 128771:
		return 'R'
	case v < 131570:
		return 'S'
	case v < 134370:
		return 'V'
	case v < 137169:
		return 'W'
	}
	return 'Y'
}

func homoSapiensBase(v int32) byte {
	switch {
	case v < 42404:
		return 'a'
	case v < 70117:
		return 'c'
	case v < 97767:
		return 'g'
	}
	return 't'
}

func appendRandom(out []byte, count, seed int32, iub bool) ([]byte, int32) {
	current, linePos := seed, int32(0)
	for idx := int32(0); idx < count; idx++ {
		current = nextSeed(current)
		if iub {
			out = append(out, iubBase(current))
		} else {
			out = append(out, homoSapiensBase(current))
		}
		linePos++
		if linePos == lineWidth {
			out = append(out, '\n')
			linePos = 0
		}
	}
	if linePos > 0 {
		out = append(out, '\n')
	}
	return out, current
}

// main writes the benchmark's fixed output. An optional count replaces n; the
// runner uses it to make large inputs for k_nucleotide and
// reverse_complement (the Able program takes no argument).
func main() {
	n := int32(n)
	if len(os.Args) > 1 {
		parsed, err := strconv.Atoi(os.Args[1])
		if err != nil {
			os.Exit(2)
		}
		n = int32(parsed)
	}
	out := make([]byte, 0, 10*n+20000)
	alu := []byte("GGCCGGGCGCGGTGGCTCACGCCTGTAATCCCAGCACTTTGGGAGGCCGAGGCGGGCGGATCACCTGAGGTCAGGAGTTCGAGACCAGCCTGGCCAACATGGTGAAACCCCGTCTCTACTAAAAATACAAAAATTAGCCGGGCGTGGTGGCGCGCGCCTGTAATCCCAGCTACTCGGGAGGCTGAGGCAGGAGAATCGCTTGAACCCGGGAGGCGGAGGTTGCAGTGAGCCGAGATCGCGCCACTGCACTCCAGCCTGGGCGACAGAGCGAGACTCCGTCTCAAAAA")
	out = append(out, ">ONE Homo sapiens alu\n"...)
	out = appendRepeated(out, alu, 2*n)
	out = append(out, ">TWO IUB ambiguity codes\n"...)
	out, seed := appendRandom(out, 3*n, 42, true)
	out = append(out, ">THREE Homo sapiens frequency\n"...)
	out, _ = appendRandom(out, 5*n, seed, false)
	w := bufio.NewWriter(os.Stdout)
	w.Write(out)
	w.Flush()
}
