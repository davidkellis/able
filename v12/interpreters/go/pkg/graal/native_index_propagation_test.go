package graal

import "testing"

func TestNativeIndexPropagationReturnsBoundsError(t *testing.T) {
	source := `fn read<T>(items:Array T,key:i64)->!T {
  value:=do {items[key]!} rescue {case _:Error=>{print("wrong rescue");items[0]!}}
  value
 }
 fn scalar(key:i64)->!i64 {xs:=[3_i64,5_i64,7_i64];xs[1]=9;xs[key]!}
 fn bools(key:i64)->!bool {xs:=[true,false,true,false,true,false,true,false,true,false,true,false,true,false,true,false];xs[key]!}
 fn main() {
  print(read([7],0));print(read([2.5],0));print(read(["text"],0));print(read([true],0))
  print(read([7],9) or {error=>error.message()})
  print(read(["text"],-1) or {error=>error.message()})
  print(scalar(1));print(scalar(9) or {error=>error.message()})
  print(bools(0));print(bools(4294967296_i64) or {error=>error.message()})
 }`
	want := "7\n2.5\ntext\ntrue\nindex 9 out of bounds for length 1\nindex -1 out of bounds for length 1\n9\nindex 9 out of bounds for length 3\ntrue\nindex 4294967296 out of bounds for length 16\n"
	if got := runJar(t, graalJava(t), compileJar(t, "native_index_return.able", source)); got != want {
		t.Fatalf("native index propagation: %q, want %q", got, want)
	}
}

func TestNativeIndexPropagationPreservesOperandExceptionsAndEnsure(t *testing.T) {
	source := `fn receiver(items:Array i32,fail:bool)->Array i32 {print("receiver");if fail {raise IndexError {index:99,length:0}};items}
 fn key(fail:bool)->i64 {print("key");if fail {raise IndexError {index:88,length:0}};9_i64}
 fn read(items:Array i32,receiver_fails:bool,key_fails:bool)->!i32 {
  do {do {receiver(items,receiver_fails)[key(key_fails)]!} rescue {case _:Error=>{print("operand rescued");31}}} ensure {print("cleanup")}
 }
 fn scalar(key:i64)->!i32 {xs:=[2,5];do {print(100_i64+xs[key]! as i64)} ensure {print("scalar cleanup")};9}
 fn main() {
  print(read([7],true,false));print(read([7],false,true));print(read([7],false,false) or {error=>error.message()})
  print(scalar(9) or {error=>error.message()})
 }`
	want := "receiver\noperand rescued\ncleanup\n31\nreceiver\nkey\noperand rescued\ncleanup\n31\nreceiver\nkey\ncleanup\nindex 9 out of bounds for length 1\nscalar cleanup\nindex 9 out of bounds for length 2\n"
	if got := runJar(t, graalJava(t), compileJar(t, "native_index_ensure.able", source)); got != want {
		t.Fatalf("native index effects: %q, want %q", got, want)
	}
}

func TestNativeIndexPropagationChecksPayloadAlternatives(t *testing.T) {
	source := `struct Problem {message:String}
 impl Error for Problem {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}
 fn optional(items:Array ?i32)->?(!i32) {value:=items[0]!;print("optional after");value}
 fn result(items:Array !i32)->!i32 {value:=items[0]!;print("result after");value}
 fn main() {
  print(optional([nil]));print(optional([7]));print(result([Problem {message:"payload"}]) or {error=>error.message()});print(result([8]))
 }`
	want := "nil\noptional after\n7\npayload\nresult after\n8\n"
	if got := runJar(t, graalJava(t), compileJar(t, "native_index_payload.able", source)); got != want {
		t.Fatalf("native index payloads: %q, want %q", got, want)
	}
}
