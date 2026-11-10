package compiler

import "testing"

func TestCompilerOrHandlesReturnedValuesOnly(t *testing.T) {
	source := `struct Problem {code:i32}
impl Error for Problem {fn message(self:Self)->String{"problem"};fn cause(self:Self)->?Error{nil}}
fn raising(problem:Problem)->?i32 {raise problem}
fn returned(problem:Problem)->!i32 {problem}
fn main()->void {
  problem:=Problem{code:7}
  handlers:=0
  result:=do{raising(problem) or {handlers=handlers+1;9};1}rescue{case caught:Problem=>caught.code}
  print(result)
  print(handlers)
  value:=returned(problem) or {handlers=handlers+1;9}
  print(value)
  print(handlers)
  clean:=do{(raising(problem) ensure {print("cleanup")}) or {handlers=handlers+1;9};1}rescue{case caught:Problem=>caught.code}
  print(clean)
  print(handlers)
}`
	got := compileAndRunSourceWithOptions(t, "ablec-or-returned-only-", source, Options{
		PackageName: "main", EmitMain: true, RequireNoFallbacks: true,
	})
	if got != "7\n0\n9\n1\ncleanup\n7\n1\n" {
		t.Fatalf("unexpected native or behavior: %q", got)
	}
}
