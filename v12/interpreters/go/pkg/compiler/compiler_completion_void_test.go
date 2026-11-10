package compiler

import "testing"

func TestCompilerArraySetReturnsVoidAndKeepsBoundsFailures(t *testing.T) {
	source := `fn update(values:Array i32,index:i32)->!void{
	 do { values.set(index,9)! } ensure {print("cleanup")}
 print("continued")
 void
}
fn main()->void{
 values:=[7]
 update(values,0) or{e=>raise e}
 update(values,99) or{print("propagated");void}
 values.set(0,11) or{raise "wrong handler"}
 values.set(99,7) or{print("bounds");void}
 values.set(99,7)
 print(values.get(0) or{0})
 print("returned failure ignored")
}`
	got := compileAndRunSourceWithOptions(t, "ablec-completion-void-", source, Options{PackageName: "main", EmitMain: true, RequireNoFallbacks: true})
	if got != "cleanup\ncontinued\ncleanup\npropagated\nbounds\n11\nreturned failure ignored\n" {
		t.Fatalf("completion output: %q", got)
	}
}

func TestCompilerCompletionPreservesReturnedErrorsAcrossRescue(t *testing.T) {
	source := `struct Problem{code:i32}
impl Error for Problem{fn message(self:Self)->String{"problem"};fn cause(self:Self)->?Error{nil}}
type Completion=!void
fn returned(problem:Problem)->Completion{problem}
fn propagated(problem:Problem)->!void{
 do {returned(problem)!} rescue {case _:Problem=>print("wrong rescue")}
 void
}
fn direct(problem:Problem)->!void{problem!;void}
fn main()->void{
 problem:=Problem{code:7}
 returned(problem) or{e=>print(e.message())}
 propagated(problem) or{e=>print(e.message())}
 direct(problem) or{e=>print(e.message())}
}`
	got := compileAndRunSourceWithOptions(t, "ablec-completion-error-", source, Options{PackageName: "main", EmitMain: true, RequireNoFallbacks: true})
	if got != "problem\nproblem\nproblem\n" {
		t.Fatalf("completion errors: %q", got)
	}
}

func TestCompilerCompletionLambdaReturnsToItsOwnCaller(t *testing.T) {
	source := `fn main()->void {
  values := [7]
  completion := fn(index:i32)->!void {values.set(index,9)!;print("lambda continued");void}
  completion(99) or{print("lambda failure");void}
  completion(0) or{raise "wrong handler"}
  print("caller continued")
 }`
	got := compileAndRunSourceWithOptions(t, "ablec-completion-lambda-", source, Options{PackageName: "main", EmitMain: true, RequireNoFallbacks: true})
	if got != "lambda failure\nlambda continued\ncaller continued\n" {
		t.Fatalf("lambda completion: %q", got)
	}
}
