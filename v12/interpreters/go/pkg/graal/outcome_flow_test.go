package graal

import "testing"

const compositeOutcomeSource = `struct Failure {message:String}
impl Error for Failure {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}
union Report = nil | Error | i32 | String
fn nullable(value:?(!i32))->Report {100 + value!}
fn commuted(value:!(?i32))->Report {100 + value!}
fn direct(value:Report)->Report {value!}
fn describe(value:Report)->String {
 value match {case nil=>"nil",case error:Error=>error.message(),case number:i32=>` + "`" + `${number}` + "`" + `,case text:String=>text}
}
fn mixed(value:?i32) {value or {"fallback"}}
fn early(value:Report)->String {value or {error=>return "early"};"end"}
fn handler(value:Report)->String {(value or {error=>print("handler");"handled"}) match {case n:i32=>"number",case text:String=>text}}
fn wide(value:!i128)->i128 {10_i128 + (value or {20_i128})}
fn main() {
 print(describe(nullable(7)));print(describe(nullable(nil)));print(describe(nullable(Failure {message:"optional-error"})))
 print(describe(commuted(8)));print(describe(commuted(nil)));print(describe(commuted(Failure {message:"result-error"})))
 print(describe(direct(9)));print(describe(direct(nil)));print(describe(direct(Failure {message:"direct-error"})))
 print(mixed(3));print(mixed(nil));print(early(1));print(early(nil));print(handler(5));print(handler(Failure {message:"bad"}))
 print(wide(18446744073709551616_i128));print(wide(Failure {message:"wide-error"}))
}`

func TestCompositeOutcomePropagationAndHandlers(t *testing.T) {
	want := "107\nnil\noptional-error\n108\nnil\nresult-error\n9\nnil\ndirect-error\n3\nfallback\nend\nearly\nnumber\nhandler\nhandled\n18446744073709551626\n30\n"
	if got := runJar(t, graalJava(t), compileJar(t, "composite_outcomes.able", compositeOutcomeSource)); got != want {
		t.Fatalf("composite outcomes: %q, want %q", got, want)
	}
}

// A typed pattern tests for the type itself (spec 5.2.7); what it does not take
// is left for the next clause.
func TestNumericPatternsTestAndPreserveResiduals(t *testing.T) {
	source := `union Number = i32 | i64 | bool
fn read(value:Number)->i64 {value match {case n:i64=>n,case n:i32=>n as i64,case flag=>if flag {1_i64} else {0_i64}}}
fn float(value:?f32)->f64 {value match {case n:f32=>n as f64,case nil=>0.0_f64}}
fn main() {print(read(7_i32));print(read(8_i64));print(read(false));print(float(1.5_f32));print(float(nil))}`
	if got := runJar(t, graalJava(t), compileJar(t, "numeric_pattern_widen.able", source)); got != "7\n8\n0\n1.5\n0.0\n" {
		t.Fatalf("numeric patterns: %q", got)
	}
}

func TestNumericPatternsTakeTheirTypeOnly(t *testing.T) {
	source := `fn main() {
 n:=7_i64;print(n match {case _:i32=>"narrow",case _:i64=>"i64"})
 f:=1.5_f64;print(f match {case _:f32=>"narrow",case _:f64=>"f64"})
 n32:=7_i32;print(n32 match {case _:u64=>"unsigned",case _:i64=>"wide",case _:i32=>"i32"})
 print(7_i32 as u64)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "numeric_pattern_narrow.able", source)); got != "i64\nf64\ni32\n7\n" {
		t.Fatalf("numeric guards and explicit cast: %q", got)
	}
}
