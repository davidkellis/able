package graal

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func disassemble(t *testing.T, jar, class string) string {
	t.Helper()
	javap := filepath.Join(filepath.Dir(graalJava(t)), "javap")
	dump, err := exec.Command(javap, "-c", "-p", "-classpath", jar, class).CombinedOutput()
	if err != nil {
		t.Fatalf("javap: %v\n%s", err, dump)
	}
	return string(dump)
}

func TestDeclaredOnceGlobals(t *testing.T) {
	source := `early := (do { late() }) rescue { case _: Error => -1 }
LIMIT: i32 := 41
NAMES: Array String := ["a"]
counter := 0
[LEFT, RIGHT] := [3, 4]
fn late() -> i32 { LIMIT }
fn bump() -> i32 { counter = counter + 1; counter }
fn shadow() -> i32 { LEFT := 9; LEFT }
fn main() {
  print(early); print(late()); bump(); bump(); print(bump())
  NAMES.push("b"); print(NAMES.len()); print(shadow()); print(LEFT + RIGHT)
}`
	jar := compileJar(t, "declared_once.able", source)
	if got := runJar(t, graalJava(t), jar); got != "-1\n41\n3\n2\n9\n7\n" {
		t.Fatalf("package variables: %q", got)
	}
	if dump := disassemble(t, jar, programClass); !strings.Contains(dump, ":constant:()J") || !strings.Contains(dump, ":read:()J") {
		t.Fatal("expected one constant and one ordinary package variable")
	}
}

// Code added at run time may assign a variable that the package's own source
// never does; reads already linked to the constant must see it.
func TestDeclaredOnceGlobalAssignedAtRunTime(t *testing.T) {
	entry := sourcePackageEntry(t, `dynimport sourced.state.{current}
fn main() {
  print(current());print(current())
  p:=dyn.package("sourced.state")!
  p.def("fn write()->i64 {value=23_i64;value}")!
  print(current())
  dynimport sourced.state.{write}
  print(write());print(current())
}`, map[string]string{
		"state.able": "package state\nvalue:i64:=7_i64\nfn current()->i64 {value}",
	})
	runImplementationEntry(t, entry, "7\n7\n7\n23\n23\n")
}
