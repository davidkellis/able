package graal

import (
	"bytes"
	"testing"
)

// The same source must give the same class files: programs are cached and
// compared by them.
func TestRepeatedBuildsGiveTheSameClasses(t *testing.T) {
	source := []byte(`
fn later(first: String, second: String, third: String) -> Future String {
  spawn do { first = first + second + third
    first }
}
fn main() -> void { print(later("a", "b", "c").value() or { _ => "failed" }) }
`)
	var want []byte
	for i := range 12 {
		jar, err := compileSource("repeated.able", source)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			want = jar
		} else if !bytes.Equal(jar, want) {
			t.Fatalf("build %d differs from the first", i+1)
		}
	}
}
