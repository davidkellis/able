package graal

import (
	"strings"
	"testing"
)

// An Error value answers with the unnamed implementation of its type, so a
// clause cannot give it a named one.
func TestNamedErrorIsNotCarried(t *testing.T) {
	head := `import able.kernel.{Array}
struct Fault { n: i32 }
impl Error for Fault { fn message(self: Self) -> String { "fault" } }
Quiet = impl Error for Fault { fn message(self: Self) -> String { "quiet" } }
fn text(e: Error) -> String { e.message() }
fn maybe(e: ?Error) -> void {}
fn main() -> void {
  f := Fault { n: 1 }
`
	for _, body := range []string{
		"print(text(f) using Quiet)",
		"maybe(f) using Quiet",
		"using Quiet\n  print(text(f))",
		"using Quiet\n  raise(f)",
		"using Quiet\n  e: Error := f\n  print(e.message())",
	} {
		if _, err := compileHashKernelSource(t, head+"  "+body+"\n}\n"); err == nil || !strings.Contains(err.Error(), "Quiet.message(...)") {
			t.Errorf("%s: got %v", body, err)
		}
	}
}
