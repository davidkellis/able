package graal

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// A derived interface (Number : Numeric) inherits a parent's required
// methods: a static `zero` from an impl written before or after the child's
// (written before, collecting it reaches the child's impl while its own
// dictionary is unpublished, so the child waits for it), and `add`,
// whose copy under the child is the parent's implementation rather than a
// second candidate. The receiver's own inherent `add` is called from inside
// `impl Add` (spec: the inherent method wins the tie).
func TestInheritedRequiredMethodsFromLaterParentImpls(t *testing.T) {
	source := `import able.kernel.{Ordering, Less, Equal, Greater}
interface Number for T : Numeric + PartialOrd T {
  fn abs(self: Self) -> Self {
    zero := T.zero()
    if self < zero { zero - self } else { self }
  }
  fn twice(self: Self) -> Self { self + self }
}
struct R { n: i64 }
methods R {
  fn add(self: Self, other: Self) -> R { R { n: self.n + other.n } }
  fn sub(self: Self, other: Self) -> R { R { n: self.n - other.n } }
  fn mul(self: Self, other: Self) -> R { R { n: self.n * other.n } }
}
impl Add R R for R { fn add(self: Self, rhs: R) -> R { self.add(rhs) } }
impl Sub R R for R { fn sub(self: Self, rhs: R) -> R { self.sub(rhs) } }
impl Mul R R for R { fn mul(self: Self, rhs: R) -> R { self.mul(rhs) } }
impl PartialEq R for R { fn eq(self: Self, other: R) -> bool { self.n == other.n } }
impl PartialOrd R for R {
  fn partial_cmp(self: Self, other: R) -> ?Ordering {
    if self.n < other.n { Less {} } elsif self.n > other.n { Greater {} } else { Equal {} }
  }
}
%sfn main() -> void {
  print(R { n: -3 }.abs().n)
  print(R { n: 4 }.twice().n)
  print((R { n: 2 } + R { n: 5 }).n)
}`
	child := "impl Number for R {}\n"
	parent := "impl Numeric for R {\n  fn zero() -> R { R { n: 0 } }\n  fn one() -> R { R { n: 1 } }\n}\n"
	for name, impls := range map[string]string{"parent_later": child + parent, "parent_first": parent + child} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "inherited_required")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			entry := filepath.Join(dir, "main.able")
			if err := os.WriteFile(entry, []byte(fmt.Sprintf(source, impls)), 0o600); err != nil {
				t.Fatal(err)
			}
			runImplementationEntry(t, entry, "3\n8\n7\n")
		})
	}
}
