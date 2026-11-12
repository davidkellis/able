package graal

import "testing"

func TestIndexAssignmentReturnsRHSAfterSetterSuccess(t *testing.T) {
	source := `interface Index Key Value {fn get(self:Self,key:Key)->!Value}
interface IndexMut Key Value {fn set(self:Self,key:Key,value:Value)->!void}
struct Problem {code:i32}
impl Error for Problem {fn message(self:Self)->String {"denied"};fn cause(self:Self)->?Error {nil}}
struct Box {value:i64}
impl Index i32 i64 for Box {fn get(self:Self,key:i32)->!i64 {print("get");self.value}}
impl IndexMut i32 i64 for Box {fn set(self:Self,key:i32,value:i64)->!void {
 print("set");if key < 0 {return Problem {code:key}};self.value=value;return void
}}
fn receiver(b:Box)->Box {print("receiver");b}
fn key(n:i32)->i32 {print("key");n}
fn rhs(n:i64)->i64 {print("rhs");n}
fn direct(b:Box)->!void {b.set(0,4)}
fn consume(prefix:i64,value:!i64)->!i64 {prefix+value!}
fn main() {
 b:=Box {value:1}
 print(consume(100,(receiver(b)[key(0)]=rhs(7))))
 print(consume(100,(b[-3]=8)) or {50_i64})
 failed:!i64 := (receiver(b)[key(-2)]=rhs(8))
 failed match {case p:Problem=>print(p.code),case _=>print("bad")}
 print(b.value)
 print(b[0]=(x:i64=9))
 print(x);print(b.value)
 direct(b);print(b.value)
}`
	want := "rhs\nreceiver\nkey\nset\n107\nset\n50\nrhs\nreceiver\nkey\nset\n-2\n7\nset\n9\n9\n9\nset\n4\n"
	if got := runJar(t, graalJava(t), compileJar(t, "index_assignment_result.able", source)); got != want {
		t.Fatalf("index assignment output %q, want %q", got, want)
	}
}
