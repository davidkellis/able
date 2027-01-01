package clr

import (
	"math"
	"math/bits"
	"math/rand/v2"
	"testing"
)

// A reciprocal divides every number up to the most exactly: tried where it goes
// wrong first, around the multiples of the divisor, and at random.
func TestReciprocals(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	number := func() int64 { return random.Int64() >> random.IntN(63) }
	found := 0
	for i := range 40000 {
		d, most := number(), number()
		if i%4 == 0 {
			most = math.MaxInt64
		}
		r, ok := reciprocalOf(most, d)
		if !ok {
			continue
		}
		found++
		try := func(n int64) {
			if n < 0 || n > most {
				return
			}
			q := uint64(n) * r.factor
			if r.high {
				q, _ = bits.Mul64(uint64(n), r.factor)
			}
			if got := int64(q >> r.shift); got != n/d {
				t.Fatalf("%d / %d = %d, not %d (most %d, %+v)", n, d, n/d, got, most, r)
			}
		}
		for _, n := range []int64{0, 1, d - 1, d, most, most - 1, most / d * d, most/d*d - 1, number(), number() % d * (most / d)} {
			try(n)
			try(n/d*d - 1)
			try(n / d * d)
		}
	}
	if found < 30000 {
		t.Errorf("only %d reciprocals", found)
	}
	if r, ok := reciprocalOf(2147483646*48271, 2147483647); !ok || !r.high {
		t.Errorf("no reciprocal for a random number: %+v", r)
	}
	if r, ok := reciprocalOf(139967*3877+29573, 139968); !ok || r.high {
		t.Errorf("more than one short product for a small one: %+v", r)
	}
}
