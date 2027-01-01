package graal

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Long and deeply nested expressions compile in a time that grows with their
// length. Each of these took a minute or more, the nested ones for a few more
// levels than any time at all, when the types of their parts were asked again
// at every level.
func TestLongExpressionsCompileQuickly(t *testing.T) {
	times := strings.Repeat
	programs := map[string]string{
		"sum":        "fn main() { a := 1\n print(" + times("a + ", 399) + "a) }",
		"mixed sum":  "fn g(x: i64) -> i64 { x }\nfn main() { a := 1_i64\n print(" + times("g(a) * 2 + ", 199) + "a) }",
		"right sum":  "fn main() { a := 1\n print(" + times("(a + ", 200) + "a" + times(")", 200) + ") }",
		"text":       "fn main() { a := \"x\"\n print(" + times("a + ", 199) + "a) }",
		"minus":      "fn main() { a := 1\n print(" + times("-(", 60) + "a" + times(")", 60) + ") }",
		"methods":    "struct C { v: i32 }\nmethods C { fn inc(self: Self) -> C { C { v: self.v + 1 } } }\nfn main() { print(C { v: 0 }" + times(".inc()", 100) + ".v) }",
		"calls":      "fn f(x: i32) -> i32 { x + 1 }\nfn main() { print(" + times("f(", 100) + "1" + times(")", 100) + ") }",
		"generic":    "fn f<T>(x: T) -> T { x }\nfn main() { print(" + times("f(", 60) + "1" + times(")", 60) + ") }",
		"overloaded": "fn f(x: i32) -> i32 { x }\nfn f(x: String) -> String { x }\nfn main() { print(" + times("f(", 30) + "1" + times(")", 30) + ") }",
		"index":      "fn main() { xs := [0]\n print(" + times("xs[", 20) + "0" + times("]!!", 20) + ") }",
		"lambdas":    "fn main() { f := " + times("{ => ", 20) + "1" + times(" }", 20) + "\n print(1) }",
		"callbacks":  "struct B T { v: T }\nmethods B T { fn map<U>(self: Self, f: T -> U) -> B U { B { v: f(self.v) } } }\nfn main() { b := B { v: 1 }\n c := b" + times(".map({ a => b", 10) + ".v" + times(" })", 10) + "\n print(1) }",
		"elsif":      "fn f(x: i32) -> i32 { if x == 0 { 0 } " + times("elsif x == 1 { 1 } ", 199) + "else { 2 } }\nfn main() { print(f(3)) }",
		"array":      "fn main() { xs := [" + times("1, ", 1999) + "1]\n print(xs[0]) }",
	}
	for name, source := range programs {
		t.Run(name, func(t *testing.T) {
			start := time.Now()
			if _, err := compileSource("long.able", []byte(source+"\n")); err != nil {
				t.Fatal(err)
			}
			if spent := time.Since(start); spent > 15*time.Second {
				t.Fatalf("compiled in %v", spent)
			}
		})
	}
}

// What these rules remember does not change the classes.
func TestRememberedOperandsDoNotChangeClasses(t *testing.T) {
	source := []byte(`
struct Box T { v: T }
methods Box T {
  fn map<U>(self: Self, change: T -> U) -> Box U { Box { v: change(self.v) } }
  fn get(self: Self) -> T { self.v }
}
fn wide(x: i64) -> i64 { x }
fn pick(x: i32) -> i32 { x }
fn pick(x: String) -> String { x }
fn fact(n: i64) { if n < 2 { 1 } else { n * fact(n - 1) } }
fn main() -> void {
  box := Box { v: 1 }
  nested := box.map({ a => box.map({ b => a + b * 2 }).map({ c => ` + "`${c}`" + ` }) })
  sum := 1 + wide(2) * 3 - -wide(pick(4)) + 0.5 * 2
  text := pick("a") + nested.get().get() + "b"
  print(` + "`${sum} ${text} ${fact(5) + 1} ${box.map({ x: i32 => fact(x as i64) }).v}`" + `)
}
`)
	var jars [][]byte
	for _, mode := range []string{"", "verify", "off"} {
		t.Setenv("ABLE_GRAAL_RECEIVER_REUSE", mode)
		jar, err := compileSource("remembered.able", source)
		if err != nil {
			t.Fatal(fmt.Sprintf("%q", mode), err)
		}
		jars = append(jars, jar)
	}
	if !bytes.Equal(jars[0], jars[1]) || !bytes.Equal(jars[0], jars[2]) {
		t.Fatal("other classes without what is remembered")
	}
}
