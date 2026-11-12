package graal

import (
	"math/big"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

func TestWhileAdditionGuardProofBoundaries(t *testing.T) {
	for _, row := range []struct {
		name, condition, body string
		captured, global      string
		want                  bool
	}{
		{name: "forward", condition: "i < n", body: "sum=sum+term(i);i=i+1", want: true},
		{name: "reverse-condition", condition: "n > i", body: "sum=sum+term(i);i=i+1", want: true},
		{name: "literal", condition: "i < 7_i64", body: "sum=sum+i;i=i+1", want: true},
		{name: "break", condition: "i < n", body: "sum=sum+i;if i==2 {break};i=i+1", want: true},
		{name: "bound-write", condition: "i < n", body: "sum=sum+i;n=n+1;i=i+1"},
		{name: "counter-write", condition: "i < n", body: "sum=sum+i;i=7;i=i+1"},
		{name: "sum-write", condition: "i < n", body: "sum=sum+i;sum=0;i=i+1"},
		{name: "destructuring-write", condition: "i < n", body: "sum=sum+i;[sum,n]=[0,1];i=i+1"},
		{name: "term-write", condition: "i < n", body: "sum=sum+do{sum=0;1_i64};i=i+1"},
		{name: "continue", condition: "i < n", body: "sum=sum+i;if i==2 {continue};i=i+1"},
		{name: "nested-loop", condition: "i < n", body: "sum=sum+i;while false {print(i)};i=i+1"},
		{name: "nested-update", condition: "i < n", body: "if true {sum=sum+i};i=i+1"},
		{name: "step-two", condition: "i < n", body: "sum=sum+i;i=i+2"},
		{name: "nonstrict", condition: "i <= n", body: "sum=sum+i;i=i+1"},
		{name: "descending", condition: "i > n", body: "sum=sum+i;i=i-1"},
		{name: "closure", condition: "i < n", body: "f:=fn()->i64{sum};sum=sum+i;i=i+1"},
		{name: "captured-sum", condition: "i < n", body: "sum=sum+i;i=i+1", captured: "sum"},
		{name: "captured-counter", condition: "i < n", body: "sum=sum+i;i=i+1", captured: "i"},
		{name: "captured-bound", condition: "i < n", body: "sum=sum+i;i=i+1", captured: "n"},
		{name: "global-sum", condition: "i < n", body: "sum=sum+i;i=i+1", global: "sum"},
		{name: "global-bound", condition: "i < n", body: "sum=sum+i;i=i+1", global: "n"},
		{name: "global-counter", condition: "i < n", body: "sum=sum+i;i=i+1", global: "i"},
	} {
		t.Run(row.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte("fn main(){while " + row.condition + " {" + row.body + "}}"))
			if err != nil {
				t.Fatal(err)
			}
			var loop *ast.WhileLoop
			ast.Walk(module, func(node ast.Node) bool {
				if found, ok := node.(*ast.WhileLoop); ok && loop == nil {
					loop = found
				}
				return true
			})
			g := &gen{bindings: map[string]binding{"i": {slot: 0, typ: longType()}, "n": {slot: 2, typ: longType()}, "sum": {slot: 4, typ: longType()}},
				nextSlot: 6, whileAdditions: map[*ast.WhileLoop][]boundedAddition{}}
			if row.global != "" {
				g.bindings[row.global] = binding{slot: -1, typ: longType()}
			}
			g.scanWhileAdditions(loop)
			if row.captured != "" {
				g.boxed = map[int]int{g.bindings[row.captured].slot: 8}
			}
			_, _, plans := g.boundedAdditionPlans(loop)
			if (len(plans) != 0) != row.want {
				t.Fatalf("selected %d additions; want selected=%v", len(plans), row.want)
			}
		})
	}
}

