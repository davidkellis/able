package graal

import "testing"

func TestFutureResultTypesAndArguments(t *testing.T) {
	source := `struct Item {n:i32}
fn text(n:i32,s:String,b:bool,x:f64)->String {if b {s+":"+` + "`" + `${n}:${x}` + "`" + `} else {"bad"}}
fn narrow()->u8 {255_u8}
fn flag()->bool {true}
fn unsigned(n:u64)->u64 {n}
fn nominal()->Item {Item {n:7}}
fn empty()->void {}
fn main() {
  a:Future String:=spawn text(3,"ok",true,2.5)
  b:Future u8:=spawn narrow()
  c:Future bool:=spawn flag()
  d:Future Item:=spawn nominal()
  e:Future void:=spawn empty()
  f:Future u64:=spawn unsigned(18446744073709551615_u64)
  print(a.value()); print(b.value()); print(c.value()); print(d.value()!.n); print(e.value()); print(f.value())
}`
	want := "ok:3:2.5\n255\ntrue\n7\nvoid\n18446744073709551615\n"
	if got := runJar(t, graalJava(t), compileJar(t, "future_types.able", source)); got != want {
		t.Fatalf("future results %q, want %q", got, want)
	}
}

func TestFutureBlockInferenceAndNestedTasks(t *testing.T) {
	source := `fn main() {
  text:="hello"
  a:=spawn {text+"!"}
  b:=spawn {true}
  c:=spawn {1.25_f32}
  d:=spawn {future_yield()}
  nested:=spawn {inner:=spawn {7_i64}; inner.value()!!+1}
  print(a.value()); print(b.value()); print(c.value()); print(d.value()); print(nested.value())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "future_blocks.able", source)); got != "hello!\ntrue\n1.25\nvoid\n8\n" {
		t.Fatalf("inferred task results: %q", got)
	}
}

func TestFutureAliasesParametersFieldsAndValueContexts(t *testing.T) {
	source := `struct Holder {task:Future String}
fn make()->Future String {spawn {"payload"}}
fn pass(h:Future String)->Future String {h}
fn main() {
  a:=make()
  alias:=a
  holder:=Holder {task:pass(alias)}
  print(alias)
  value:String:=alias.value()!!
  print(value)
  print(holder.task.value())
  alias=make()
  print(alias.value())
  print((spawn {3_i64}).value()!!+4)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "future_views.able", source)); got != "[future]\npayload\npayload\npayload\n7\n" {
		t.Fatalf("future views: %q", got)
	}
}

func TestAwaitPreservesFuturePayloadTypes(t *testing.T) {
	source := `fn main() {
  a:=spawn {"ready"}
  b:=spawn {true}
  c:=spawn {2.5_f64}
  print(await([a])); print(await([b])); print(await([c]))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_types.able", source)); got != "ready\ntrue\n2.5\n" {
		t.Fatalf("await payloads: %q", got)
	}
}
