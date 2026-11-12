package graal

import "testing"

const ifLiteralContextSource = `fn choose(flag:bool)->i64 {
 value:=if flag {4_i64} else {0};value+1_i64
}
fn reversed(flag:bool)->u8 {value:=if flag {100} else {200_u8};value}
fn distinguish(flag:bool)->String {
 value:=if flag {4_i64} else {0_i32}
 value match {case _:i32=>"narrow",case _:i64=>"wide"}
}
fn multiple(flag:i32)->i64 {
 value:=if flag==0 {0} elsif flag==1 {5_i64} else {2};value+1_i64
}
fn main() {
 print(choose(true));print(choose(false));print(reversed(true));print(reversed(false))
 print(distinguish(true));print(distinguish(false));print(multiple(0));print(multiple(1));print(multiple(2))
}`

func TestConditionalIntegerLiteralsUseConcreteArmContext(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "if_literal_context.able", ifLiteralContextSource)); got != "5\n1\n100\n200\nwide\nnarrow\n1\n6\n3\n" {
		t.Fatalf("conditional integer context: %q", got)
	}
}

func TestConditionalIntegerContextRejectsOutOfRangeLiterals(t *testing.T) {
	if _, err := compileSource("invalid_if_literal_context.able", []byte(`fn main() {value:=if true {300} else {1_u8};print(value)}`)); err == nil {
		t.Fatal("out-of-range branch literal accepted")
	}
}
