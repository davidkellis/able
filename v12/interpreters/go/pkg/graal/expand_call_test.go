package graal

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// An error in an expanded function names the function's line and every call
// that led there; one behind an expanded call names the caller's line again.
func TestExpandedCallDiagnostics(t *testing.T) {
	source := `struct Box T { value: T }
methods Box T {
  fn put(self: Self, value: T, by: i32) -> i32 {
    self.value = value
    100 // by
  }
}
fn fill(box: Box String, by: i32) -> i32 {
  box.put("x", by)
}
fn main() {
  box := Box { value: "" }
  left := fill(box, 5)
  print(left)
  print(left // (left - LEFT))
  print(fill(box, left - 20))
}
`
	inner := jarFailure(t, compileJar(t, "expanded_inner.able", strings.Replace(source, "LEFT", "19", 1)))
	want := "runtime: expanded_inner.able:5:5 division by zero\nnote: expanded_inner.able:9:3 called from here\nnote: expanded_inner.able:16:9 called from here\n"
	if inner != want {
		t.Errorf("error inside: %q, want %q", inner, want)
	}
	outer := jarFailure(t, compileJar(t, "expanded_outer.able", strings.Replace(source, "LEFT", "20", 1)))
	if want := "runtime: expanded_outer.able:15:9 division by zero\n"; outer != want {
		t.Errorf("error behind the call: %q, want %q", outer, want)
	}
}

// Expansion never takes a method past the size the JIT compiles.
func TestExpansionKeepsMethodsCompilable(t *testing.T) {
	var body strings.Builder
	for range 300 {
		body.WriteString("  sum = mix(sum, 3)\n")
	}
	source := "fn mix(a: i64, b: i64) -> i64 {\n  if a > 1000 { return a - 999 }\n  a * b + 1\n}\nfn main() {\n  sum := 1\n" + body.String() + "  print(sum > 0)\n}\n"
	file := compileJar(t, "expanded_many.able", source)
	if got := runJar(t, graalJava(t), file); strings.TrimSpace(got) != "true" {
		t.Fatalf("got %q", got)
	}
	offset := regexp.MustCompile(`(?m)^ +(\d+): (?:return|[ilfda]return)$`)
	for _, found := range offset.FindAllStringSubmatch(disassemble(t, file, "able.prog.Program"), -1) {
		if at, _ := strconv.Atoi(found[1]); at >= hugeMethodCode {
			t.Errorf("a method returns at offset %d", at)
		}
	}
}
