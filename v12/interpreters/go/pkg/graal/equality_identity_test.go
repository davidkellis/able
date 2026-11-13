package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Spec 14.1.5: == through Eq/PartialEq (native arrays, kernel Array and
// HashMap impls, member comparisons, singletons, unions, PartialEq-bounded
// generics over nullable and union types, the Eq identity shortcut)
// and same() identity.
func TestEqualityIdentitySharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/14_03_equality_identity/main.able",
		"arrays same-ref == true same true\narrays equal-contents == true same false\narrays differ false true\nalias sees push 3 2\nq self (no eq call) true\nQ.eq called\nq other true same false\nmaps true\nmaps after change false\nfloat array self false\nsame nan true same zeros false\nsingleton true false true\nnullable true false true\nmember true false\nstrings same true\nnested true\nunion false false true\nbound true false false true\n")
}

// A single-file program that needs the kernel's equality implementations
// (nested arrays) compiles through the loader instead of the kernel-free
// single-file path.
func TestEqualityNeedsKernelOutsideSingleFilePath(t *testing.T) {
	dir := t.TempDir()
	entry := filepath.Join(dir, "nested_equality.able")
	source := "fn main() -> void { print([[1], [2]] == [[1], [2]]); print([[1]] == [[2]]) }\n"
	if err := os.WriteFile(entry, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(dir, "nested.jar")
	if err := os.WriteFile(jar, body, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "true\nfalse\n" {
		t.Fatalf("nested array equality: %q", got)
	}
}

// Float arrays compare with IEEE ==, without the identity shortcut.
func TestFloatArrayEqualityIsPartial(t *testing.T) {
	source := "fn main() -> void { f := [1.0, 0.0 / 0.0]; print(f == f); print([0.0] == [-0.0]); print(same(f, f)) }\n"
	got := runJar(t, graalJava(t), compileJar(t, "float_equality.able", source))
	if !strings.HasPrefix(got, "false\ntrue\ntrue") {
		t.Fatalf("float array equality: %q", got)
	}
}

// `x!!` is a value when it ends a block: a function body, an if branch.
func TestUnwrapAsBlockValue(t *testing.T) {
	source := `fn pick(xs: Array String) -> String { xs.get(0)!! }
fn choose(xs: Array String, flag: bool) -> String {
  if flag { xs.get(0)!! } else { "default" }
}
fn main() -> void { print(pick(["a"])); print(choose(["b"], true)); print(choose([], false)) }
`
	if got := runJar(t, graalJava(t), compileJar(t, "unwrap_block_value.able", source)); got != "a\nb\ndefault\n" {
		t.Fatalf("unwrap as block value: %q", got)
	}
}
