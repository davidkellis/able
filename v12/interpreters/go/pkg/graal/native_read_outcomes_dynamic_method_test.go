package graal

import (
	"fmt"
	"testing"
)

func TestNativeReadOutcomeRuntimeMethodReceivers(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, body, main, want string }{
		{"text", `import able.text.string;fn width(n:i64)->i64 {values:=["abc","é"];values[n].len_bytes() as i64}`, `print(width(1_i64));print(do {width(9_i64);false} rescue {case _:Error=>true})`, "2\ntrue\n"},
		{"nominal", `struct Row {value:i64};methods Row {fn add(self:Self,n:i64)->i64 {self.value+n}};fn width(n:i64)->i64 {values:=[Row{value:7_i64}];values[n].add(2_i64)}`, `print(width(0_i64));print(do {width(9_i64);false} rescue {case _:Error=>true})`, "9\ntrue\n"},
		{"bound", `struct Row {value:i64};methods Row {fn add(self:Self,n:i64)->i64 {self.value+n}};fn width(n:i64)->i64 {values:=[Row{value:7_i64}];f:=values[n].add;values[0]=Row{value:90_i64};f(2_i64)}`, `print(width(0_i64));print(do {width(9_i64);false} rescue {case _:Error=>true})`, "9\ntrue\n"},
		{"result_method", `fn inspect(value:!i64)->i64 {value or {err=>42_i64}};fn width(n:i64)->i64 {values:=[7_i64];values[n].inspect()}`, `print(width(0_i64));print(width(9_i64))`, "7\n42\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := fmt.Sprintf(`fn main(){p:=dyn.def_package("outcome.runtime.methods.%s")!;p.def(%q)!;dynimport outcome.runtime.methods.%s.{width};%s}`, test.name, test.body, test.name, test.main)
			if got := runJar(t, graalJava(t), compileJar(t, "runtime_method_"+test.name+".able", source)); got != test.want {
				t.Fatalf("method %q, want %q", got, test.want)
			}
		})
	}
}
