package graal

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

func TestWhileStepProofBoundaries(t *testing.T) {
	for _, row := range []struct {
		name, condition, body, want string
		counter, bound              valType
		captured, global            bool
	}{
		{name: "ascending", condition: "i<n", body: "i=i+1", want: "+"},
		{name: "descending", condition: "n<i", body: "i=i-1", want: "-"},
		{name: "literal", condition: "i<9223372036854775807_i64", body: "i=i+1", want: "+"},
		{name: "mutable-bound", condition: "i<n", body: "n=0;i=i+1", want: "+"},
		{name: "unsigned-small-bound", condition: "i<n", body: "i=i+1", bound: integerType(32, true), want: "+"},
		{name: "unsigned-wide-bound", condition: "i<n", body: "i=i+1", bound: integerType(64, true)},
		{name: "out-of-range-bound", condition: "i<9223372036854775808_u64", body: "i=i+1"},
		{name: "wide-bound", condition: "i<n", body: "i=i+1", bound: integerType(128, false)},
		{name: "float-bound", condition: "i<1.0", body: "i=i+1"},
		{name: "compound-fallback", condition: "i<n", body: "i+=1"},
		{name: "nonstrict", condition: "i<=n", body: "i=i+1"},
		{name: "step-two", condition: "i<n", body: "i=i+2"},
		{name: "wrong-direction", condition: "i<n", body: "i=i-1"},
		{name: "other-write", condition: "i<n", body: "i=7;i=i+1"},
		{name: "nested-write", condition: "i<n", body: "if true {i=7};i=i+1"},
		{name: "destructure-write", condition: "i<n", body: "[i,n]=[7,8];i=i+1"},
		{name: "nested-update", condition: "i<n", body: "while i < n {i+=1}"},
		{name: "closure", condition: "i<n", body: "f:=fn()->i64{i};i=i+1"},
		{name: "capture", condition: "i<n", body: "i=i+1", captured: true},
		{name: "global", condition: "i<n", body: "i=i+1", global: true},
		{name: "narrow-counter", condition: "i<n", body: "i=i+1", counter: integerType(32, false)},
		{name: "i32", condition: "i<n", body: "i=i+1", counter: integerType(32, false), bound: integerType(32, false), want: "narrow+"},
		{name: "i32-literal", condition: "i<2147483647", body: "i=i+1", counter: integerType(32, false), want: "narrow+"},
		{name: "i32-large-literal", condition: "i<2147483648", body: "i=i+1", counter: integerType(32, false)},
		{name: "i32-down", condition: "n<i", body: "i=i-1", counter: integerType(32, false), bound: integerType(16, false), want: "narrow-"},
		{name: "i32-u32", condition: "i<n", body: "i=i+1", counter: integerType(32, false), bound: integerType(32, true)},
		{name: "i32-u16", condition: "i<n", body: "i=i+1", counter: integerType(32, false), bound: integerType(16, true), want: "narrow+"},
		{name: "u8-down", condition: "i>n", body: "i=i-1", counter: integerType(8, true), bound: integerType(8, true), want: "narrow-"},
		{name: "u8-i8", condition: "i>n", body: "i=i-1", counter: integerType(8, true), bound: integerType(8, false)},
		{name: "u64", condition: "i<n", body: "i=i+1", counter: integerType(64, true), bound: integerType(64, true)},
	} {
		t.Run(row.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte("fn main(){while " + strings.NewReplacer("<=", " <= ", "<", " < ", ">", " > ").Replace(row.condition) + " {" + row.body + "}}"))
			if err != nil {
				t.Fatal(err)
			}
			var loop *ast.WhileLoop
			ast.Walk(module, func(node ast.Node) bool {
				if value, ok := node.(*ast.WhileLoop); ok && loop == nil {
					loop = value
				}
				return true
			})
			counter, bound := row.counter, row.bound
			if counter.kind == kindVoid {
				counter = longType()
			}
			if bound.kind == kindVoid {
				bound = longType()
			}
			slot := 0
			if row.global {
				slot = -1
			}
			g := &gen{bindings: map[string]binding{"i": {slot: slot, typ: counter}, "n": {slot: 2, typ: bound}}}
			if row.captured {
				g.boxed = map[int]int{0: 4}
			}
			condition, ok := loop.Condition.(*ast.BinaryExpression)
			if !ok {
				t.Fatal("condition is not a comparison")
			}
			node, op := g.proveConditionStep(loop.Body, condition, condition.Operator)
			if row.want == "" && node != nil || row.want != "" && (node == nil || op != row.want) {
				t.Fatalf("proof=%T %s; want %q", node, op, row.want)
			}
		})
	}
}

