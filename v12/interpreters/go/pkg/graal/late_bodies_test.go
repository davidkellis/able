package graal

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func jarEntry(t *testing.T, jar []byte, name string) string {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(jar), int64(len(jar)))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range archive.File {
		if file.Name != name {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		body, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	return ""
}

func TestLateBodiesKeepEntriesForDynamicCode(t *testing.T) {
	t.Setenv("ABLE_GRAAL_PRUNE", "strict")
	jar := compileDeadCodeProgram(t, `
import able.io
fn main() -> !void {
  print(io.string_to_bytes("ab").len())
  value := dyn.eval("1 + 1")!
  print(value)
  void
}
`)
	entries := jarEntry(t, jar, lateBodiesPath)
	if !strings.Contains(entries, "\tstring_split_fallback\t") {
		t.Error("the pruned string_split_fallback has no late entry")
	}
	if strings.Contains(entries, "\tstring_to_bytes\t") {
		t.Error("the reachable string_to_bytes was left out")
	}
	if static := compileDeadCodeProgram(t, deadCodeSource); jarEntry(t, static, lateBodiesPath) != "" {
		t.Error("a program without dynamic code has late entries")
	}
}

// Leaving out every library body must not change a program: bodies of generic
// types, iterators over the program's own structs, closures and mutation all
// run from helpers compiled at their first call.
func TestLateBodiesRunLikeCompiledOnes(t *testing.T) {
	source := `
import able.collections.linked_list.{LinkedList}
struct P { a: i32 }
methods P { fn up(self: Self) -> i32 { self.a + 1 } }
fn main() -> void {
  l: LinkedList P = LinkedList.new()
  l.push_back(P { a: 3 })
  l.push_front(P { a: 1 })
  sum := 0
  l.each({ p => sum += p.up() })
  print(sum)
  for p in l { print(p.up()) }
  tasks := [spawn { l.len() }, spawn { l.len() }]
  for task in tasks { print(task.value()!!) }
}
`
	want := "6\n2\n4\n2\n2\n"
	for _, mode := range []string{"strict", "late"} {
		t.Setenv("ABLE_GRAAL_PRUNE", mode)
		path := filepath.Join(t.TempDir(), "late.jar")
		if err := os.WriteFile(path, compileDeadCodeProgram(t, source), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := runJar(t, graalJava(t), path); got != want {
			t.Errorf("mode %s printed %q, want %q", mode, got, want)
		}
	}
}
