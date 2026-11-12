package graal

import "testing"

const truthyOptionFlowSource = `fn direct(value:?i32)->i32 {if value {value+1} else {0}}
fn reversed(value:?i32)->i32 {if !value {0} else {value+2}}
fn selected(value:?i32)->i32 {if !value {0} elsif value < 0 {-1} else {value+3}}
fn mutate(value:?i32)->i32 {if value {value=nil;value or {7}} else {0}}
fn main() {
 print(direct(0));print(direct(nil));print(reversed(1));print(reversed(nil))
 print(selected(1));print(selected(-1));print(selected(nil));print(mutate(1))
 count:=0
 iter:=Iterator i32 {gen=>value:?i32:=4;if value {gen.yield(value)}}
 for value in iter {count=count+value};print(count)
}`

func TestTruthyOptionGuardsNarrowStablePayloads(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "truthy_option_flow.able", truthyOptionFlowSource)); got != "1\n0\n3\n0\n4\n-1\n0\n7\n4\n" {
		t.Fatalf("truthy option flow: %q", got)
	}
}

func TestTruthyOptionGuardsDoNotNarrowFalseOrWrittenPaths(t *testing.T) {
	for _, source := range []string{
		`fn invalid(value:?i32)->i32 {if value {0} else {value+1}};fn main() {}`,
		`fn invalid(value:?i32)->i32 {if value {value=nil;value+1} else {0}};fn main() {}`,
	} {
		if _, err := compileSource("invalid_truthy_option.able", []byte(source)); err == nil {
			t.Fatalf("unsafe truthy refinement: %s", source)
		}
	}
}
