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

// The program's own code is lowered whole; the stdlib only where reached.
// string_to_bytes is reached, split (and its string_split_fallback helper)
// is not.
const deadCodeSource = `
import able.io

struct Point { x: i32 }

impl Display for Point {
  fn to_string(self: Self) -> String { "P" }
}

fn helper_never_called_dce() -> i32 { 41 }

fn main() {
  p := Point { x: 1 }
  print(` + "`${p} ${io.string_to_bytes(\"ab\").len()}`" + `)
}
`

func compileDeadCodeProgram(t *testing.T, source string) []byte {
	t.Helper()
	testCompilerEnvironment(t)
	path := filepath.Join(t.TempDir(), "main.able")
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	jar, err := compileFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return jar
}

func programClassBytes(t *testing.T, jar []byte) []byte {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(jar), int64(len(jar)))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range archive.File {
		if file.Name == programClass+".class" {
			reader, err := file.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			body, err := io.ReadAll(reader)
			if err != nil {
				t.Fatal(err)
			}
			return body
		}
	}
	t.Fatal("jar has no Program class")
	return nil
}

func TestDeadCodePruningLowersOnlyReachableBodies(t *testing.T) {
	t.Setenv("ABLE_GRAAL_PRUNE", "strict")
	jar := compileDeadCodeProgram(t, deadCodeSource)
	program := string(programClassBytes(t, jar))
	for _, kept := range []string{"helper_never_called_dce", "string_to_bytes", "Point_to_string"} {
		if !strings.Contains(program, kept) {
			t.Errorf("Program lost %s", kept)
		}
	}
	if strings.Contains(program, "string_split_fallback") {
		t.Error("Program still lowers the unreachable string_split_fallback")
	}
	path := filepath.Join(t.TempDir(), "dce.jar")
	if err := os.WriteFile(path, jar, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "P 2\n" {
		t.Fatalf("output %q", got)
	}
}

func TestDeadCodePruningKnobLowersEverything(t *testing.T) {
	t.Setenv("ABLE_GRAAL_PRUNE", "off")
	jar := compileDeadCodeProgram(t, deadCodeSource)
	if !strings.Contains(string(programClassBytes(t, jar)), "string_split_fallback") {
		t.Error("ABLE_GRAAL_PRUNE=off dropped string_split_fallback")
	}
}

func TestDeadCodePlanKeepsDynamicProgramsWhole(t *testing.T) {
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
	if !strings.Contains(string(programClassBytes(t, jar)), "string_split_fallback") {
		t.Fatal("a program that uses dyn was pruned")
	}
}

func TestDeadCodeMissFallsBackToFullLowering(t *testing.T) {
	t.Setenv("ABLE_GRAAL_PRUNE", "")
	var modes []bool
	body, err := withDeadCodeFallback(func() ([]byte, error) {
		modes = append(modes, deadCodeDisabled)
		if !deadCodeDisabled {
			return nil, &deadCodeMissError{names: []string{"f"}}
		}
		return []byte("full"), nil
	})
	if err != nil || string(body) != "full" || len(modes) != 2 || modes[0] || !modes[1] || deadCodeDisabled {
		t.Fatalf("fallback: body %q err %v modes %v disabled %v", body, err, modes, deadCodeDisabled)
	}
	t.Setenv("ABLE_GRAAL_PRUNE", "strict")
	if _, err := withDeadCodeFallback(func() ([]byte, error) {
		return nil, &deadCodeMissError{names: []string{"f"}}
	}); err == nil || !strings.Contains(err.Error(), "dropped functions") {
		t.Fatalf("strict mode did not report the miss: %v", err)
	}
}
