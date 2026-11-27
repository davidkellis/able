package graal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Spec 9.3: a function whose first parameter is not Self is type-qualified
// and never reachable through receiver syntax, checked or not.
func TestTypeQualifiedFunctionThroughReceiverIsRejected(t *testing.T) {
	compiler := buildAblegraal(t)
	dir := t.TempDir()
	entry := filepath.Join(dir, "main.able")
	source := `struct Options { name: String }
methods Options {
  fn tag(self: String) -> String { self }
}
fn show(o: Options) -> String { o.tag() }
fn main() { print(show(Options { name: "a" })) }
`
	if err := os.WriteFile(entry, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	const want = "tag is a type-qualified function; call Options.tag(...)"
	for _, mode := range []string{"strict", "off"} {
		output, err := exec.Command(compiler, "-typecheck", mode, "-o", filepath.Join(dir, mode+".jar"), entry).CombinedOutput()
		if err == nil || !strings.Contains(string(output), want) || strings.Contains(string(output), "not lowered yet") {
			t.Fatalf("%s: %v\n%s", mode, err, output)
		}
	}
}
