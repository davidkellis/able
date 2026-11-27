package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// `m := HashMap.new()` takes its type arguments from later method calls on m,
// as `HashMap.new().raw_set(k, v)` does for a chained call.
func TestFactoryLocalInfersTypeArgumentsFromLaterCalls(t *testing.T) {
	source := `import able.kernel.{HashMap}
fn main() {
 m := HashMap.new()
 m.raw_set("a", 1_i64)
 m.raw_set("b", 2_i64)
 print(m.raw_size())
 print(m.raw_get("b"))
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "2\n2\n" {
		t.Fatalf("inferred factory local: %q", got)
	}
}

// A use inside a for loop body sees the loop variable's element type.
func TestFactoryLocalInfersFromLoopBody(t *testing.T) {
	source := `import able.kernel.{HashMap}
fn main() {
 m := HashMap.new()
 for word in ["a", "b", "a"] { m.raw_set(word, 1_i64) }
 print(m.raw_size())
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "2\n" {
		t.Fatalf("loop-body use: %q", got)
	}
}

// The word-count shape: the only determining call's argument depends on the
// local itself.
func TestFactoryLocalInfersFromSelfDependentArgument(t *testing.T) {
	source := `import able.kernel.{HashMap}
fn main() {
 counts := HashMap.new()
 for w in ["a", "b", "a"] { counts.raw_set(w, (counts.raw_get(w) or { 0_i64 }) + 1_i64) }
 print(counts.raw_get("a") or { 0_i64 })
 print(counts.raw_size())
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "2\n2\n" {
		t.Fatalf("self-dependent use: %q", got)
	}
}

func TestFactoryLocalRejectsConflictingLaterCalls(t *testing.T) {
	source := `import able.kernel.{HashMap}
fn main() {
 m := HashMap.new()
 m.raw_set("a", 1_i64)
 m.raw_set(2_i64, "b")
}`
	root := t.TempDir()
	entry := filepath.Join(root, "main.able")
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	// Spec 5.1.2: the first determining use (line 4) fixes HashMap String i64,
	// so the disagreeing later call (line 5) is the error.
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "main.able:5") {
		t.Fatalf("conflicting uses: %v", err)
	}
}
