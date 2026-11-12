package graal

import "testing"

func TestTruthinessAndOperandValues(t *testing.T) {
	src := `
struct Box { value: i32 }
fn event(n: i32) -> i32 { print(n); n }
fn choose(flag: bool) -> bool | i32 { flag || 7 }
fn both(flag: bool) -> bool | i32 { flag && 9 }
fn add(a:i32,b:i32)->i32 { a+b }
fn main() {
  print(!nil)
  print(!0)
  print(!0.0)
  print(!"")
  print(!do {})
  if nil { print("bad") } else { print("nil") }
  if 0 { print("zero") }
  while nil { print("bad loop") }
  print(false && event(111))
  print(nil && event(222))
  print(0 && event(3))
  print(0 || event(333))
  print(choose(false))
  print(choose(true))
  print(both(false))
  print(both(true))
  print(add(100,if true { 1 } else { 2 }))
  box := Box { value: 1 }
  alias := nil || box
  alias.value = 5
  print(box.value)
  opt: ?i32 := nil
  print(!opt)
  opt = 4
  print(!opt)
  print(opt)
  print(if false { 7 })
  print(if true { 7 })
}`
	want := "true\nfalse\nfalse\nfalse\nfalse\nnil\nzero\nfalse\nnil\n3\n3\n0\n7\ntrue\nfalse\n9\n101\n5\ntrue\nfalse\n4\nnil\n7\n"
	if got := runJar(t, graalJava(t), compileJar(t, "logic.able", src)); got != want {
		t.Fatalf("logical output %q, want %q", got, want)
	}
}

func TestVoidValuesAndCoercion(t *testing.T) {
	src := `
struct Data { item: void }
fn side() -> void { print(1); return 9 }
fn pass(value: void) -> void { print(value) }
fn main() {
  result := side()
  print(result)
  if result { print(true) }
  data := Data { item: 5 }
  print(data.item)
  value: void := 9
  print(value)
  pass(23)
  print(do {})
  print(nil)
}`
	want := "1\nvoid\ntrue\nvoid\nvoid\nvoid\nvoid\nnil\n"
	if got := runJar(t, graalJava(t), compileJar(t, "void.able", src)); got != want {
		t.Fatalf("void output %q, want %q", got, want)
	}
}
