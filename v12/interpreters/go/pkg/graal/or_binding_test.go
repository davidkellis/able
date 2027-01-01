package graal

import "testing"

const conditionalCaptureSource = `struct Problem {message:String}
impl Error for Problem {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}
fn choose(value:?(!i32))->()->String {
 error:="outer"
 callback:()->String:=fn()->String {"initial"}
 value or {error=>callback=fn()->String {error match {case nil=>"nil",case problem:Error=>problem.message()}};0}
 error="changed"
 callback
}
fn deferred()->()->String {nil or {error=>fn()->String {if error == nil {"was nil"} else {"was not"}}}}
fn fallback()->String {"function"}
fn global_fallback()->String {nil or {problem=>fallback()}}
fn handler_jumps() {
 error:="outer"
 for n in [1,2,3] {
  candidate:!i32:=Problem {message:"jump"}
  candidate or {error=>if n==1 {continue};if n==2 {break};0}
 }
 print(error)
}
`

func TestOrBindingsPreserveConditionalLexicalScopesAndCaptures(t *testing.T) {
	source := conditionalCaptureSource + `fn main(){
 print(choose(nil)());print(choose(Problem {message:"error"})());print(choose(3)())
 callback:=deferred();print("created");print(callback());print(global_fallback())
 callbacks:Array (()->String):=[]
 for n in [1,2,3] {
  candidate:!i32:=Problem {message:` + "`" + `${n}` + "`" + `}
  candidate or {error=>callbacks.push(fn()->String {error.message()});0}
 }
 for callback in callbacks {print(callback())}
 handler_jumps()
}`
	want := "nil\nerror\ninitial\ncreated\nwas nil\nfunction\n1\n2\n3\nouter\n"
	if got := runJar(t, graalJava(t), compileJar(t, "or_conditional_captures.able", source)); got != want {
		t.Fatalf("conditional error captures: %q, want %q", got, want)
	}
}
