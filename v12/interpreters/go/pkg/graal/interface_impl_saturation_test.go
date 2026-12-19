package graal

import "testing"

func TestReceiverSaturationRespectsExpectedInterface(t *testing.T) {
	source := `interface Echo T { fn echo(self: Self, value: T) -> T }
struct Relay {}
impl<T> Echo T for Relay { fn echo(self: Self, value: T) -> T { value } }
fn main() {
  relay := Relay {}
  numbers: Echo i32 := relay
  words: Echo String := relay
  print(numbers.echo(42))
  print(words.echo("hello"))
  print(numbers.echo(7))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "expected_interface.able", source)); got != "42\nhello\n7\n" {
		t.Fatalf("expected interface specializations: %q", got)
	}
}

func TestReceiverSaturationCoverage(t *testing.T) {
	resetCompileState()
	defer resetCompileState()
	generation, transients := implementationPassStart()
	noteImplementationPass("receiver", generation, transients, false)
	if !implementationSaturated("receiver:interface:A", "receiver") {
		t.Fatal("a stable receiver without unbound parameters should cover new requests")
	}
	noteImplementationPass("other", generation, transients, true)
	noteImplementationPass("other:interface:A", generation, transients, false)
	if !implementationSaturated("other:interface:A", "other") || implementationSaturated("other:interface:B", "other") {
		t.Fatal("a contextual implementation only covers the requested interface")
	}
	implementationGeneration++
	if implementationSaturated("receiver:interface:A", "receiver") || implementationSaturated("other:interface:A", "other") {
		t.Fatal("new evidence must invalidate both forms of saturation")
	}
}
