package graal

import "testing"

func TestStringIterationPreservesSourceCallableEffects(t *testing.T) {
	source := `fn chars(text:String)->Array i32 {print("source chars");[7,9]}
fn main() {for number in "ignored".chars() {print(number)}}`
	if got := runJar(t, graalJava(t), compileJar(t, "source_string_iteration.able", source)); got != "source chars\n7\n9\n" {
		t.Fatalf("iteration discarded a source callable: %q", got)
	}
}

func TestNominalMethodNamedGraphemesUsesOrdinaryIteration(t *testing.T) {
	source := `struct Bag {value:i32}
methods Bag {fn graphemes(self:Self)->Array i32 {[self.value]}}
fn main() {for value in Bag {value:11}.graphemes() {print(value)}}`
	if got := runJar(t, graalJava(t), compileJar(t, "nominal_graphemes.able", source)); got != "11\n" {
		t.Fatalf("method spelling changed nominal iteration: %q", got)
	}
}
