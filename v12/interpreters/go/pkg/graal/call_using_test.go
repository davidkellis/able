package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirectGenericUsingSelectsNamedDictionaries(t *testing.T) {
	source := `package main
import able.kernel.{Ordering}

Descending = impl Ord for i32 {
  fn cmp(self: Self, other: Self) -> Ordering { other.cmp(self) }
  fn partial_cmp(self: Self, other: Self) -> ?Ordering { other.cmp(self) }
}

fn report<T: Ord>(first: T, second: T) -> void {
  print(first < second)
  print(3 < 5)
}

fn main() -> void {
  report(3, 5)
  report(3, 5) using Descending
  report(3, 5)
}
`
	body, err := compileEntrySource(t, source)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "direct_using.jar")
	if err := os.WriteFile(jar, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, want := runJar(t, graalJava(t), jar), "true\ntrue\nfalse\ntrue\ntrue\ntrue\n"; got != want {
		t.Fatalf("ordinary and selected specializations: got %q, want %q", got, want)
	}
}
