package graal

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

// These programs use no dynamic code, so a native executable may be made of
// them although a value's type is not written anywhere or known only by its
// absence.
func TestProgramsWithoutDynamicCodeAreClosed(t *testing.T) {
	for name, source := range map[string]string{
		"nil test of a raw channel's value": `fn main() { c := __able_channel_new(2); __able_channel_send(c, 1); print(__able_channel_receive(c) == nil) }`,
		"nil test of an error's value": `struct Bad {}
impl Error for Bad { fn message(self: Self) -> String { "bad" } }
fn main() { do { raise Bad {} } rescue { case e => print(nil != e.value) } }`,
		"fields after the clause for errors": `struct A {}
struct B {}
union K = A | B
struct Token { kind: K }
fn show(token: !Token) -> i64 { token match { case e: Error => 0, case { kind } => kind match { case _: A => 1, case _ => 2 } } }
fn main() { print(show(Token { kind: A {} })) }`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "main.able")
			if err := os.WriteFile(path, []byte("package main\n"+source+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if code := Run([]string{"-quiet", "-o", path + ".jar", path}); code != 0 || !closedJar {
				t.Fatalf("exit %d, closed %v", code, closedJar)
			}
		})
	}
}

// A program without code loaded at run time does not carry the support for it,
// whatever it reports about errors nobody handled.
func TestClosedProgramsLeaveOutRunTimeCodeSupport(t *testing.T) {
	failure := `struct Low {}
impl Error for Low { fn message(self: Self) -> String { "disk" } }
struct Load { why: Error }
impl Error for Load { fn message(self: Self) -> String { "load" } fn cause(self: Self) -> ?Error { self.why } }
`
	for name, source := range map[string]string{
		"text":            `fn main() -> void { print("hi") }`,
		"raised error":    failure + `fn main() -> void { raise Load { why: Low {} } }`,
		"returned error":  failure + `fn main() -> !void { Load { why: Low {} } }`,
		"value with text": "struct Node { name: String, next: ?Node }\n" + `fn main() -> void { print(Node { name: "a", next: nil }) }`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "main.able")
			if err := os.WriteFile(path, []byte("package main\n"+source+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if code := Run([]string{"-quiet", "-o", path + ".jar", path}); code != 0 || !closedJar {
				t.Fatalf("exit %d, closed %v", code, closedJar)
			}
			archive, err := zip.OpenReader(path + ".jar")
			if err != nil {
				t.Fatal(err)
			}
			defer archive.Close()
			for _, entry := range archive.File {
				switch entry.Name {
				case "able/prog/Dyn.class", "able/prog/OpenCalls.class", "able/prog/DynReferences.class":
					t.Errorf("the jar holds %s", entry.Name)
				}
			}
		})
	}
}
