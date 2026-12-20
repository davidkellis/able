package graal

import "testing"

func TestTrimmedStringAffixes(t *testing.T) {
	source := `import able.text.string.*
fn value() -> String { print("receiver"); "  😀word　" }
fn suffix() -> String { print("argument"); "word" }
fn main() {
  print(value().trim().ends_with(suffix()))
  print("  😀word　".trim().starts_with("😀"))
  print("  😀word　".trim_end().starts_with("  "))
  print("  😀word　".trim_start().ends_with("　"))
  print("  a ".trim().ends_with(" a"))
  print("  a ".trim().starts_with("a "))
  print("　 ".trim().ends_with(""))
  print("　 ".trim().starts_with(" "))
  print("".trim_end().ends_with(""))
  print("abc".trim_start().starts_with("abcd"))
  print("　a".trim_end().ends_with("　a"))
  print("a　".trim_start().starts_with("a　"))
  print("　😀　".trim().ends_with("😀"))
  print(" a b ".trim().ends_with(" b"))
  print(" a b ".trim().starts_with("a "))
  print("  abc ".trim())
}`
	want := "receiver\nargument\ntrue\ntrue\ntrue\ntrue\nfalse\nfalse\ntrue\nfalse\ntrue\nfalse\ntrue\ntrue\ntrue\ntrue\ntrue\nabc\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("trimmed affixes: %q", got)
	}
}

func TestTrimmedStringCustomProvider(t *testing.T) {
	entry := primitiveStringEntry(t, primitiveStringProvider+`
methods String {
  fn trim(self:Self)->String {print("custom trim"); "new"}
  fn ends_with(self:Self, suffix:String)->bool {print(self);false}
}`, `package main
import able.text.string.*
fn main(){print("old".trim().ends_with("new"))}`)
	runImplementationEntry(t, entry, "custom trim\nnew\nfalse\n")
}

func TestDynamicTrimmedStringAffixes(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `import able.text.string.*
fn main() {
  print(dyn.eval("import able.text.string.*\n\"  abc \".trim().ends_with(\"bc\")")!)
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "true\n" {
		t.Fatalf("dynamic trim: %q", got)
	}
}
