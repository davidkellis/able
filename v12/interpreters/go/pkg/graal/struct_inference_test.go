package graal

import "testing"

func TestGenericStructFieldsAndContextInferTypeArguments(t *testing.T) {
	source := `struct Box T {value:T}
struct Pair T {first:T,second:T}
fn make()->Pair u8 {Pair {first:1,second:255}}
fn accept(value:Box String)->String {value.value}
fn main() {
  item:=Box {value:"text"}
  print(item.value)
  n:=7_u8
  pair:=Pair {first:1,second:n}
  print(pair.first);print(pair.second)
  made:=make();print(made.second)
  print(accept(Box {value:"context"}))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_struct_inference.able", source)); got != "text\n1\n7\n255\ncontext\n" {
		t.Fatalf("struct inference: %q", got)
	}
}

func TestStructFieldEvaluationUsesSourceOrder(t *testing.T) {
	source := `struct Pair T {first:T,second:T}
fn mark(n:i64)->i64 {print(n);n}
fn main() {pair:=Pair {second:mark(2),first:mark(1)};print(pair.first);print(pair.second)}`
	if got := runJar(t, graalJava(t), compileJar(t, "struct_field_order.able", source)); got != "2\n1\n1\n2\n" {
		t.Fatalf("struct field order: %q", got)
	}
}
