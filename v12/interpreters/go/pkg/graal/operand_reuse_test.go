package graal

import (
	"strings"
	"testing"
)

// Each term of a sum once tripled the time: 14 took half a minute.
func TestLongSums(t *testing.T) {
	sum := "fn f(n: i32) -> i32 { n" + strings.Repeat(" + 1", 60) + " }\n" +
		"fn g(s: String) -> String { s" + strings.Repeat(" + \"a\"", 60) + " }\n" +
		"fn main() { print(`${f(1)} ${g(\"b\").len_chars()}`) }\n"
	if got := runJar(t, graalJava(t), compileJar(t, "sums.able", sum)); got != "61 61\n" {
		t.Fatal(got)
	}
}
