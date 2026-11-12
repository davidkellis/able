package graal

import "testing"

func TestExplicitUnionAdmitsNestedOutcomeLeaves(t *testing.T) {
	source := `struct Failure {message:String}
impl Error for Failure {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}
fn read(which:i32)->Failure | ?Array u8 {
 which match {case 0=>nil,case 1=>[255_u8],case _=>Failure {message:"failed"}}
}
fn pass(value:Failure | nil | Array u8)->Failure | ?Array u8 {value}
fn describe(value:Failure | ?Array u8)->String {
 value match {case error:Failure=>error.message,case nil=>"end",case bytes:Array u8=>if bytes[0]==255_u8 {"bytes"} else {"bad"}}
}
fn main() {print(describe(read(0)));print(describe(read(1)));print(describe(read(2)));print(describe(pass(nil)));print(describe(pass([255_u8])))}
`
	if got := runJar(t, graalJava(t), compileJar(t, "nested_union_members.able", source)); got != "end\nbytes\nfailed\nend\nbytes\n" {
		t.Fatalf("nested outcome leaves: %q", got)
	}
}

func TestExplicitUnionOutcomeMembershipKeepsArrayInvariance(t *testing.T) {
	source := `struct Failure {}
fn invalid(value:Array i64)->Failure | ?Array u8 {value}
fn main() {}`
	if _, err := compileSource("nested_union_invariance.able", []byte(source)); err == nil {
		t.Fatal("nested shorthand admitted a different array element type")
	}
}
