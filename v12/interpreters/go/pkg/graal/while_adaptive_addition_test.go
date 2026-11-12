package graal

import (
	"math/big"
	"math/bits"
	"testing"
)

func TestAdaptiveAdditionPrefixBudget(t *testing.T) {
	counts := []int64{1, 2, 3, 4, 5, 999999, 1000000, reductionIterations}
	for bit := uint(1); bit < 30; bit++ {
		counts = append(counts, (1<<bit)-1, 1<<bit, (1<<bit)+1)
	}
	minimum := new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 63))
	maximum := new(big.Int).Sub(new(big.Int).Neg(minimum), big.NewInt(1))
	for _, count := range counts {
		limit := int64(1) << (bits.LeadingZeros64(uint64(count-1)) - 2)
		if new(big.Int).Mul(big.NewInt(count), big.NewInt(limit)).Cmp(new(big.Int).Lsh(big.NewInt(1), 62)) > 0 {
			t.Fatalf("unsafe budget for count %d limit %d", count, limit)
		}
		for _, initial := range []int64{reductionInitialMin, 0, reductionInitialMax} {
			for _, term := range []int64{-limit, 0, limit} {
				for _, prefix := range []int64{0, 1, count / 2, count} {
					sum := new(big.Int).Add(big.NewInt(initial), new(big.Int).Mul(big.NewInt(prefix), big.NewInt(term)))
					if sum.Cmp(minimum) < 0 || sum.Cmp(maximum) > 0 {
						t.Fatalf("unsafe prefix %d + %d * %d", initial, prefix, term)
					}
				}
			}
		}
		for _, value := range []int64{-9223372036854775808, -limit - 1, -limit, -1, 0, 1, limit, limit + 1, 9223372036854775807} {
			inside := uint64(value+limit) <= uint64(limit)<<1
			if inside != (value >= -limit && value <= limit) {
				t.Fatalf("bad interval %d limit %d", value, limit)
			}
		}
	}
}

func TestAdaptiveAdditionPreservesBoundaryResultsAndFallback(t *testing.T) {
	useCanonicalOSLibrary(t)
	source := `import able.core.errors.{OverflowError}
fn reduce(start:i64,n:i64,initial:i64,term:i64)->i64 {
 i:=start;sum:=initial
 while i < n {sum=sum+term;i=i+1}
 sum
}
fn effects(term:i64)->i64 {
 i:i64:=0;sum:i64:=4611686018427387903
 while i < 2_i64 {print(i);sum=sum+term;print("stored");i=i+1}
 sum
}
fn rejected(n:i64,start:i64)->i64 {
 i:=start;sum:i64:=9223372036854775807
 while i < n {sum=sum+1_i64;break;i=i+1}
 sum
}
fn main(){
 print(reduce(0,2,4611686018427387903,2305843009213693952))
 print(reduce(0,2,-4611686018427387904,-2305843009213693952))
 print(reduce(4,6,0,2305843009213693952))
 print(reduce(0,1,0,-9223372036854775808))
 print(reduce(0,1,0,9223372036854775807))
 print(reduce(0,-1,7,9223372036854775807))
 print(reduce(0,-9223372036854775808,7,9223372036854775807))
 print(effects(2305843009213693953) rescue {case _:OverflowError=>99_i64})
 print(rejected(1073741825_i64,0) rescue {case _:OverflowError=>88_i64})
 print(rejected(0,-1) rescue {case _:OverflowError=>77_i64})
}`
	want := "9223372036854775807\n-9223372036854775808\n4611686018427387904\n-9223372036854775808\n9223372036854775807\n7\n7\n0\nstored\n1\n99\n88\n77\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("adaptive addition: %q, want %q", got, want)
	}
}
