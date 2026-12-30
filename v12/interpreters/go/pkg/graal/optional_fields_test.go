package graal

import (
	"strings"
	"testing"
)

func TestOptionalFieldsStoreTheirPayload(t *testing.T) {
	source := `struct Node { value: i32, next: ?Node, name: ?String, count: ?i64, ratio: ?f64, on: ?bool, items: ?Array i32, letter: ?char }
struct Box T { held: ?T }
struct Pair { ?String, ?i32 }
fn blank(value: i32) -> Node { Node { value: value, next: nil, name: nil, count: nil, ratio: nil, on: nil, items: nil, letter: nil } }
fn show(n: Node) -> void {
  n.next match { case nil => print("end"), case m: Node => print(m.value) }
  print(n.name or { "none" }); print(n.count or { -1 }); print(n.ratio or { 0.5 }); print(n.on or { false }); print(n.letter or { '-' })
  n.items match { case nil => print("no items"), case xs: Array i32 => print(xs.len()) }
}
fn main() {
  a := blank(1)
  show(a)
  b := Node { ...a, value: 2, next: a, name: "b", count: 0, ratio: 0.0, on: true, items: [1, 2], letter: 'x' }
  show(b)
  a.next = b; a.count = 7; b.items = nil
  print(a.next!!.next!!.count!!); print(b.items == nil); print(b.next == nil)
  got := b.next
  b.next = nil
  print(same(got!!, a)); print(b.next == nil)
  Node { value, next, name } := a
  print(value); print(next!!.value); print(name == nil)
  print(b?.next?.value or { -5 })
  held: Box i32 := Box { held: 3 }
  held.held = nil; print(held.held == nil); held.held = 4; print(held.held!! + 1)
  p := Pair { nil, 6 }; print(p.0 == nil); p.0 = "z"; print(p.0!!); print(p.1!!)
}`
	jar := compileJar(t, "optional_fields.able", source)
	want := "end\nnone\n-1\n0.5\nfalse\n-\nno items\n1\nb\n0\n0.0\ntrue\nx\n2\n7\ntrue\nfalse\ntrue\ntrue\n1\n2\ntrue\n-5\ntrue\n5\ntrue\nz\n6\n"
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("optional fields:\n%s", got)
	}
	if dump := disassemble(t, jar, "able.prog.S_Node"); strings.Contains(dump, "public able.prog.Outcome ") {
		t.Fatalf("an optional field still stores its wrapper:\n%s", dump)
	}
}
