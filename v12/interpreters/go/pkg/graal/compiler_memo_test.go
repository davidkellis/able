package graal

import (
	"bytes"
	"testing"

	"able/interpreter-go/pkg/ast"
)

// What the compiler remembers must not change what it builds: "verify" asks
// again and panics at another answer, "off" remembers nothing.
func TestMemosDoNotChangeClasses(t *testing.T) {
	source := []byte(`
interface Shape for Self {
  fn area(self: Self) -> i32
  fn twice(self: Self) -> i32 { self.area() * 2 }
}
interface Combine for Self { fn combine<T: Shape>(self: Self, other: T) -> i32 }
struct Square { side: i32 }
struct Box T { value: T }
impl Shape for Square { fn area(self: Self) -> i32 { self.side * self.side } }
impl<T: Shape> Shape for Box T { fn area(self: Self) -> i32 { self.value.area() + 1 } }
impl Combine for Square { fn combine<T: Shape>(self: Self, other: T) -> i32 { self.area() + other.twice() } }
impl<A> Combine for Array A { fn combine<T: Shape>(self: Self, other: T) -> i32 { self.len() as i32 + other.area() } }
methods Box T { fn map<U>(self: Self, change: T -> U) -> Box U { Box { value: change(self.value) } } }
fn main() -> void {
  square := Square { side: 3 }
  boxed := Box { value: square }.map({ s => Box { value: s } })
  shapes: Array Shape := [square, boxed]
  total := 0
  for shape in shapes { total = total + shape.twice() }
  print(` + "`${total} ${square.combine(boxed)} ${[1, 2].combine(square)}`" + `)
}
`)
	want, err := compileSource("memos.able", source)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"verify", "off"} {
		t.Setenv("ABLE_GRAAL_IMPL_MEMO", mode)
		t.Setenv("ABLE_GRAAL_RECEIVER_REUSE", mode)
		jar, err := compileSource("memos.able", source)
		if err != nil {
			t.Fatal(mode, err)
		}
		if !bytes.Equal(jar, want) {
			t.Fatalf("other classes with %s", mode)
		}
	}
}

func TestHelperStatementsAreCopies(t *testing.T) {
	first, err := helperStatements(arrayHashHelperSource)
	if err != nil {
		t.Fatal(err)
	}
	second, err := helperStatements(arrayHashHelperSource)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[ast.Node]bool{}
	for _, statement := range first {
		ast.Walk(statement, func(node ast.Node) bool { seen[node] = true; return true })
	}
	if len(first) == 0 || len(first) != len(second) {
		t.Fatalf("%d and %d statements", len(first), len(second))
	}
	for _, statement := range second {
		ast.Walk(statement, func(node ast.Node) bool {
			if seen[node] {
				t.Fatalf("two packages share a %T", node)
			}
			return true
		})
	}
}
