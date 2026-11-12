package graal

import (
	"strconv"
	"strings"
	"testing"
)

func TestPairedReductionEffectsAndCheckedContinuation(t *testing.T) {
	useCanonicalOSLibrary(t)
	source := `import able.core.errors.{OverflowError}
fn term(i:i64)->i64 {print(i);if i==0_i64 {0_i64} elsif i==1_i64 {9223372036854775807_i64} elsif i==2_i64 {-1_i64} else {2_i64}}
fn run(start:i64,n:i64,initial:i64)->i64 {
 i:=start;sum:=initial
 while i < n {sum=sum+term(i);i=i+1_i64}
 sum
}
fn negative(i:i64)->i64 {print(i);-9223372036854775808_i64}
fn lower()->i64 {i:=0_i64;sum:=0_i64;while i < 2_i64 {sum=sum+negative(i);i=i+1_i64};sum}
fn main(){
 print(run(0_i64,3_i64,0_i64))
 print(run(0_i64,4_i64,0_i64) rescue {case _:OverflowError=>99_i64})
 print(run(0_i64,2_i64,9223372036854775807_i64) rescue {case _:OverflowError=>88_i64})
 print(run(2_i64,2_i64,7_i64))
 print(lower() rescue {case _:OverflowError=>77_i64})
 print(run(1_i64,3_i64,0_i64))
 print(run(-2_i64,0_i64,0_i64))
 print(run(-1_i64,0_i64,0_i64))
 print(run(0_i64,0_i64,7_i64))
 print(run(0_i64,1_i64,7_i64))
 print(run(0_i64,2_i64,0_i64))
}`
	want := "0\n1\n2\n9223372036854775806\n0\n1\n2\n3\n99\n0\n1\n88\n7\n0\n1\n77\n1\n2\n9223372036854775806\n-2\n-1\n4\n-1\n2\n7\n0\n7\n0\n1\n9223372036854775807\n"
	entry := writeReexportPackage(t, map[string]string{"main.able": source})
	runImplementationEntry(t, entry, want)
}

func TestPairedReductionKeepsMutableGlobalCallableAliases(t *testing.T) {
	source := `fn doubled<T>(marker:T,value:i64)->i64 {value.wrapping_add(value)}
fn unchanged<U>(marker:U,value:i64)->i64 {value}
active:=doubled
fn main(){active=unchanged;selected:=active;print(selected(true,3_i64));active=doubled;print(selected(true,4_i64))}`
	if got := runJar(t, graalJava(t), compileJar(t, "finite_global_alias.able", source)); got != "3\n4\n" {
		t.Fatalf("global callable alias: %q", got)
	}
}

func TestPairedReductionKeepsLargeMethodsCompilable(t *testing.T) {
	values := make([]string, 2000)
	for index := range values {
		values[index] = strconv.Itoa(index) + "_i64"
	}
	source := "fn ignore(values:Array i64)->i64 {1_i64}\nfn main(){i:=0_i64;sum:=0_i64\nwhile i < 1_i64 {sum=sum+ignore([" + strings.Join(values, ",") + "]);i=i+1_i64}\nprint(sum)}"
	if got := runJar(t, graalJava(t), compileJar(t, "large_reduction.able", source)); got != "1\n" {
		t.Fatalf("large reduction: %q", got)
	}
}