func TestWhileAdditionGuardPrefixRange(t *testing.T) {
	minimum, maximum := new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 63)), new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 63), big.NewInt(1))
	for _, count := range []int64{0, 1, reductionIterations - 1, reductionIterations} {
		for _, initial := range []int64{reductionInitialMin, 0, reductionInitialMax} {
			for _, term := range []int64{reductionTermMin, 0, reductionTermMax} {
				sum := new(big.Int).Add(big.NewInt(initial), new(big.Int).Mul(big.NewInt(count), big.NewInt(term)))
				if sum.Cmp(minimum) < 0 || sum.Cmp(maximum) > 0 {
					t.Fatalf("unsafe prefix: %d + %d * %d = %s", initial, count, term, sum)
				}
			}
		}
	}
}

func TestWhileAdditionGuardsPreserveOverflowAndEffects(t *testing.T) {
	useCanonicalOSLibrary(t)
	source := `import able.core.errors.{OverflowError}
fn term(i:i64)->i64 {print(i);if i < 0 {0_i64} elsif i==0 {1_i64} else {9223372036854775807_i64}}
fn run(start:i64,n:i64,initial:i64)->i64 {
 i:=start;sum:=initial
 while i < n {sum=sum+term(i);print("stored");i=i+1}
 sum
}

fn lower()->i64 {i:i64:=0;sum:i64:=0;while i < 2_i64 {sum=sum+(-9223372036854775808_i64);i=i+1};sum}
fn boundary()->i64 {i:i64:=0;sum:i64:=-4611686018427387904_i64;while i < 2_i64 {sum=sum+(-4294967296_i64);i=i+1};sum}
fn underflow()->i64 {i:i64:=0;sum:i64:=-9223372036854775808_i64;while i < 1_i64 {sum=sum+(-1_i64);i=i+1};sum}
fn captured()->i64 {
 sum:i64:=0;i:i64:=0
 change:=fn(){sum=9223372036854775807_i64}
 while i < 1_i64 {change();sum=sum+1_i64;i=i+1}
 sum
}
fn fallback()->i64 {
 i:i64:=0;sum:i64:=0
 while i < 4_i64 {
  sum=sum+if i==0 {4294967296_i64} elsif i==1 {-4294967297_i64} else {1_i64}
  i=i+1
 }
 sum
}
fn main() {
 print(run(0,2,0) rescue {case _:OverflowError=>99_i64})
 print(run(0,1,9223372036854775807_i64) rescue {case _:OverflowError=>88_i64})
 print(run(-1,1,0))
 print(lower() rescue {case _:OverflowError=>77_i64})
 print(boundary())
 print(underflow() rescue {case _:OverflowError=>66_i64})
 print(captured() rescue {case _:OverflowError=>55_i64})
 print(fallback())
}`
	want := "0\nstored\n1\n99\n0\n88\n-1\nstored\n0\nstored\n1\n77\n-4611686027017322496\n66\n55\n1\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("guarded reductions: got %q, want %q", got, want)
	}
}

func TestWhileAdditionGuardsOperandPrefixesAndIndependentLoops(t *testing.T) {
	source := `fn valued(n:i64)->i64 {
 i:i64:=0;sum:i64:=0
 7_i64 + (do {while i < n {sum=sum+i;if i==2 {break sum};i=i+1}} match {case v:i64=>v,case _=>0_i64})
}
fn independent()->i64 {
 i:i64:=0;left:i64:=0;right:i64:=0
 while i < 3_i64 {left=left+i;right=right+(-i);i=i+1}
 i=0
 do {while i < 2_i64 {left=left+1_i64;right=right+9223372036854775807_i64;i=i+1}} rescue {case _:Error=>void}
 left
}
fn empty(n:i64,initial:i64)->i64 {
 i:i64:=0;sum:=initial
 while i < n {sum=sum+1_i64;i=i+1}
 sum
}
fn main() {
 print(valued(3));print(valued(0))
 print(independent())
 print(empty(-1,9223372036854775807_i64))
}`
	want := "10\n7\n5\n9223372036854775807\n"
	if got := runJar(t, graalJava(t), compileJar(t, "while_addition_prefixes.able", source)); got != want {
		t.Fatalf("guarded reduction scopes: got %q, want %q", got, want)
	}
}
