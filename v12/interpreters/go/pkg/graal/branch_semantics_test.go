package graal

import "testing"

func TestBranchAbsenceAndNumericIdentity(t *testing.T) {
	source := `
fn maybe(flag:bool)->?i32 { if flag { 3 } }
fn choose(flag:bool) { if flag { 1_i8 } else { 2_i64 } }
fn kind(value:i8|i64)->String { value match {case n:i8=>"i8",case n:i64=>"i64"} }
fn main() {
  print(maybe(false)); print(maybe(true))
  print(!if false { 7 })
  print(kind(choose(true))); print(kind(choose(false)))
  value := 1 match {case 1=>4_u8,case _=>9_i16}
  print(value match {case n:u8=>"u8",case n:i16=>"i16"})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "branch_semantics.able", source)); got != "nil\n3\ntrue\ni8\ni64\nu8\n" {
		t.Fatalf("branch semantics: %q", got)
	}
}
