package graal

import (
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

func TestOpenWhileStepProofBoundaries(t *testing.T) {
	for _, row := range []struct {
		name, condition, body string
		want, capturedBound   bool
	}{
		{"up", "i < n", "i=i+1_i64", true, false},
		{"down", "n < i", "i=i-1_i64", true, false},
		{"reversed", "n > i", "i=i+1_i64", true, false},
		{"mutable", "i < n", "n=other;i+=1_i64", false, false},
		{"destructure", "i < n", "[n,x]=other;i+=1_i64", false, false},
		{"closure", "i < n", "f:=fn(){n=other};i+=1_i64", false, false},
		{"captured", "i < n", "i+=1_i64", false, true},
		{"nonstrict", "i <= n", "i+=1_i64", false, false},
		{"larger", "i < n", "i+=2_i64", false, false},
		{"counter-write", "i < n", "i=7_i64;i+=1_i64", false, false},
		{"counter-capture", "i < n", "f:=fn(){i=7_i64};i+=1_i64", false, false},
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
			ast.Walk(module, func(n ast.Node) bool {
				if v, ok := n.(*ast.WhileLoop); ok && loop == nil {
					loop = v
				}
				return true
			})
			g := &gen{bindings: map[string]binding{"i": {slot: 0, typ: longType()}, "n": {slot: 2, typ: fieldValueType()}}}
			if row.capturedBound {
				g.boxed = map[int]int{2: 4}
			}
			g.enterOpenWhileStep(loop)
			if got := len(g.openIntegerSteps) == 1; got != row.want {
				t.Fatalf("guarded step=%v, want %v", got, row.want)
			}
		})
	}
}

func TestOpenWhileStepsPreserveBoundsAndOverflow(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main()->void {
 p:=dyn.def_package("open.bounds") or{e=>raise e}
 p.def("fn bound()->i64 {9223372036854775807_i64}") or{e=>raise e}
 dynimport open.bounds.{bound}
 n:=bound();i:=9223372036854775806_i64
 while i < n {i+=1_i64};print(i)
 p.def("fn bound()->i64 {-9223372036854775808_i64}") or{e=>raise e}
 n=bound();i=-9223372036854775807_i64
 while n < i {i-=1_i64};print(i)
 p.def("fn bound()->u64 {9223372036854775808_u64}") or{e=>raise e}
 n=bound();i=9223372036854775807_i64
 do {while i < n {i+=1_i64};print("unexpected")} rescue {case _:Error=>print("wide overflow")}
 print(i)
 p.def("fn bound()->f64 {1e20}") or{e=>raise e}
 n=bound();i=9223372036854775807_i64
 do {while i < n {i+=1_i64};print("unexpected")} rescue {case _:Error=>print("float overflow")}
 p.def("fn bound()->i128 {-9223372036854775809_i128}") or{e=>raise e}
 n=bound();i=-9223372036854775808_i64
 do {while n < i {i-=1_i64};print("unexpected")} rescue {case _:Error=>print("negative overflow")}
 p.def("fn bound()->u64 {9223372036854775808_u64};fn small()->i64 {0_i64}") or{e=>raise e}
 dynimport open.bounds.{small}
 n=bound();i=9223372036854775807_i64
 do {while i < n {n=small();i+=1_i64};print("unexpected")} rescue {case _:Error=>print("mutable overflow")}
 p.def("fn bound()->i64 {(spawn {5_i64}).value()!!}") or{e=>raise e}
 n=bound();i=4_i64
 while i < n {i+=1_i64};print(i)
 p.def("fn bound()->i64 {(spawn {raise \"original\"}).value()!!}") or{e=>raise e}
 i=0_i64
 do {n=bound();while i < n {print("unexpected");i+=1_i64}} rescue {case e:Error=>print(e.message())}
}`
	want := "9223372036854775807\n-9223372036854775808\nwide overflow\n9223372036854775807\nfloat overflow\nnegative overflow\nmutable overflow\n5\noriginal\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_while_steps.able", source)); got != want {
		t.Fatalf("open steps: %q, want %q", got, want)
	}
}
