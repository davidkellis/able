package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestImmediateKernelOptionalConsumers(t *testing.T) {
	source := `import able.kernel.{Array, Channel}
import able.core.errors.{UnwrapError}
trace := ""
fn receiver(values: Array String) -> Array String { trace = trace + "r"; values }
fn index(value: i32) -> i32 { trace = trace + "i"; value }
fn propagated(values: Array String, at: i32) -> ?String { receiver(values).get(index(at))! }
methods Array i64 {
  fn get(self: Self, at: i64) -> ?String { "user method" }
}
fn main() -> void {
  words: Array String := ["first"]
  print("value=" + receiver(words).get(index(0))!!)
  do { print(receiver(words).get(index(-1))!!) }
  rescue { case _: UnwrapError => print("missing") }
  print(propagated(words, 2))
  print(trace)
  numbers: Array i64 := [42_i64]
  print(numbers.get(0_i64)!!)

  ch: Channel i64 := Channel.new(2)
  ch.send(-9_i64)
  ch.send(10_i64)
  print(ch.receive() match {
    case value: i64 if value > 0 => { 99_i64 },
    case value: i64 => { value },
    case nil => { 0_i64 }
  })
  ch.receive() match {
    case whole => print(whole or { 0_i64 })
  }
  do { print(ch.try_receive()!!) }
  rescue { case _: UnwrapError => print("empty") }
  ch.close()
  loop {
    ch.receive() match {
      case value: i64 => print(value),
      case nil => { print("closed"); break }
    }
  }

  nested: Channel (?i64) := Channel.new(2)
  nested.send(nil)
  nested.send(17_i64)
  print(nested.receive())
  print(nested.receive()!!)
}`
	entry := filepath.Join(t.TempDir(), "immediate_kernel_options.able")
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	image, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := entry + ".jar"
	if err := os.WriteFile(jar, image, 0600); err != nil {
		t.Fatal(err)
	}
	want := "value=first\nmissing\nnil\nririri\nuser method\n-9\n10\nempty\nclosed\nnil\n17\n"
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("optional consumers: got %q, want %q", got, want)
	}
}
