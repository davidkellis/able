package graal

import (
	"os"
	"path/filepath"
	"testing"

	"able/interpreter-go/pkg/testcli"
)

func runGapSource(t *testing.T, source, want string) {
	t.Helper()
	dir := t.TempDir()
	entry := filepath.Join(dir, "main.able")
	if err := os.WriteFile(entry, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, want)
}

// Spec 5.1.2: the determining use passes a local declared after the
// constructor call; the checker's later-use type is followed.
func TestLaterUseTypeFollowsTheChecker(t *testing.T) {
	runGapSource(t, `struct Bucket T { items: Array T }
methods Bucket T {
  fn new() -> Bucket T { Bucket { items: [] } }
  fn #add(value: T) -> void { #items.push(value) }
}
fn main() {
  bucket := Bucket.new()
  value := 7_i32
  loop {
    bucket.add(value)
    break
  }
  print(bucket.items.read_slot(0))
}
`, "7\n")
}

// The bool expected by check's parameter is the comparison's type, not the
// type argument of the generic call that is its operand.
func TestComparisonOperandIgnoresTheExpectedBool(t *testing.T) {
	runGapSource(t, `import able.collections.hash_map.{HashMap}
fn check(condition: bool) -> void { print(condition) }
fn main() -> void {
  map := HashMap.new()
  map.set(3, 9)
  check(map.keys().fold(0) { acc, key => acc + key } == 3)
}
`, "true\n")
}

// `impl Iterable T for Iterator T` makes iterator literals and structs
// implementing Iterator usable as Iterable: as arguments, for type-argument
// inference and as receivers of Iterable methods.
func TestIteratorValuesAreIterableThroughTheBlanketImpl(t *testing.T) {
	runGapSource(t, `import able.core.iteration.{Iterable, Iterator, IteratorEnd}
import able.collections.array.{Array}
struct Cursor { value: i32, done: bool }
impl Iterator i32 for Cursor {
  fn next(self: Self) -> i32 | IteratorEnd {
    if self.done { return IteratorEnd {} }
    self.done = true
    self.value
  }
}
fn sum(values: Iterable i32) -> i32 {
  n := 0
  for value in values { n = n + value }
  n
}
fn count<T>(values: Iterable T) -> i32 {
  n := 0
  for _value in values { n = n + 1 }
  n
}
fn main() {
  print(sum(Iterator i32 { gen =>
    gen.yield(3)
    gen.yield(4)
  }))
  print(sum(Cursor { value: 5, done: false }))
  print(count(Cursor { value: 5, done: false }))
  iter := Iterator i32 { gen =>
    gen.yield(1)
    gen.yield(2)
  }
  collected := iter.collect<Array i32>()
  print(collected.len())
}
`, "7\n5\n1\n2\n")
}

// A methods-block function whose first parameter is named self is an
// instance method even when it is typed with the target type, as in the
// interpreters; a field of the same name does not hide it.
func TestSelfNamedFirstParameterIsAnInstanceMethod(t *testing.T) {
	runGapSource(t, `struct Options { enabled: bool }
methods Options {
  fn enabled(self: Options) -> Options { Options { enabled: true } }
  fn flip(self: Options) -> bool { !self.enabled }
}
fn options() -> Options { Options { enabled: false } }
fn main() {
  print(options().enabled().enabled)
  print(options().flip())
}
`, "true\ntrue\n")
}

// A test package is loaded by the generated runner without being imported.
// Stdlib generic code it instantiates (Enumerable.drop needs Default for
// List) still sees the stdlib implementations that package reaches.
func TestTestPackagesReachStdlibImplementations(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "x.test.able")
	source := `package gap_visibility
import able.spec.*
import able.collections.list.{List}
fn helper() -> i32 { List.from([1, 2, 3]).drop(1).len() }
describe("d") { suite =>
  suite.it("t") { _ctx => expect(helper()).to(eq(2)) }
}
`
	if err := os.WriteFile(file, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	previous := compilerIncludeTests
	compilerIncludeTests = true
	defer func() { compilerIncludeTests = previous }()
	if _, _, err := compileTestCommand(testcli.Config{}, []string{file}, work); err != nil {
		t.Fatal(err)
	}
}
