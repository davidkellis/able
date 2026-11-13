// pidigits: the spigot algorithm on math/big, matching
// examples/benchmarks/pidigits/pidigits.able step for step.
package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
)

func requestedDigits() int {
	if len(os.Args) > 1 {
		count := 0
		for _, c := range []byte(os.Args[1]) {
			if c < '0' || c > '9' {
				break
			}
			count = count*10 + int(c-'0')
		}
		if count > 0 {
			return count
		}
	}
	return 10000
}

func nextTerm(k int64, accum, denom, numer, tmp *big.Int) int64 {
	for {
		k++
		y2 := big.NewInt(k*2 + 1)
		tmp.Lsh(numer, 1)
		accum.Add(accum, tmp)
		accum.Mul(accum, y2)
		denom.Mul(denom, y2)
		numer.Mul(numer, big.NewInt(k))
		if accum.Cmp(numer) > 0 {
			return k
		}
	}
}

func main() {
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	target := requestedDigits()
	tmp1, tmp2, rem := new(big.Int), new(big.Int), new(big.Int)
	accum, denom, numer := big.NewInt(0), big.NewInt(1), big.NewInt(1)
	three, ten := big.NewInt(3), big.NewInt(10)
	line := make([]byte, 0, 10)
	produced := 0
	k := int64(0)
	for produced < target {
		var digit int64
		for {
			k = nextTerm(k, accum, denom, numer, tmp1)
			tmp1.Mul(three, numer)
			tmp2.Add(tmp1, accum)
			tmp1.QuoRem(tmp2, denom, rem)
			d3 := tmp1.Int64()
			tmp2.Add(tmp2, numer)
			tmp1.QuoRem(tmp2, denom, rem)
			if d4 := tmp1.Int64(); d3 == d4 {
				digit = d3
				break
			}
		}
		produced++
		line = append(line, byte('0'+digit))
		if len(line) == 10 {
			fmt.Fprintf(out, "%s\t:%d\n", line, produced)
			line = line[:0]
		}
		tmp1.SetInt64(digit)
		tmp1.Mul(denom, tmp1)
		accum.Sub(accum, tmp1)
		accum.Mul(accum, ten)
		numer.Mul(numer, ten)
	}
	if len(line) > 0 {
		fmt.Fprintf(out, "%-10s\t:%d\n", line, produced)
	}
}
