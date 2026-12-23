package graal

import (
	"strings"
	"testing"
)

// An error inside a lambda argument is reported at its own position, not as a
// call that no candidate accepts.
func TestLambdaArgumentErrorNamesItsCause(t *testing.T) {
	declarations := `struct S {}
methods S {
  fn it(self: Self, m: String) -> void { print(m) }
  fn it(self: Self, m: String, f: S -> void) -> void { f(self) }
}
fn over(m: String) -> void { print(m) }
fn over(m: String, f: i32 -> void) -> void { f(1) }
fn main() -> void {
  s := S {}
`
	body := "n := 1\nx := n.missing(2)\nprint(x)\n"
	for name, call := range map[string]string{
		"method":   "s.it(\"a\") { t =>\n" + body + "}",
		"function": "over(\"a\") { t =>\n" + body + "}",
		"nested":   "s.it(\"a\") { t => over(\"b\") { u =>\n" + body + "} }",
	} {
		_, err := compileEntrySource(t, declarations+call+"\n}\n")
		if err == nil || !strings.Contains(err.Error(), ":12:6: ") || strings.Contains(err.Error(), "overloads") || strings.Contains(err.Error(), " it ") {
			t.Errorf("%s: %v, want the error of line 12", name, err)
		}
	}
}
