package graal

import "testing"

func TestUntypedParametersSpecializeWithoutLosingHandles(t *testing.T) {
	source := `fn identity(value) {value}
fn label(s)->String {s match {case Pending {}=>"pending",case Resolved {}=>"resolved",case _=>"other"}}
fn main() {
  print(identity(5))
  print(identity("hello"))
  task:=spawn {7_i64}
  alias:=identity(task)
  print(alias)
  print(alias.value())
  print(label(task.status()))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "inferred_parameters.able", source)); got != "5\nhello\n[future]\n7\nresolved\n" {
		t.Fatalf("parameter specialization: %q", got)
	}
}

func TestGenericPayloadInferenceAndUntypedTrailingParameter(t *testing.T) {
	source := `struct Box T {item:T}
fn read<T>(box:Box T)->T {box.item}
fn force<T>(task:Future T)->T {task.value()!!}
fn first<T>(items:Array T)->T {(items[0] or {err=>raise err})}
fn keep<T>(value:T,ignored)->T {value}
fn main() {
  print(read(Box String {item:"boxed"}))
  task:=spawn {7_i64}
  print(force(task))
  print(first(["element"]))
  print(keep<i64>(8_i64,"inferred"))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "nested_type_inference.able", source)); got != "boxed\n7\nelement\n8\n" {
		t.Fatalf("generic payload inference: %q", got)
	}
}

func TestGenericArgumentsWaitForInferredFunctionReturns(t *testing.T) {
	source := `
fn choose(id) {if id > 0 {id} else {nil}}
fn choose_concrete(id:i32) {choose(id)}
fn unwrap_or<T>(value,fallback:T)->T {value match {case nil=>fallback,case found=>found}}
fn main() {
  present:=choose(7)
  absent:=choose(-1)
  print(unwrap_or(present,99))
  print(unwrap_or(absent,99))
  print(unwrap_or(choose_concrete(11),99))
  print(unwrap_or(choose_concrete(-1),99))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_inferred_returns.able", source)); got != "7\n99\n11\n99\n" {
		t.Fatalf("generic calls after return inference: %q", got)
	}
}
