package graal

import (
	"fmt"
	"strings"
	"testing"
)

func TestDynamicIndexedCallableValues(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	tests := []struct{ name, body, main, want string }{
		{"direct", `fn event()->i64 {print("argument");7_i64};fn run(n:i64)->i64 {f:=fn(value:i64)->i64 {value+1_i64};values:=[f];values[n](event())}`, `print(run(0_i64));print(do {run(99_i64);false} rescue {case _:Error=>true})`, "argument\n8\nargument\ntrue\n"},
		{"stored", `fn event()->i64 {print("argument");7_i64};fn run(n:i64)->i64 {values:=[fn(x:i64)->i64{x+1_i64}];selected:=values[n];selected(event())}`, `print(run(0_i64));print(do {run(99_i64);false} rescue {case _:Error=>true})`, "argument\n8\nargument\ntrue\n"},
		{"partial", `fn event(n:i64)->i64 {print(n);n};fn run(n:i64)->i64 {values:=[fn(a:i64,b:i64)->i64{a+b}];selected:=values[n](event(3_i64));values[0]=fn(a:i64,b:i64)->i64{99_i64};selected(event(5_i64))}`, `print(run(0_i64));print(do {run(99_i64);false} rescue {case _:Error=>true})`, "3\n5\n8\n3\ntrue\n"},
		{"generic", `fn event()->i64 {print("argument");7_i64};fn run(n:i64)->i64 {values:=[fn<T>(x:T)->T{x}];values[n](event())}`, `print(run(0_i64));print(do {run(99_i64);false} rescue {case _:Error=>true})`, "argument\n7\nargument\ntrue\n"},
		{"generic_partial", `fn event(n:i64)->i64 {print(n);n};fn run(n:i64)->i64 {values:=[fn<T>(a:T,b:T)->T{a}];selected:=values[n](event(3_i64));selected(event(5_i64))}`, `print(run(0_i64));print(do {run(99_i64);false} rescue {case _:Error=>true})`, "3\n5\n3\n3\ntrue\n"},
		{"apply", `interface Apply A R for Self {fn apply(self:Self,value:A)->R};struct Scale {factor:i64};impl Apply i64 i64 for Scale {fn apply(self:Self,value:i64)->i64 {self.factor*value}};fn event()->i64 {print("argument");3_i64};fn run(n:i64)->i64 {values:=[Scale{factor:4_i64}];values[n](event())}`, `print(run(0_i64));print(do {run(99_i64);false} rescue {case _:Error=>true})`, "argument\n12\nargument\ntrue\n"},
		{"snapshot", `fn change(values:Array(i64->i64))->i64 {print("argument");values[0]=fn(value:i64)->i64{99_i64};7_i64};fn run(n:i64)->i64 {values:=[fn(value:i64)->i64{value+1_i64}];values[n](change(values))}`, `print(run(0_i64));print(do {run(99_i64);false} rescue {case _:Error=>true})`, "argument\n8\nargument\ntrue\n"},
		{"prefix", `fn event()->f64 {print("argument");1.5};fn run(n:i64)->f64 {values:=[fn(value:f64)->f64{value+0.25}];100.0+values[n](event())}`, `print(run(0_i64));print(do {run(99_i64);false} rescue {case _:Error=>true})`, "argument\n101.75\nargument\ntrue\n"},
		{"argument_raise", `struct Stop{};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn event()->i64 {print("argument");raise Stop{}};fn run(n:i64)->bool {values:=[fn(value:i64)->i64{value}];do {values[n](event());false} rescue {case _:Stop=>true,case _:Error=>false}}`, `print(run(99_i64))`, "argument\ntrue\n"},
	}
	for _, test := range tests {
		for _, reader := range []string{"index", "get"} {
			name, body := reader+"_"+test.name, test.body
			if reader == "get" {
				body = "import able.collections.array.*\n" + strings.ReplaceAll(body, "values[n]", "values.get(n)")
			}
			t.Run(name, func(t *testing.T) {
				source := fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.calls.%s")!;p.def(%q)!;dynimport checked.calls.%s.{run};%s}`, name, body, name, test.main)
				if got := runJar(t, graalJava(t), compileJar(t, "indexed_callable_"+test.name+".able", source)); got != test.want {
					t.Fatalf("output %q, want %q", got, test.want)
				}
			})
		}
	}
}

func TestStaticIndexedCallableStillRequiresHandling(t *testing.T) {
	for _, callee := range []string{"values[0]", "values.get(0)"} {
		source := fmt.Sprintf(`fn main(){values:=[fn(x:i64)->i64{x}];print(%s(7_i64))}`, callee)
		if _, err := compileSource("static_unhandled_callable.able", []byte(source)); err == nil {
			t.Fatal("static call accepted an unhandled indexed Result")
		}
	}
}

func TestComputedCallableTailsKeepTheirValues(t *testing.T) {
	source := `fn make()->(i64->i64) {fn(x:i64)->i64{x+1_i64}}
fn call(x:i64)->i64 {make()(x)}
fn block(x:i64)->i64 {value:=do {make()(x)};value}
fn indexed(x:i64)->i64 {values:=[make()];(values[0] or {err=>raise err})(x)}
fn main(){print(call(7_i64));print(block(9_i64));print(indexed(11_i64))}`
	if got := runJar(t, graalJava(t), compileJar(t, "computed_callable_tails.able", source)); got != "8\n10\n12\n" {
		t.Fatalf("computed callable tails %q", got)
	}
}
