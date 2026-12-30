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
  fn put(self: Self, value: T, by: i32) -> !i32 {
    self.value = value
    2147483640 + by
  }
}
fn fill(box: Box String, by: i32) -> !i32 {
  box.put("x", by)
}
fn main() {
  box := Box { value: "" }
  left := fill(box, 5) or { 0 }
  print(left)
  print(left // (left - LEFT))
  print(fill(box, left - 2147483600) or { 0 })
}
`
	jar := compileJar(t, "expanded_inner.able", strings.Replace(source, "LEFT", "2147483644", 1))
	if main := mainCode(t, jar); strings.Contains(main, "Method fill") || strings.Contains(main, "Method inherent_") {
		t.Errorf("main still calls the small functions:\n%s", main)
	}
	inner := jarFailure(t, jar)
	want := "runtime: expanded_inner.able:5:5 integer overflow\nnote: expanded_inner.able:9:3 called from here\nnote: expanded_inner.able:16:9 called from here\n"
	if inner != want {
		t.Errorf("error inside: %q, want %q", inner, want)
	}
	outer := jarFailure(t, compileJar(t, "expanded_outer.able", strings.Replace(source, "LEFT", "2147483645", 1)))
	if want := "runtime: expanded_outer.able:15:9 division by zero\n"; outer != want {
		t.Errorf("error behind the call: %q, want %q", outer, want)
	}
}

// Only a result that is taken apart is worth an expansion, and an exception
// handler stays in a method of its own.
func TestCallsThatStayCalls(t *testing.T) {
	for name, source := range map[string]string{
		"twice":     "fn twice(n: i64) -> i64 { n * 2 }\nfn main() { print(twice(4)) }\n",
		"next":      "fn next(c: Channel i64) -> ?i64 { c.receive() }\nfn main() {\n  c: Channel i64 = Channel.new(1)\n  c.send(4)\n  print(next(c) or { 0 })\n}\n",
		"countdown": "fn countdown(n: i64) -> ?i64 { if n > 0 { countdown(n - 1) } else { nil } }\nfn main() { print(countdown(4) or { 0 }) }\n",
	} {
		if main := mainCode(t, compileJar(t, "stays_"+name+".able", source)); !strings.Contains(main, name) && !strings.Contains(main, "Chan;)") {
			t.Errorf("%s was expanded:\n%s", name, main)
		}
	}
}

func mainCode(t *testing.T, jar string) string {
	t.Helper()
	_, code, found := strings.Cut(disassemble(t, jar, "able.prog.Program"), " able_main(")
	if !found {
		t.Fatal("no able_main")
	}
	code, _, _ = strings.Cut(code, "\n\n")
	return code
}

// Expansion never takes a method past the size the JIT compiles.
func TestExpansionKeepsMethodsCompilable(t *testing.T) {
	var body strings.Builder
	for range 140 {
		body.WriteString("  sum = mix(sum, 3) or { 0 }\n")
	}
	source := "fn mix(a: i64, b: i64) -> !i64 {\n  if a > 1000 { return a - 999 }\n  a * b + 1\n}\nfn main() {\n  sum := 1\n" + body.String() + "  print(sum > 0)\n}\n"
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
