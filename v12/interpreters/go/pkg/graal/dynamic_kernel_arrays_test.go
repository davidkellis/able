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

func TestDynamicKernelArraysSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	runImplementationEntry(t, "../../../../fixtures/exec/13_60_dynamic_kernel_arrays/main.able",
		"3\n2\nwrong element type\n40\n3\ntext word\n2\n7\n2\n2\n3\n4\nwrong element type\n40\n3\n4\n")
}

// Anonymous unions of kernel members are named by their members alone, so
// their carriers and arrays join the shared inventory. Declaration-owned
// members keep the nominal proof rules.
func TestKernelInventoryIncludesAnonymousKernelUnions(t *testing.T) {
	openJars(t)
	body, err := compileSource("inventory.able", []byte(`union Named = i64 | String
struct Point { x: i64 }
fn main() {
  a: Array (i64 | String) := [1_i64]
  b: Array (Point | i64) := [1_i64]
  c: Array Named := [1_i64]
  d: Array (Array ?i64) := [[1_i64]]
  e: Array (bool | Array (f64 | String)) := [true]
  print(a.len() + b.len() + c.len() + d.len() + e.len())
}`))
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	var inventory string
	for _, file := range archive.File {
		if file.Name == kernelArrayABIPath {
			reader, err := file.Open()
			if err != nil {
				t.Fatal(err)
			}
			data, _ := io.ReadAll(reader)
			inventory = string(data)
		}
	}
	t.Log(inventory)
	for _, want := range []string{"able.prog.Ui_String_or_i64\t", "able.prog.Array_Ui_String_or_i64\t", "able.prog.Array_Array_", "able.prog.Array_Ui_String_or_f64\t"} {
		if !strings.Contains(inventory, want) {
			t.Fatalf("kernel inventory lacks %q:\n%s", want, inventory)
		}
	}
	for _, reject := range []string{"Point", "Named"} {
		if strings.Contains(inventory, reject) {
			t.Fatalf("kernel inventory shares declaration-owned %q:\n%s", reject, inventory)
		}
	}
}

// User-declared Array elements have no shared representation yet. The
// rejection names that cause, while an ordinary mismatch keeps its message.
func TestDynamicUserElementArrayRejectionNamesCause(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	entry := filepath.Join(t.TempDir(), "main.able")
	source := `fn main() -> !void {
  producer := dyn.def_package("user_arrays.producer")!
  consumer := dyn.def_package("user_arrays.consumer")!
  consumer.def("dynimport user_arrays.producer.{points, make}
fn shared() -> void { points([make()]) }
fn wrong() -> void { points([\"s\"]) }")!
  producer.def("struct Point { x: i64 }
fn make() -> Point { Point { x: 1_i64 } }
fn points(values: Array Point) -> void { values.push(Point { x: 9_i64 }) }")!
  dynimport user_arrays.consumer.{shared, wrong}
  do { shared() } rescue { case e: Error => print(e.message()) }
  do { wrong() } rescue { case e: Error => print(e.message()) }
  void
}
`
	if err := os.WriteFile(entry, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, "Parameter type mismatch for 'values': expected Array Point, got Array (a dynamic value) "+
		"(arrays of user-defined element types cannot yet cross dynamic packages on the JVM)\n"+
		"Parameter type mismatch for 'values': expected Array Point, got Array String\n")
}
