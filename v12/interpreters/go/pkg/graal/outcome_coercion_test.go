package graal

import "testing"

const outcomeConversionSource = `struct Failure {message:String}
impl Error for Failure {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}
union Choice T = T | nil
union Attempt T = T | Error
union Report = String | bool | Error | nil | i64
fn choice<T>(value:?T)->Choice T {value}
fn attempt<T>(value:!T)->Attempt T {value}
fn optional<T>(value:Choice T)->?T {value}
fn result<T>(value:Attempt T)->!T {value}
fn nested(value:?(!i64))->Report {value}
fn commuted(value:!(?i64))->Report {value}
fn describe(value:Report)->String {
 value match {case nil=>"nil",case error:Error=>error.message(),case n:i64=>` + "`" + `${n}` + "`" + `,case flag:bool=>if flag {"true"} else {"false"},case text:String=>text}
}
fn prefixed(prefix:i128,value:?i64)->String {` + "`" + `${prefix}:${describe(value)}` + "`" + `}
fn main() {
 print(describe(choice<i64>(7_i64)));print(describe(choice<i64>(nil)))
 print(describe(attempt<i64>(8_i64)));print(describe(attempt<i64>(Failure {message:"failed"})))
 print(optional<bool>(choice<bool>(false)) or {true})
 print(result<bool>(attempt<bool>(false)) or {true})
 failure:=Failure {message:"original"};restored:=result<Failure>(attempt<Failure>(failure))
 restored match {case error:Failure=>{error.message="changed"},case _=>{}}
 print(failure.message)
 print(describe(nested(9_i64)));print(describe(nested(nil)));print(describe(nested(Failure {message:"nested"})))
 print(describe(commuted(10_i64)));print(describe(commuted(nil)));print(describe(commuted(Failure {message:"commuted"})))
 print(prefixed(18446744073709551616_i128,12_i64));print(prefixed(18446744073709551616_i128,nil))
 print(choice<u8>(255_u8) match {case n:u8=>n,case nil=>0_u8})
 print(choice<i128>(18446744073709551616_i128) match {case n:i128=>n,case nil=>0_i128})
 print(attempt<f64>(1.5_f64) match {case n:f64=>n,case _:Error=>0.0_f64})
}`

func TestShorthandAndExplicitUnionsPreserveOutcomeLeaves(t *testing.T) {
	want := "7\nnil\n8\nfailed\nfalse\nfalse\nchanged\n9\nnil\nnested\n10\nnil\ncommuted\n18446744073709551616:12\n18446744073709551616:nil\n255\n18446744073709551616\n1.5\n"
	if got := runJar(t, graalJava(t), compileJar(t, "outcome_conversion.able", outcomeConversionSource)); got != want {
		t.Fatalf("outcome conversion: %q, want %q", got, want)
	}
}

func TestOutcomeConversionsRejectDroppedAlternatives(t *testing.T) {
	for _, source := range []string{
		`union OnlyNumber = i64 | String;fn invalid(value:?i64)->OnlyNumber {value};fn main() {}`,
		`union OnlyNumber = i64 | String;fn invalid(value:!i64)->OnlyNumber {value};fn main() {}`,
		`union NoError = nil | i64;fn invalid(value:?(!i64))->NoError {value};fn main() {}`,
		`union NoNil = Error | i64;fn invalid(value:!(?i64))->NoNil {value};fn main() {}`,
		`union Narrow = nil | u8;fn invalid(value:?i64)->Narrow {value};fn main() {}`,
		`fn invalid(value:?String)->?i64 {value};fn main() {}`,
		`fn invalid(value:!String)->!i64 {value};fn main() {}`,
		`fn invalid(value:?i64)->!i64 {value};fn main() {}`,
		`fn invalid(value:!i64)->?i64 {value};fn main() {}`,
		`fn invalid()->!i64 {"not an error"};fn main() {}`,
		`struct Box {};fn invalid()->!i64 {Box {}};fn main() {}`,
	} {
		if _, err := compileSource("invalid_outcome_conversion.able", []byte(source)); err == nil {
			t.Fatalf("outcome conversion dropped an alternative: %s", source)
		}
	}
}
