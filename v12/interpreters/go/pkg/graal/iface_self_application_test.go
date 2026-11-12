package graal

import (
	"os"
	"path/filepath"
	"testing"
)

// An interface method that applies its own interface to other arguments
// (`fn enumerate(self: Self) -> Iterator (Indexed T)`) used to instantiate
// Iterator (Indexed i32), Iterator (Indexed (Indexed i32)), ... without end
// while lowering any iterator. It must compile and run.
func TestInterfaceMethodApplyingItsOwnInterfaceCompiles(t *testing.T) {
	source := `import able.collections.array
import able.core.iteration.{Iterator}
struct Tagged T { tag: i32, value: T }
interface Stream T for Self {
  fn pull(self: Self) -> ?T;
  fn tagged(self: Self) -> Stream (Tagged T) { TaggedStream { inner: self, count: 0 } }
}
struct Counter { n: i32 }
impl Stream i32 for Counter {
  fn pull(self: Self) -> ?i32 { if self.n >= 2 { nil } else { self.n = self.n + 1; self.n } }
}
struct TaggedStream T { inner: Stream T, count: i32 }
impl Stream (Tagged T) for TaggedStream T {
  fn pull(self: Self) -> ?Tagged T {
    self.inner.pull() match {
      case nil => nil,
      case value: T => { self.count = self.count + 1; Tagged { tag: self.count, value: value } }
    }
  }
}
fn main() -> void {
  s := Counter { n: 0 }.tagged()
  s.pull() match { case t: Tagged i32 => print(t.tag * 10 + t.value), case nil => print("none") }
  print([1, 2, 3].lazy().enumerate().map { e => e.index }.to_array().len())
}`
	body, err := compileEntrySource(t, source)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "main.jar")
	if err := os.WriteFile(jar, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "11\n3\n" {
		t.Fatalf("output %q", got)
	}
}
