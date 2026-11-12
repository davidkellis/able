package graal

import "testing"

const integerOutcomeContextSource = `union Reply T = Error|T
union Number = i32|i64
fn zero()->Reply i64 {return 0}
fn byte(flag:bool)->Reply u8 {if flag {return 255};1}
fn optional()->?u8 {return 7}
fn read(value:Reply i64)->i64 {value match {case n:i64=>n,case _:Error=>-1_i64}}
fn read_byte(value:Reply u8)->i32 {value match {case n:u8=>n as i32,case _:Error=>-1}}
fn consume(value:Reply u8)->void {print(read_byte(value))}
fn label(value:Number)->String {value match {case _:i32=>"i32",case _:i64=>"i64"}}
fn main() {print(read(zero()));print(read_byte(byte(true)));print(read_byte(byte(false)));print(optional());consume(42);print(label(0));print(label(0_i64))}`

func TestIntegerLiteralsUseUniqueOutcomeAndUnionContext(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "integer_outcome_context.able", integerOutcomeContextSource)); got != "0\n255\n1\n7\n42\ni32\ni64\n" {
		t.Fatalf("integer result contexts: %q", got)
	}
}

func TestIntegerContextKeepsExplicitAndAmbiguousTypes(t *testing.T) {
	for _, source := range []string{
		`union Reply T=Error|T;fn invalid()->Reply u8 {256};fn main() {}`,
		`union Reply T=Error|T;fn invalid()->Reply u8 {7_i64};fn main() {}`,
		`union Small=u8|u16;fn invalid()->Small {1};fn main() {}`,
	} {
		if _, err := compileSource("invalid_integer_context.able", []byte(source)); err == nil {
			t.Fatalf("invalid integer context accepted: %s", source)
		}
	}
}
