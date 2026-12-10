// Random benchmark paired with main.able: the same xoshiro256** generator
// (splitmix64 seeding, rejection-sampled bounded draws, Fisher-Yates shuffle)
// written directly in Go, so outputs match exactly.
package main

import (
	"fmt"
	"math/bits"
	"os"
	"strconv"
)

type rng struct{ s0, s1, s2, s3 uint64 }

func splitmix(x uint64) uint64 {
	z := (x ^ (x >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

func seeded(seed int64) *rng {
	x := uint64(seed)
	var s [4]uint64
	for i := range s {
		x += 0x9E3779B97F4A7C15
		s[i] = splitmix(x)
	}
	return &rng{s[0], s[1], s[2], s[3]}
}

func (r *rng) nextU64() uint64 {
	result := bits.RotateLeft64(r.s1*5, 7) * 9
	t := r.s1 << 17
	r.s2 ^= r.s0
	r.s3 ^= r.s1
	r.s1 ^= r.s2
	r.s0 ^= r.s3
	r.s2 ^= t
	r.s3 = bits.RotateLeft64(r.s3, 45)
	return result
}

func (r *rng) below(bound uint64) uint64 {
	threshold := -bound % bound
	for {
		if d := r.nextU64(); d >= threshold {
			return d % bound
		}
	}
}

func (r *rng) intIn(lo, hi int64) int64 { return int64(uint64(lo) + r.below(uint64(hi)-uint64(lo))) }

func (r *rng) nextF64() float64 { return float64(r.nextU64()>>11) * (1.0 / 9007199254740992.0) }

func (r *rng) shuffle(values []int64) {
	for i := len(values) - 1; i > 0; i-- {
		p := int(r.below(uint64(i + 1)))
		values[i], values[p] = values[p], values[i]
	}
}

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

func main() {
	reps, draws := argOr(0, 1), argOr(1, 1000000)
	r := seeded(20261210)
	var bitsAcc uint64
	var ints int64
	floats := 0.0
	deck := make([]int64, 1000)
	for i := range deck {
		deck[i] = int64(i)
	}
	for rep := int64(0); rep < reps; rep++ {
		for i := int64(0); i < draws; i++ {
			bitsAcc ^= r.nextU64()
			ints += r.intIn(0, 1000)
			floats += r.nextF64()
		}
		for i := int64(0); i < draws/1000; i++ {
			r.shuffle(deck)
		}
	}
	fmt.Printf("%d %d %d %v\n", bitsAcc, ints, deck[0], floats > 0.0)
}
