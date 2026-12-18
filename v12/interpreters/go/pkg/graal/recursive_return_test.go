package graal

import (
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

func TestRecursiveReturnInference(t *testing.T) {
	entry, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "07_16_recursive_return_inference", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, "3628800\n120\ntrue\ntrue\ncaptured\n42\nvoid\nvoid\nnil\n7\n4\n3\n2\n1\n")
}

func TestRecursiveInferenceRollsBackAllDependentSignatures(t *testing.T) {
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte(`
fn grow(n:i32) {if n==0 {0} else {[bridge(n-1)]}}
fn bridge(n:i32) {grow(n)}
`))
	if err != nil {
		t.Fatal(err)
	}
	resetCompileState()
	fns := map[string]*fnSig{}
	for _, stmt := range module.Body {
		if fn, ok := stmt.(*ast.FunctionDefinition); ok {
			params := []valType{integerType(32, false)}
			fns[fn.ID.Name] = &fnSig{name: fn.ID.Name, jvm: fn.ID.Name, fn: fn, params: params, inferReturn: true, desc: methodDesc(params, valType{kind: kindVoid})}
		}
	}
	g := &gen{file: "rollback.able", fn: fns["grow"], fns: fns, structs: map[string]*structLayout{}, ifaces: map[string]*ifaceLayout{}, arrays: map[string]valType{}, specs: map[string]*fnSig{}, generics: map[string]*fnSig{}}
	for _, name := range []string{"grow", "bridge"} {
		if _, err := g.functionReturn(fns[name]); err == nil {
			t.Fatalf("%s reused an invalid recursive result", name)
		}
		for _, fn := range fns {
			if !fn.inferReturn || fn.inferring || fn.ret.kind != kindVoid || fn.desc != methodDesc(fn.params, valType{kind: kindVoid}) {
				t.Fatalf("failed inference left a cached signature for %s", fn.name)
			}
		}
	}
}

func TestDynamicRecursiveReturnRedefinition(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 pkg:=dyn.def_package("recursive.dynamic")!
 pkg.def("fn value(n:i64) {if n==0 {1_i64} else {value(n-1)+1_i64}}")!
 dynimport recursive.dynamic.{value}
 print(value(5_i64))
 pkg.def("fn value(n:i64) {if n==0 {2_i64} else {value(n-1)+2_i64}}")!
 print(value(5_i64))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_recursive.able", source)); got != "6\n12\n" {
		t.Fatalf("recursive dynamic redefinition: %q", got)
	}
}

func TestRecursiveQuicksortInference(t *testing.T) {
	entry, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "07_10_bytecode_quicksort_hotloop", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, "1061286\n")
}

// Spec 7.1.1: a cycle whose every path recurses returns void; a result that
// grows without bound has no type.
func TestRecursiveInferenceVoidsUnanchoredAndRejectsGrowingResults(t *testing.T) {
	for _, source := range []string{
		`fn cycle(n:i32) {cycle(n)};fn main() {cycle(1)}`,
		`fn a(n:i32) {if n>0 {b(n)} else {a(n+1)}};fn b(n:i32) {a(n-1)};fn main() {a(1)}`,
	} {
		if _, err := compileSource("recursive_void.able", []byte(source)); err != nil {
			t.Fatalf("every path recurses: want void, got %v", err)
		}
	}
	for _, source := range []string{
		`fn grow(n:i32) {if n==0 {0} else {[grow(n-1)]}};fn main() {grow(2)}`,
	} {
		if _, err := compileSource("recursive_rejection.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "recursive return inference") {
			t.Fatalf("unresolved recursion accepted or misdiagnosed: %v", err)
		}
	}
}

func TestRecursiveReturnInferenceThroughNestedCallback(t *testing.T) {
	source := `fn sum(n:i32){if n==0{0}else{call:=fn(value:i32){sum(value)};n+call(n-1)}};fn main(){print(sum(5))}`
	if got := runJar(t, graalJava(t), compileJar(t, "recursive_callback.able", source)); got != "15\n" {
		t.Fatalf("recursive callback: %q", got)
	}
}
