package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalRecursiveReturnInference(t *testing.T) {
	cases := []struct{ name, source, want string }{
		{"sum", `fn main(){fn sum(n:i32){if n==0{0}else{n+sum(n-1)}};print(sum(5))}`, "15\n"},
		{"mutual", `fn main(){fn even(n:i32){if n==0{true}else{odd(n-1)}};fn odd(n:i32){if n==0{false}else{even(n-1)}};print(even(8));print(odd(8))}`, "true\nfalse\n"},
		{"relay", `fn main(){fn relay(n:i32){anchor(n)};fn anchor(n:i32){if n==0{7}else{relay(n-1)}};print(relay(5))}`, "7\n"},
		{"capture", `fn main(){count:=0;fn sum(n:i32){count+=1;if n==0{0}else{n+sum(n-1)}};alias:=sum;print(alias(5));print(count)}`, "15\n6\n"},
		{"ufcs", `fn main(){fn sum(n:i32){if n==0{0}else{n+(n-1).sum()}};print(5.sum())}`, "15\n"},
		{"wide_result", `fn main(){fn sum(n:i32){if n==0{1.5_f64}else{sum(n-1)+1.0_f64}};print(sum(3))}`, "4.5\n"},
		{"nested_callback", `fn main(){fn sum(n:i32){if n==0{0}else{call:=fn(value:i32){sum(value)};n+call(n-1)}};print(sum(5))}`, "15\n"},
		{"escape", `fn factory<T>(seed:T)->i32->i32{count:=0;fn sum(n:i32){count+=1;if n==0{print(seed);count}else{sum(n-1)}};sum};fn main(){first:=factory("first");second:=factory(true);print(first(2));print(second(1));print(first(0))}`, "first\n3\ntrue\n2\nfirst\n4\n"},
		{"generic", `fn main(){fn repeat<T>(n:i32,value:T){if n==0{value}else{repeat(n-1,value)}};print(repeat(2,"done"));print(repeat(1,7))}`, "done\n7\n"},
		{"forward_capture", `fn main(){fn first(n:i32){second(n)};base:=6;middle:=base+1;fn second(n:i32){if n==0{middle}else{first(n-1)}};print(first(3))}`, "7\n"},
		{"void", `fn main(){fn visit(n:i32){if n==0{print("done")}else{visit(n-1)}};visit(3)}`, "done\n"},
		{"nil", `fn main(){fn visit(n:i32){if n==0{nil}else{visit(n-1)}};print(visit(3))}`, "nil\n"},
		{"option", `fn main(){fn visit(n:i32){if n==0{nil}else{if n==1{7}else{visit(n-1)}}};print(visit(3));print(visit(0))}`, "7\nnil\n"},
		{"nominal_forward_capture", `struct Box T{value:T};fn outer<T>(seed:T)->T{fn first(n:i32){second(n)};middle:=Box T{value:seed};fn second(n:i32){if n==0{middle.value}else{first(n-1)}};first(2)};fn main(){print(outer("text"));print(outer(true))}`, "text\ntrue\n"},
		{"loop", `fn exercise()->!void {
 callbacks:Array (i32->i32):=[]
 index:=0
 while index < 3 {
 value:=index
 fn read(n:i32){if n==0{value}else{value+=1;read(n-1)}}
 callbacks.push(read)
 index+=1
 }
 one:=callbacks[0]!;two:=callbacks[1]!
 print(one(2));print(two(2));print(one(1))
 do {}
 }
 fn main(){exercise()}`, "2\n3\n3\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, "local_recursive_"+tc.name+".able", tc.source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLocalRecursiveInferenceRollsBackDependentSignatures(t *testing.T) {
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte(`fn bad(n:i32){fn grow(value:i32){if value==0{0}else{[grow(value-1)]}};grow(n)}`))
	if err != nil {
		t.Fatal(err)
	}
	resetCompileState()
	if err := resolveModuleBindings("local_rollback.able", module); err != nil {
		t.Fatal(err)
	}
	definition := module.Body[0].(*ast.FunctionDefinition)
	params := []valType{integerType(32, false)}
	fn := &fnSig{name: "bad", jvm: "bad", fn: definition, params: params, inferReturn: true, desc: methodDesc(params, valType{})}
	g := &gen{file: "local_rollback.able", fn: fn, fns: map[string]*fnSig{"bad": fn}, structs: map[string]*structLayout{}, ifaces: map[string]*ifaceLayout{}, arrays: map[string]valType{}, specs: map[string]*fnSig{}, generics: map[string]*fnSig{}}
	for attempt := 0; attempt < 2; attempt++ {
		if _, err := g.functionReturn(fn); err == nil {
			t.Fatal("growing recursive return accepted")
		}
		if !fn.inferReturn || fn.inferring || fn.ret.kind != kindVoid || fn.desc != methodDesc(params, valType{}) {
			t.Fatal("outer signature survived failed inference")
		}
		if fn.localReturns == nil || len(fn.localReturns.declarations) != 1 {
			t.Fatal("local component was not registered")
		}
		for _, declaration := range fn.localReturns.declarations {
			sig := declaration.signature
			if sig == nil || !sig.inferReturn || sig.inferring || sig.ret.kind != kindVoid || sig.desc != methodDesc(params, valType{}) {
				t.Fatal("local signature survived failed inference")
			}
		}
	}
}

func TestLocalRecursiveReturnInferenceRejectsGrowingResults(t *testing.T) {
	// Every path recursing is void (spec 7.1.1).
	if _, err := compileSource("local_recursive_void.able", []byte(`fn main(){fn cycle(n:i32){cycle(n)};cycle(1)}`)); err != nil {
		t.Fatalf("local cycle: want void, got %v", err)
	}
	for _, source := range []string{
		`fn main(){fn grow(n:i32){if n==0{0}else{[grow(n-1)]}};grow(2)}`,
	} {
		if _, err := compileSource("local_recursive_invalid.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "recursive return inference") {
			t.Fatalf("unanchored recursive result: %v", err)
		}
	}
}

func TestLocalRecursiveResultsSharedFixture(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "09_15_local_recursive_results", "main.able")
	runImplementationEntry(t, entry, "15\ntrue\nfalse\n7\n4.5\n15\n7\nnil\nfirst\n3\ntrue\n2\nfirst\n4\n2\n3\n3\n")
}

func TestDynamicLocalRecursiveReturnRedefinition(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 pkg:=dyn.def_package("local_returns.dynamic")!
 pkg.def("fn step(n:i64)->i64 {fn sum(value:i64){if value==0_i64{0_i64}else{value.wrapping_add(sum(value.wrapping_sub(1_i64)))}};sum(n)}")!
 dynimport local_returns.dynamic.{step}
 print(step(5_i64))
 pkg.def("fn step(n:i64)->i64 {fn sum(value:i64){if value==0_i64{0_i64}else{value.wrapping_add(value).wrapping_add(sum(value.wrapping_sub(1_i64)))}};sum(n)}")!
 print(step(5_i64))
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_local_recursive.able", source)); got != "15\n30\n" {
		t.Fatalf("dynamic local recursion: %q", got)
	}
}
