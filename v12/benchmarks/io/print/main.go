// Prints count values per round through a buffered stdout, matched to
// main.able: floats in Able's Display format, i64s or strings.
// usage: main <float|format|int|string> [count] [rounds]
package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"time"
)

var out = bufio.NewWriter(os.Stdout)

// appendFloatDisplay is Able's float Display rule (spec §14.1.7) for f64.
func appendFloatDisplay(dst []byte, value float64) []byte {
	switch {
	case math.IsNaN(value):
		return append(dst, "NaN"...)
	case math.IsInf(value, 1):
		return append(dst, "inf"...)
	case math.IsInf(value, -1):
		return append(dst, "-inf"...)
	}
	abs := math.Abs(value)
	if abs == 0 || (abs >= 1e-4 && abs < 1e16) {
		start := len(dst)
		dst = strconv.AppendFloat(dst, value, 'f', -1, 64)
		for _, c := range dst[start:] {
			if c == '.' {
				return dst
			}
		}
		return append(dst, '.', '0')
	}
	start := len(dst)
	dst = strconv.AppendFloat(dst, value, 'e', -1, 64)
	mark := start
	for dst[mark] != 'e' {
		mark++
	}
	o, in := mark+1, mark+1
	if dst[in] == '-' {
		o++
	}
	in++
	for in < len(dst)-1 && dst[in] == '0' {
		in++
	}
	n := copy(dst[o:], dst[in:])
	return dst[:o+n]
}

func printFloats(count int) {
	scales := [4]float64{1.37, 1.37e-7, 1.37e12, 3.7e20}
	var buf []byte
	for i := 0; i < count; i++ {
		buf = appendFloatDisplay(buf[:0], (float64(i)+0.5)*scales[i%4])
		buf = append(buf, '\n')
		out.Write(buf)
	}
}

func formatFloats(count int) {
	scales := [4]float64{1.37, 1.37e-7, 1.37e12, 3.7e20}
	var buf []byte
	total := 0
	for i := 0; i < count; i++ {
		buf = appendFloatDisplay(buf[:0], (float64(i)+0.5)*scales[i%4])
		total += len(buf)
	}
	fmt.Fprintln(out, total)
}

func printInts(count int) {
	var buf []byte
	for i := 0; i < count; i++ {
		buf = strconv.AppendInt(buf[:0], int64(i)*7919, 10)
		buf = append(buf, '\n')
		out.Write(buf)
	}
}

func printStrings(count int) {
	words := []string{"alpha", "beta", "gamma", "delta epsilon", "zeta", "eta theta iota", "kappa", "lambda mu"}
	for i := 0; i < count; i++ {
		out.WriteString(words[i%8])
		out.WriteByte('\n')
	}
}

func main() {
	kind, count, rounds := "float", 1000000, 1
	if len(os.Args) > 1 {
		kind = os.Args[1]
	}
	if len(os.Args) > 2 {
		count, _ = strconv.Atoi(os.Args[2])
	}
	if len(os.Args) > 3 {
		rounds, _ = strconv.Atoi(os.Args[3])
	}
	for round := 0; round < rounds; round++ {
		start := time.Now()
		switch kind {
		case "int":
			printInts(count)
		case "format":
			formatFloats(count)
		case "string":
			printStrings(count)
		default:
			printFloats(count)
		}
		// Output written before a stderr line is flushed, as Able's is.
		out.Flush()
		fmt.Fprintf(os.Stderr, "round %d us %d\n", round, time.Since(start).Microseconds())
	}
}
