package clr

import (
	"math"
	"math/big"
	"math/rand/v2"
	"testing"
)

// Every result of an exact operation that fits an i64 lies in the interval that
// is given for its operands, and so do the wrapping ones where they are said to
// fit.
func TestIntervalsHoldResults(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	edges := []int64{math.MinInt64, math.MinInt64 + 1, math.MinInt32, -97, -1, 0, 1, 2, 97, math.MaxInt32, math.MaxInt64 - 1, math.MaxInt64}
	number := func() int64 {
		if random.IntN(2) == 0 {
			return edges[random.IntN(len(edges))]
		}
		return int64(random.Uint64()) >> random.IntN(64)
	}
	interval := func() span {
		a, b := number(), number()
		return span{min(a, b), max(a, b)}
	}
	inside := func(s span) int64 {
		switch random.IntN(3) {
		case 0:
			return s.lo
		case 1:
			return s.hi
		}
		if width := uint64(s.hi) - uint64(s.lo); width != math.MaxUint64 {
			return int64(uint64(s.lo) + random.Uint64N(width+1))
		}
		return int64(random.Uint64())
	}
	exact := map[string]func(z, x, y *big.Int) *big.Int{"add": (*big.Int).Add, "sub": (*big.Int).Sub, "mul": (*big.Int).Mul}
	for range 300000 {
		a, b := interval(), interval()
		x, y := inside(a), inside(b)
		for i, name := range []string{"add", "sub", "mul"} {
			r := exact[name](new(big.Int), big.NewInt(x), big.NewInt(y))
			if s := exactSpan(name, a, b); r.IsInt64() && !s.has(span{r.Int64(), r.Int64()}) {
				t.Fatalf("%d %s %d = %v is outside %v, of %v and %v", x, name, y, r, s, a, b)
			}
			if s, fits := operate(byte(i), a, b, anyLong); fits && (!r.IsInt64() || !s.has(span{r.Int64(), r.Int64()})) {
				t.Fatalf("%d %s %d = %v is said to be in %v, of %v and %v", x, name, y, r, s, a, b)
			}
		}
		if y == 0 || x == math.MinInt64 && y == -1 {
			continue
		}
		for op, r := range map[byte]int64{3: x / y, 4: x % y, 9: x & y, 10: x | y, 11: x ^ y} {
			if s, fits := operate(op, a, b, anyLong); fits && !s.has(span{r, r}) {
				t.Fatalf("operation %d of %d and %d = %d is said to be in %v, of %v and %v", op, x, y, r, s, a, b)
			}
		}
	}
}
