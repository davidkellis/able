// Matched Go program for v12/examples/benchmarks/matrixmultiply.able.
package main

import (
	"fmt"
	"os"
	"strconv"
)

func buildMatrix(n int) [][]float64 {
	t := 1.0 / float64(n) / float64(n)
	m := make([][]float64, 0, n)
	for i := 0; i < n; i++ {
		row := make([]float64, 0, n)
		for j := 0; j < n; j++ {
			row = append(row, t*float64(i-j)*float64(i+j))
		}
		m = append(m, row)
	}
	return m
}

func matmul(a, b [][]float64) [][]float64 {
	n := len(a)
	c := make([][]float64, 0, n)
	for i := 0; i < n; i++ {
		ci := make([]float64, 0, n)
		for j := 0; j < n; j++ {
			ci = append(ci, b[j][i])
		}
		c = append(c, ci)
	}
	d := make([][]float64, 0, n)
	for i := 0; i < n; i++ {
		di := make([]float64, 0, n)
		ai := a[i]
		for j := 0; j < n; j++ {
			s := 0.0
			cj := c[j]
			for k := 0; k < n; k++ {
				s += ai[k] * cj[k]
			}
			di = append(di, s)
		}
		d = append(d, di)
	}
	return d
}

func main() {
	n := 1000
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil && v > 0 {
			n = v
		}
	}
	n = n / 2 * 2
	d := matmul(buildMatrix(n), buildMatrix(n))
	fmt.Println(strconv.FormatFloat(d[n/2][n/2], 'f', -1, 64))
}
