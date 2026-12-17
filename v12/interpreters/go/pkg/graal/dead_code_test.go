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

const deadCodeSource = `
struct Point { x: i32 }
struct Ghost { y: i32 }

impl Display for Point {
  fn to_string(self: Self) -> String { "P" }
}

interface Shape for T {
  fn area_dce(self: Self) -> i32;
  fn perimeter_dce(self: Self) -> i32;
}

interface Make for T {
  fn make_dce() -> Self;
}

impl Shape for Point {
  fn area_dce(self: Self) -> i32 { self.x + 1 }
  fn perimeter_dce(self: Self) -> i32 { self.x + 2 }
}

impl Make for Point {
  fn make_dce() -> Self { Point { x: 0 } }
}

impl Shape for Ghost {
  fn area_dce(self: Self) -> i32 { self.y + 3 }
  fn perimeter_dce(self: Self) -> i32 { self.y + 4 }
}

fn helper_never_called_dce() -> i32 { 41 }
fn helper_called_dce() -> i32 { 1 }

fn main() {
  p := Point.make_dce()
  print(` + "`${p} ${p.area_dce()} ${helper_called_dce()}`" + `)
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
	for _, kept := range []string{"helper_called_dce", "Point_area_dce", "Point_make_dce", "Point_to_string"} {
		if !strings.Contains(program, kept) {
			t.Errorf("Program lost reachable %s", kept)
		}
	}
	// Nothing names Ghost, so it has no values and its methods go.
	for _, dropped := range []string{"helper_never_called_dce", "Point_perimeter_dce", "Ghost_area_dce", "Ghost_perimeter_dce"} {
		if strings.Contains(program, dropped) {
			t.Errorf("Program still lowers unreachable %s", dropped)
		}
	}
	path := filepath.Join(t.TempDir(), "dce.jar")
	if err := os.WriteFile(path, jar, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "P 1 1\n" {
		t.Fatalf("output %q", got)
	}
}

func TestDeadCodePruningKnobLowersEverything(t *testing.T) {
	t.Setenv("ABLE_GRAAL_PRUNE", "off")
	jar := compileDeadCodeProgram(t, deadCodeSource)
	program := string(programClassBytes(t, jar))
	for _, kept := range []string{"helper_never_called_dce", "Point_perimeter_dce", "Ghost_area_dce"} {
		if !strings.Contains(program, kept) {
			t.Errorf("ABLE_GRAAL_PRUNE=off dropped %s", kept)
		}
	}
}

func TestDeadCodePlanKeepsDynamicProgramsWhole(t *testing.T) {
	t.Setenv("ABLE_GRAAL_PRUNE", "strict")
	jar := compileDeadCodeProgram(t, `
fn helper_never_called_dce() -> i32 { 41 }
fn main() -> !void {
  value := dyn.eval("1 + 1")!
  print(value)
  void
}
`)
	if !strings.Contains(string(programClassBytes(t, jar)), "helper_never_called_dce") {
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
