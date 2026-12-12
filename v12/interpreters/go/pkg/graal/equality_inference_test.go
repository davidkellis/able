package graal

import (
	"os"
	"path/filepath"
	"testing"
)

// `x == T.new()`: the right operand is the argument of x's eq, so x's type
// supplies the type arguments the call cannot infer alone.
func TestEqualityInfersRightOperandFromLeft(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.able")
	if err := os.WriteFile(path, []byte(`
struct Bag K V {
  keys: Array K,
  values: Array V
}

methods Bag K V {
  fn new() -> Bag K V { Bag K V { keys: [], values: [] } }
  fn of(key: K, value: V) -> Bag K V { Bag K V { keys: [key], values: [value] } }
}

impl PartialEq (Bag K V) for Bag K V where K: Eq, V: PartialEq V {
  fn eq(self: Self, other: Bag K V) -> bool { self.keys.len() == other.keys.len() }
}

impl Eq for Bag K V where K: Eq, V: Eq {
  fn eq(self: Self, other: Self) -> bool { self.keys.len() == other.keys.len() }
}

fn main() {
  empty: Bag i32 String := Bag.new()
  print(empty == Bag.new())
  bag: Bag i32 String := Bag.of(1, "one")
  print(bag == Bag.new())
  print(bag != Bag.new())
  print(bag == Bag.of(2, "two"))
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	body, err := compileFile(path)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(dir, "main.jar")
	if err := os.WriteFile(jar, body, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "true\nfalse\ntrue\ntrue\n" {
		t.Fatalf("output %q", got)
	}
}
