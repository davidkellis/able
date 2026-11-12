package graal

import "testing"

func TestLexicalBlocks(t *testing.T) {
	source := `
struct Record { value: i64 }
fn main() {
  value: i64 := 5
  outer := fn() -> i64 { value }
  result := do {
    print(value)
    value: i64 := value + 2
    inner := fn() -> i64 { value }
    value = value + 3
    print(inner())
    print(outer())
    Record { value }
  }
  print(result.value)
  print(value)
  do { value = 9; introduced = 17; print(introduced) }
  print(outer())
  print(do { a := 3; b := 4; a + b })
  print(if true { tmp := 11; tmp } else { tmp := 12; tmp })
  for value in 1...3 { print(value) }
  print(value)
  print(result match { case Record { value } => value })
  print(value)
}`
	want := "5\n10\n5\n10\n5\n17\n9\n7\n11\n1\n2\n9\n10\n9\n"
	if got := runJar(t, graalJava(t), compileJar(t, "scopes.able", source)); got != want {
		t.Fatalf("lexical scope output %q, want %q", got, want)
	}
}

func TestLexicalBindingVisibility(t *testing.T) {
	for _, source := range []string{
		"fn main() { do { hidden := 2 }; print(hidden) }",
		"fn main() { print(later); later := 2 }",
		"fn main() { x := 1; x := 2 }",
	} {
		if _, err := compileSource("scope_bad.able", []byte(source)); err == nil {
			t.Fatalf("accepted invalid scope: %s", source)
		}
	}
}
