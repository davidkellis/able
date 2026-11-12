package graal

import "testing"

func TestErrorPayloadKeepsNominalIdentityAndDeclaredFields(t *testing.T) {
	source := `extern java fn plain_host_failure()->i32 {throw host_error("message-only");}
struct Problem {code:i32,value:String}
impl Error for Problem {
 fn message(self:Self)->String {self.value}
 fn cause(self:Self)->?Error {nil}
}
fn fail(value:Problem)->i32 {raise value}
fn main() {
 original:=Problem {code:7,value:"payload"}
 do {fail(original)} rescue {case err=>{
  print(err.message());print(err.value)
  err.value match {case p:Problem=>{p.code=9;print(p.value)},case _=>print("wrong")}
  print(original.code)
 }}
 do {fail(original)} rescue {case concrete:Problem=>print(concrete.value)}
 do {plain_host_failure()} rescue {case err=>{print(err.value==nil);print(nil!=err.value);err.value match {case nil=>print("absent"),case _=>print("wrong")}}}
}`
	want := "payload\npayload\npayload\n9\npayload\ntrue\nfalse\nabsent\n"
	if got := runJar(t, graalJava(t), compileJar(t, "error_payload.able", source)); got != want {
		t.Fatalf("error payload: %q", got)
	}
}

func TestErrorPayloadUserNameDoesNotAcquireKernelIdentity(t *testing.T) {
	source := `import able.core.errors.{IndexError::CoreIndex}
struct IndexError {tag:String}
fn main() {
 local:=IndexError {tag:"user"};print(local.tag)
 values:Array i32:=[4]
 do {values[9]!} rescue {case error=>error.value match {
  case _:IndexError=>print("wrong"),
  case CoreIndex {index,length}=>print(index+length),
  case _=>print("missing")
 }}
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "user\n10\n" {
		t.Fatalf("nominal error identity: %q", got)
	}
}

func TestErrorPayloadStandardFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/11_03_rescue_rethrow_standard_errors/main.able", "inner division by zero\nouter division by zero\nouter type div\nensure div\ndiv result 0\nindex 99 2\nensure index\nidx result 99\n")
}

func TestErrorPayloadSharedIdentityFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/11_12_error_payload_identity/main.able", "payload\npayload\npayload\nfalse\n9\npayload\nhost missing\ntrue\ndivision\nindex 6 2\nfalse\ntrue\ntrue\n")
}
