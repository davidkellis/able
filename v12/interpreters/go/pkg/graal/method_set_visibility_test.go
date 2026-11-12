package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// §9.4 type-directed method lookup, compiled without source checking so the
// compiler's own resolution is exercised.
func TestMethodSetVisibilitySharedFixture(t *testing.T) {
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	entry, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "09_04_method_set_visibility", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, "app bump\napp bump\nshapes grow\nshapes bump\nshapes bump\nshapes grow\ngadgets spin\next extra\n")
}

// A method set declared in a dependency of an imported package (ext imports
// ext3) is not visible unless ext3 is imported or declares the type.
func TestMethodSetVisibilityHidesTransitiveDependencyMethods(t *testing.T) {
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	fixture := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "09_04_method_set_visibility_diag")
	dir := t.TempDir()
	for _, name := range []string{"package.yml", "shapes.able", "ext.able", "ext2.able", "ext3.able"} {
		data, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	const pkg = "exec_09_04_method_set_visibility_diag"
	main := "package " + pkg + "\nimport " + pkg + ".shapes.{Widget}\nimport " + pkg + ".ext\nfn main() -> void {\n  w := Widget { value: 1 }\n  print(w.hidden())\n}\n"
	entry := filepath.Join(dir, "main.able")
	if err := os.WriteFile(entry, []byte(main), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "hidden") {
		t.Fatalf("expected the transitive method set to be hidden, got %v", err)
	}
	visible := strings.Replace(main, "import "+pkg+".ext\n", "import "+pkg+".ext\nimport "+pkg+".ext3\n", 1)
	if err := os.WriteFile(entry, []byte(visible), 0o600); err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, "ext3 hidden\n")
}

// Inside an interface default body `self` has type Self, so a call naming an
// interface method uses the implementation, not a same-named inherent method
// of the concrete type.
func TestDefaultBodySelfCallsUseInterfaceMethod(t *testing.T) {
	source := `interface Src for Self {
  fn items(self: Self) -> String
  fn show(self: Self) -> String { self.items() }
}
struct W {}
methods W { fn items(self: Self) -> String { "inherent" } }
impl Src for W { fn items(self: Self) -> String { "impl" } }
fn main() { w := W {}; print(w.items()); print(w.show()); v: Src := w; print(v.show()) }`
	if got := runJar(t, graalJava(t), compileJar(t, "default_self.able", source)); got != "inherent\nimpl\nimpl\n" {
		t.Fatalf("default body self call: %q", got)
	}
}
