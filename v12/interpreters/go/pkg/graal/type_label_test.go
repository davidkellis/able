package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A mismatch names type arguments, and where a type is declared when the
// expected and actual types have the same name.
func TestTypeMismatchNamesDistinguishTypes(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"main.able": `package main
import collisions.other.{Point::Far,open}
struct Point {x:i32}
struct Cell T {value:T}
interface Shown {fn shown(self:Self)->String}
impl Shown for Cell i32 {fn shown(self:Self)->String {"cell"}}
fn message(run:()->void)->String {do {run();"matched"} rescue {case e:Error=>e.message()}}
fn main() {
 cell:=Cell i32 {value:1}
 print(message({=>wrong:Cell i64:=cell;void}))
 shown:Shown:=cell
 print(message({=>wrong:Cell String:=shown;void}))
 far:=Far {x:1}
 print(message({=>near:Point:=far;void}))
 mixed:=open(true)
 print(message({=>near:Point:=mixed;void}))
}`,
		"other.able": `package other
struct Point {x:i32}
fn open(far:bool)->Point|String {if far {Point {x:2}} else {"s"}}`,
	})
	compiled, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "labels.jar")
	if err := os.WriteFile(jar, compiled, 0600); err != nil {
		t.Fatal(err)
	}
	got := runJar(t, graalJava(t), jar)
	lines := strings.Split(strings.TrimSpace(got), "\n")
	const prefix = "Typed pattern mismatch in assignment: expected "
	wants := []string{"Cell i64, got Cell i32", "Cell String, got Cell i32", "Point, got Point (declared in ", "Point, got Point (declared in "}
	if len(lines) != len(wants) {
		t.Fatalf("mismatch messages: %q", got)
	}
	for i, want := range wants {
		if !strings.HasPrefix(lines[i], prefix+want) {
			t.Errorf("message %d: %q, want prefix %q", i, lines[i], prefix+want)
		}
		if i > 1 && !strings.HasSuffix(lines[i], "other.able)") {
			t.Errorf("message %d names no origin: %q", i, lines[i])
		}
	}
}
