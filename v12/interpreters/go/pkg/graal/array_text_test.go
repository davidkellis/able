package graal

import (
	"path/filepath"
	"testing"
)

func TestRecursiveArrayFormattingCarriers(t *testing.T) {
	source := `fn main(){
 empty:Array i64:=[];print(empty)
 print([1_i64,-2_i64,3_i64]);print([255_u8,128_u8])
 print([[1_i64],[2_i64,3_i64]])
 maybe:Array ?i64:=[nil,7_i64];print(maybe)
 print([true,false]);print(["a","two"]);print(['a','😀'])
 print([1.5_f32,2.25_f32]);print([1.5_f64,2.25_f64])
 print([18446744073709551615_u64,0_u64])
 print([340282366920938463463374607431768211455_u128,0_u128])
 units:Array void:=[void,void];print(units)
 print([fn(n:i64)->i64{n}])
 items:Array (Array i64):=[[7_i64]];print(items[0]);print("prefix " + ` + "`" + `${items[0]}` + "`" + ` + " suffix")
}`
	want := "[]\n[1, -2, 3]\n[255, 128]\n[[1], [2, 3]]\n[nil, 7]\n[true, false]\n[a, two]\n[a, 😀]\n[1.5, 2.25]\n[1.5, 2.25]\n[18446744073709551615, 0]\n[340282366920938463463374607431768211455, 0]\n[void, void]\n[<function>]\n[7]\nprefix [7] suffix\n"
	if got := runJar(t, graalJava(t), compileJar(t, "array_text_carriers.able", source)); got != want {
		t.Fatalf("array text: got %q, want %q", got, want)
	}
}

func TestArrayFormattingDisplayAndRaisedErrors(t *testing.T) {
	source := `interface Display {fn to_string(self:Self)->String}
struct Counter {value:i64}
struct Item {value:i64}
impl Display for Item {fn to_string(self:Self)->String {"item"}}
struct FormattingError;
impl Error for FormattingError {fn message(self:Self)->String {"format failed"} fn cause(self:Self)->?Error {nil}}
struct Bad;
impl Display for Bad {fn to_string(self:Self)->String {raise FormattingError{}}}
fn values(counter:Counter)->Array Item {counter.value+=1_i64;[Item{value:7_i64},Item{value:9_i64}]}
fn main(){
 counter:=Counter{value:0_i64};print(values(counter));print(counter.value)
 do {print([Bad{}])} rescue {case err:Error=>print(err.message())}
 print("after")
}`
	if got := runJar(t, graalJava(t), compileJar(t, "array_text_effects.able", source)); got != "[item, item]\n1\nformat failed\nafter\n" {
		t.Fatalf("array Display/effects: %q", got)
	}
}

func TestArrayFormattingSingleCarrier(t *testing.T) {
	source := `fn main()->void {
 task:=spawn {print([[7_i64,9_i64],[11_i64]])}
 task.value() or {err=>raise err}
 print("after")
}`
	jar := compileJar(t, "array_text_task.able", source)
	runSingleCarrierJar(t, "array_text", jar, "[[7, 9], [11]]\nafter\n")
}

func TestRecursiveArrayFormattingSharedStrict(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "06_14_recursive_array_formatting", "main.able")
	jar := filepath.Join(t.TempDir(), "array_text.jar")
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
		t.Fatalf("strict recursive Array formatting rejected: %d", code)
	}
	want := "[]\n[1, -2, 3]\n[255, 128]\n[[1], [2, 3]]\n[nil, 7]\n[true, false]\n[a, two]\n[a, 😀]\n[1.5, 2.25]\n[18446744073709551615, 0]\n[340282366920938463463374607431768211455, 0]\n[7]\nprefix [7] suffix\n"
	runSingleCarrierJar(t, "shared_array_text", jar, want)
}
