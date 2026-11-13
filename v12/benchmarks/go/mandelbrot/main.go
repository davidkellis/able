// Matched Go program for v12/examples/benchmarks/mandelbrot.
package main

import (
	"bufio"
	"os"
)

const (
	size     = 800
	rowBytes = 100
	maxIter  = 50
)

func pixelByte(xByte, y int32) uint8 {
	ci := (2.0*float64(y))/float64(size) - 1.0
	var b uint8
	for bit := int32(0); bit < 8; bit++ {
		x := xByte + bit
		cr := (2.0*float64(x))/float64(size) - 1.5
		zr, zi := 0.0, 0.0
		escaped := false
		for iter := 0; iter < maxIter; iter++ {
			zr2, zi2 := zr*zr, zi*zi
			if zr2+zi2 > 4.0 {
				escaped = true
				break
			}
			zi = 2.0*zr*zi + ci
			zr = zr2 - zi2 + cr
		}
		if !escaped {
			b |= uint8(1 << (7 - bit))
		}
	}
	return b
}

func main() {
	header := []byte("P4\n800 800\n")
	out := make([]byte, 0, len(header)+size*rowBytes)
	out = append(out, header...)
	for y := int32(0); y < size; y++ {
		for xByte := int32(0); xByte < size; xByte += 8 {
			out = append(out, pixelByte(xByte, y))
		}
	}
	w := bufio.NewWriter(os.Stdout)
	w.Write(out)
	w.Flush()
}
