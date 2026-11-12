package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func compileEntrySource(t *testing.T, source string) ([]byte, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "main.able")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	return compileFile(path)
}

const interfaceParamWherePrelude = `import able.core.interfaces.{Ord, Greater, Display}
import able.core.iteration.{Iterator}
import able.collections.array

interface Walk T for Self {
  fn walk(self: Self) -> (Iterator T);

  fn biggest(self: Self) -> ?T where T: Ord {
    best: ?T := nil
    for v in self.walk() {
      best match {
        case nil => { best = v },
        case b: T => { if v.cmp(b) match { case _: Greater => true, case _ => false } { best = v } }
      }
    }
    best
  }

  fn joined(self: Self, sep: String) -> String where T: Display {
    out := ""
    first := true
    for v in self.walk() {
      if !first { out = out + sep }
      out = out + v.to_string()
      first = false
    }
    out
  }
}

struct Nums { xs: Array i64 }
impl Walk i64 for Nums { fn walk(self: Self) -> (Iterator i64) { self.xs.iterator() } }
struct Blob { id: i64 }
struct Blobs { xs: Array Blob }
impl Walk Blob for Blobs { fn walk(self: Self) -> (Iterator Blob) { self.xs.iterator() } }
`

// A default method's where-clause may constrain the interface's own type
// parameter; the method is available only on implementations whose binding
// satisfies it, and an implementation that does not satisfy it still compiles
// as long as the method is not called.
func TestInterfaceDefaultWhereOnInterfaceParameter(t *testing.T) {
	source := interfaceParamWherePrelude + `
fn main() -> void {
  n := Nums { xs: [3, 9, 4] }
  print(n.biggest() or { -1 })
  print(n.joined(", "))
  b := Blobs { xs: [Blob { id: 1 }] }
  print(b.walk().next() match { case x: Blob => x.id, case _ => 0 })
}`
	body, err := compileEntrySource(t, source)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "main.jar")
	if err := os.WriteFile(jar, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "9\n3, 9, 4\n1\n" {
		t.Fatalf("output %q", got)
	}
}

func TestInterfaceDefaultWhereOnInterfaceParameterRejectsUnsatisfiedCall(t *testing.T) {
	source := interfaceParamWherePrelude + `
fn main() -> void {
  b := Blobs { xs: [Blob { id: 1 }] }
  print(b.joined(", "))
}`
	if _, err := compileEntrySource(t, source); err == nil || !strings.Contains(err.Error(), "Display") {
		t.Fatalf("expected a Display bound error, got %v", err)
	}
}