func TestBoundedWhileStepsPreserveOverflow(t *testing.T) {
	source := `
fn up32(i:i32,n:i32)->i32 {loop {if i >= n {break};i=i+1};i}
fn down8(i:u8,n:u8)->u8 {while i > n {i=i-1};i}
fn below8(i:u8,n:i32)->u8 {while i > n {i=i-1};i}
fn wide32(i:i32,n:i64)->i32 {while i < n {i=i+1};i}
fn mutate32(i:i32,n:i32)->i32 {while i < n {i=2147483647;i=i+1};i}
fn up(i:i64,n:i64)->i64 {while i < n {i=i+1};i}
fn down(i:i64,n:i64)->i64 {while n < i {i=i-1};i}
fn compound(i:i64,n:i64)->i64 {while n > i {i+=1};i}
fn nonstrict(i:i64,n:i64)->i64 {while i <= n {i=i+1};i}
fn two(i:i64,n:i64)->i64 {while i < n {i=i+2};i}
fn wide(i:i64,n:u64)->i64 {while i < n {i+=1};i}
fn mutate(i:i64,n:i64)->i64 {while i < n {i=9223372036854775807_i64;i+=1};i}
fn captured(i:i64,n:i64)->i64 {
  change:=fn(){i=9223372036854775807_i64}
  while i < n {change();i=i+1};i
}
fn main(){
  print(up(9223372036854775806_i64,9223372036854775807_i64))
  print(down(-9223372036854775807_i64,-9223372036854775808_i64))
  print(compound(9223372036854775806_i64,9223372036854775807_i64))
  print(nonstrict(9223372036854775807_i64,9223372036854775807_i64) rescue {case OverflowError {}=>0_i64})
  print(two(9223372036854775806_i64,9223372036854775807_i64) rescue {case OverflowError {}=>0_i64})
  print(wide(9223372036854775807_i64,9223372036854775808_u64) rescue {case OverflowError {}=>0_i64})
  print(mutate(0,1) rescue {case OverflowError {}=>0_i64})
  print(captured(0,1) rescue {case OverflowError {}=>0_i64})
  print(up32(2147483640,2147483647))
  print(down8(9_u8,0_u8))
  print(below8(9_u8,-1) rescue {case OverflowError {}=>77_u8})
  print(wide32(2147483640,2147483648_i64) rescue {case OverflowError {}=>0})
  print(mutate32(0,1) rescue {case OverflowError {}=>0})
}`
	java := graalJava(t)
	jar := compileJar(t, "while_step_boundaries.able", source)
	want := "9223372036854775807\n-9223372036854775808\n9223372036854775807\n0\n0\n0\n0\n0\n2147483647\n0\n77\n0\n0\n"
	if got := runJar(t, java, jar); got != want {
		t.Fatalf("bounded step results %q, want %q", got, want)
	}
	dump, err := exec.Command(filepath.Join(filepath.Dir(java), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil {
		t.Fatalf("javap: %v", err)
	}
	// Direct and expanded compound unit steps use the same strict-bound
	// proof. The five unproven updates must retain their runtime checks.
	if strings.Count(string(dump), "java/lang/Math.addExact") != 5 || !strings.Contains(string(dump), "ladd") || !strings.Contains(string(dump), "lsub") {
		t.Fatalf("loop proof boundary: exact=%d ladd=%d lsub=%d", strings.Count(string(dump), "java/lang/Math.addExact"), strings.Count(string(dump), "ladd"), strings.Count(string(dump), "lsub"))
	}
}

// A jar keeps the check in loops that the JIT writes out completely.
func TestStepProofLeavesShortLoopsToTheJIT(t *testing.T) {
	compile := func(bound string) string {
		jar := compileJar(t, "short_loop.able", "fn count(n:i32)->i32 {i:=0;loop {if i >= "+bound+" {break};i=i+1};i+n-n}\nfn main(){print(count(700))}")
		dump, err := exec.Command(filepath.Join(filepath.Dir(graalJava(t)), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
		if err != nil {
			t.Fatalf("javap: %v", err)
		}
		return string(dump)
	}
	short, long, variable := compile("9"), compile("601"), compile("n")
	checks := func(dump string) int { return strings.Count(dump, "Numerics.add:(JJIZ)J") }
	if checks(short) != checks(long)+1 || checks(long) != checks(variable) {
		t.Fatalf("checked additions: bound 9: %d, 601: %d, variable: %d", checks(short), checks(long), checks(variable))
	}
}
