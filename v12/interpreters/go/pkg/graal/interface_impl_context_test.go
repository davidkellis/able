package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInterfaceImplementationInfersParametersFromExpectedType(t *testing.T) {
	source := `interface Reader T { fn read(self: Self, input: T) -> void }
struct Source {}
impl<T> Reader (() -> T) for Source { fn read(self: Self, input: () -> T) -> void { print(input()) } }
fn main() {
  source := Source {}
  numbers: Reader (() -> i32) := source
  words: Reader (() -> String) := source
  numbers.read(fn() { 7 })
  words.read(fn() { "ok" })
  numbers.read(fn() { 8 })
}`
	entry := filepath.Join(t.TempDir(), "main.able")
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, "7\nok\n8\n")
}
