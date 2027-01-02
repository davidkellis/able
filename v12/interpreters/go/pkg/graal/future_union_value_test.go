package graal

import "testing"

func TestFutureExpectedValueSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/12_17_future_values/main.able", "left 4\nright 5\n9\n1\nhandle\nleft 9\nright 8\n12\n12\n12\n12\nnil\n12\ntrue\n")
}

func TestFutureExpectedUnionKeepsPendingHandle(t *testing.T) {
	source := `fn main(){
 gate:Channel i32:=Channel.new(1)
 task:Future i32:=spawn {gate.receive() or {raise("receive failed")}}
 handle:Future i32|String:=task
 print(task match {case f:Future i32=>"direct",case _=>"bad"})
 print(handle match {case f:Future i32=>"handle",case _=>"bad"})
 gate.send(23)
 value:i32:=task.value()!!
 print(value)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "future_union_handle.able", source)); got != "direct\nhandle\n23\n" {
		t.Fatalf("future handle context: %q", got)
	}
}

func TestFutureExpectedTypeDoesNotLeakIntoArguments(t *testing.T) {
	source := `fn increment(value:i32)->Future i32 {spawn {value+1}}
fn outer(task:Future i32)->Future i32 {increment(task.value()!!)}
fn main(){value:i32:=outer(spawn {6}).value()!!;print(value)}`
	if got := runJar(t, graalJava(t), compileJar(t, "future_expected_scope.able", source)); got != "7\n" {
		t.Fatalf("future argument context: %q", got)
	}
}

func TestFutureUnionValueViewPreservesCallOperands(t *testing.T) {
	source := `fn total(prefix:i64,value:i64)->i64 {prefix+value}
fn fail()->i64 {raise("unselected");0_i64}
fn choose(flag:bool)->i64 {
 left:Future i32:=spawn {4_i32}
 right:Future i64:=spawn fail()
 selected:=if flag {left} else {right}
 result:=total(3_i64,selected match {case t:Future i32=>t.value()!! as i64,case t:Future i64=>t.value()!!})
 right.value() or {0_i64} ## asked, so its failure is not reported
 result
}
fn main(){
 print(choose(true))
 print(do {choose(false);0_i64} rescue {case error=>error.message()})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "future_union_operands.able", source)); got != "7\nunselected\n" {
		t.Fatalf("future union call operands: %q", got)
	}
}
