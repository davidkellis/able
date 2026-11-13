package graal

import "testing"

const unicodeSource = `struct Σ {𐐀:i64}
fn 𐐀(n:i64)->i64 {n+1}
fn looped(n:i64)->i64 {n+2}
fn main() {
  値१:=Σ {𐐀:5}
  first:=spawn looped(40)
  second:=spawn 𐐀(4)
  first_value:=first.value()
  second_value:=second.value()
  print(first_value); print(second_value); print(値१.𐐀)
  print("é\u0000😀")
}`

func TestUnicodeTextAndIdentifiers(t *testing.T) {
	want := "42\n5\n5\né\x00😀\n"
	if got := runJar(t, graalJava(t), compileJar(t, "unicode_λ.able", unicodeSource)); got != want {
		t.Fatalf("Unicode output %q, want %q", got, want)
	}
}

func TestUnicodeTextAndIdentifiersMatchesInterpreter(t *testing.T) {
	if testing.Short() {
		t.Skip("interpreter comparison")
	}
	want := "42\n5\n5\né\x00😀\n"
	if got := runReferenceInterpreter(t, unicodeSource); got != want {
		t.Fatalf("interpreter Unicode output %q, want %q", got, want)
	}
}
