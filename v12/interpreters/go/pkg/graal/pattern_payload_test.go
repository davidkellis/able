package graal

import (
	"strings"
	"testing"
)

func TestPatternResidualsAndConcreteErrorPayloads(t *testing.T) {
	source := `type Maybe T = T | nil
fn recover<T>(value:Maybe T,fallback:T)->T {value match {case nil=>fallback,case found=>found}}
struct First {code:i32}
struct Second {code:i32}
struct Third {code:i32}
impl Error for First {fn message(self:Self)->String {"first"};fn cause(self:Self)->?Error {nil}}
impl Error for Second {fn message(self:Self)->String {"second"};fn cause(self:Self)->?Error {nil}}
impl Error for Third {fn message(self:Self)->String {"third"};fn cause(self:Self)->?Error {nil}}
union Attempt = Error | i32
fn read(value:Attempt)->String {
 value match {case first:First=>"typed",case Second {code}=>"struct",case remaining:Error=>remaining.message(),case _:i32=>"number"}
}
fn read_result(value:!String)->String {value match {case text:String=>text,case error=>error.message()}}
fn empty()->?i32 {print("left");nil}
fn right_nil()->nil {print("right");nil}
fn main() {
 print(recover("text","fallback"));print(recover(nil,"fallback"))
 print(read(First {code:1}));print(read(Second {code:2}));print(read(Third {code:3}));print(read(7))
 print(read_result(First {code:1}));print(empty()==right_nil());print(nil!=nil)
 optional:?i32:=3;print(nil!=optional)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "pattern_residual_payloads.able", source)); got != "text\nfallback\ntyped\nstruct\nthird\nnumber\nfirst\nleft\nright\ntrue\nfalse\ntrue\n" {
		t.Fatalf("residuals/payloads: %q", got)
	}
}

func TestCallablePoolPreservesReservedIntegerMethods(t *testing.T) {
	for declared, want := range map[string]string{
		"methods i8 {fn wrapping_add(self:Self,rhs:Self)->Self {0_i8}}": "-128\n",
		"fn wrapping_add(left:i8,right:i8)->i8 {1_i8}":                  "-128\n1\n",
	} {
		source := declared + "\nfn main() {value:=127_i8;print(value.wrapping_add(1_i8))"
		if strings.HasPrefix(declared, "fn") {
			source += ";print(wrapping_add(value,1_i8))"
		}
		if got := runJar(t, graalJava(t), compileJar(t, "reserved_integer_callable.able", source+"}")); got != want {
			t.Fatalf("reserved integer intrinsic: %q", got)
		}
	}
}
