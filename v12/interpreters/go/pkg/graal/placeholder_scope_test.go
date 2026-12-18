package graal

import (
	"fmt"
	"testing"
)

func TestDeclaredPlaceholderBoundaries(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	const prefix = `fn use(f:i32->i32,v:i32)->i32 {f(v)};
fn outer(f:i32->i32)->i32 {f(7_i32)};
fn show(v:i32)->i32 {v};`
	for _, row := range []struct{ name, body, want string }{
		{"direct", `print(use((@+1_i32),7_i32))`, "8\n"},
		{"nested", `print(show(use((@+1_i32),7_i32)))`, "8\n"},
		{"value", `call:=use;print(call((@+1_i32),7_i32))`, "8\n"},
		{"union", `fn apply(f:(i8|i64)->(i8|i64),v:i8|i64)->i8|i64 {f(v)};print(apply((@+1_i8),7_i8));print(apply((@+1_i8),9_i64))`, "8\n10\n"},
		{"union_cast", `fn apply(f:(i32|i64)->i64,v:i32|i64)->i64 {f(v)};print(apply(((@ as i64)+1_i64),7_i32));print(apply(((@ as i64)+1_i64),9_i64))`, "8\n10\n"},
		{"inner_parameter", `print(outer(use((@1+1_i32),@1)))`, "8\n"},
		{"inner_arity", `fn two(f:(i32,i32)->i32,v:i32)->i32 {f(v,2_i32)};print(outer(two((@1+@2),@1)))`, "9\n"},
		{"capture", `n:=3_i32;f:=use((@1+n),@1);n=5_i32;print(f(7_i32))`, "12\n"},
		{"nested_result", `fn make(f:i32->i32)->i32->i32 {f};print(make((@+1_i32))(7_i32))`, "8\n"},
		{"nested_truth", `f:=@ || use((@1+1_i32),0_i32);print(f(false));print(f(true))`, "1\ntrue\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", row.name, dynamic), func(t *testing.T) {
				body := prefix + "fn run(){" + row.body + ";return}"
				source := body + "\nfn main(){run()}"
				if dynamic {
					source = fmt.Sprintf(`fn main(){p:=dyn.def_package("placeholder.scope")!;p.def(%q)!;dynimport placeholder.scope.{run};run()}`, body)
				}
				if got := runJar(t, graalJava(t), compileJar(t, "placeholder_scope.able", source)); got != row.want {
					t.Fatalf("got %q, want %q", got, row.want)
				}
			})
		}
	}
}

// Without the source checker the lowering still bounds the lambda at the
// smallest enclosing call (spec 7.6.3): in run(`<${f(@)}>`) f(@) is the
// lambda, so run gets a String and the program does not compile.
func TestPlaceholderInInterpolationBelongsToItsCall(t *testing.T) {
	source := "fn f(x: i32) -> String { `f(${x})` }\n" +
		"fn run(h: i32 -> String) -> String { h(3) }\n" +
		"fn main() { print(run(`<${f(@)}>`)) }\n"
	if _, err := compileEntrySource(t, source); err == nil {
		t.Fatal("run(`<${f(@)}>`) compiled; f(@) should be the lambda and run should reject a String")
	}
}
