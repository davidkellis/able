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

const openFieldsLeftOut = "was compiled without access to fields by name"

func jarClassesContaining(t *testing.T, jar []byte, text string) []string {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(jar), int64(len(jar)))
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, file := range archive.File {
		if !strings.HasSuffix(file.Name, ".class") {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(body, []byte(text)) {
			found = append(found, file.Name)
		}
	}
	return found
}

const openFieldsTypes = `
struct Point { x: i64, y: i64 }
impl Display for Point { fn to_string(self: Self) -> String { "P" } }
`

func TestFieldsByNameAreLeftOutWithoutAUse(t *testing.T) {
	t.Setenv("ABLE_GRAAL_PRUNE", "strict")
	jar := compileDeadCodeProgram(t, openFieldsTypes+"fn main() { print(`${Point { x: 1, y: 2 }}`) }\n")
	if len(jarClassesContaining(t, jar, openFieldsLeftOut)) == 0 {
		t.Fatal("the struct classes still have access to fields by name")
	}
	if out := runJarBytes(t, jar); out != "P\n" {
		t.Fatalf("output %q", out)
	}
}

// Both programs reach the fields of a struct by name: through a pattern on an
// open value, and through runtime-defined code.
func TestFieldsByNameAreKeptWithAUse(t *testing.T) {
	for name, test := range map[string]struct{ source, want string }{
		"pattern": {openFieldsTypes + `
fn sum(value: Display) -> i64 {
  value match { case { x: i64, y: i64 } => x + y, case _ => -1 }
}
fn main() { print(sum(Point { x: 1, y: 2 })); print(sum(7)) }
`, "3\n-1\n"},
		"dynamic code": {openFieldsTypes + `
fn main() {
  added := dyn.def_package("field_names")!.def("fn sum(p) { p.x + p.y }")
  dynimport field_names.{sum}
  print(sum(Point { x: 1, y: 2 }))
}
`, "3\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("ABLE_GRAAL_PRUNE", "strict")
			jar := compileDeadCodeProgram(t, test.source)
			if left := jarClassesContaining(t, jar, openFieldsLeftOut); len(left) != 0 {
				t.Fatalf("no access to fields by name in %v", left)
			}
			if out := runJarBytes(t, jar); out != test.want {
				t.Fatalf("output %q, want %q", out, test.want)
			}
		})
	}
}

func runJarBytes(t *testing.T, jar []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "main.jar")
	if err := os.WriteFile(path, jar, 0o644); err != nil {
		t.Fatal(err)
	}
	return runJar(t, graalJava(t), path)
}
