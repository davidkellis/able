package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModuleGlobals(t *testing.T) {
	cases := []struct{ name, source, want string }{
		{"values", `
value:i64 := 3
label := "module"
items := [1,2,3]
fn bump()->i64 { value += 2; value }
fn main() {
  print(value); print(label); print(bump()); print(value)
  items[1] = 9; print(items[1])
  do { value := "local"; print(value) }
  print(value)
}`, "3\nmodule\n5\n5\n9\nlocal\n5\n"},
		{"ordered", `
first := start()
second := first + 2
print("initialized")
fn start()->i32 { print("first"); 5 }
fn main() { print(second); print(first) }
`, "first\ninitialized\n7\n5\n"},
		{"capture", `
value := 1
callback := { => value += 1; value }
fn main() { print(callback()); value = 9; print(callback()); print(value) }
`, "2\n10\n10\n"},
		{"generic", `
value := 3_i8
other := 4_i64
answer := identity(value)
fn identity<T>(value:T)->T { value }
fn main() {
  print(answer match {case n:i8=>"i8",case _=>"wrong"})
  print(identity(other) match {case n:i64=>"i64",case _=>"wrong"})
}
`, "i8\ni64\n"},
		{"spawn", `
value:i64 := 3
result := start()
task := spawn read()
fn read()->i64 { value + 1 }
fn start()->i64 { task := spawn read(); task.value()!! }
fn main() { print(result); print(task.value()); print(task.value()) }
`, "4\n4\n4\n"},
		{"patterns", `
struct Pair { a:i32, b:String }
[first, second] := [1,2]
[first, third] := [4,5]
Pair {a, b} := Pair {a:3, b:"text"}
fn main() { print(first); print(second); print(third); print(a); print(b) }
`, "4\n2\n5\n3\ntext\n"},
		{"before_declaration", `
first := read_later() rescue {case err:Error=>do {print(err.message()); 0}}
later := 7
fn read_later()->i32 { later }
fn main() { print(later) }
`, "Undefined variable 'later': its declaration has not run yet\n7\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, tc.name+".able", tc.source)); got != tc.want {
				t.Fatalf("output %q, want %q", got, tc.want)
			}
		})
	}
}

func TestImportedGlobalReadOnly(t *testing.T) {
	for _, update := range []string{"count = 3", "count += 1", "values.count = 3"} {
		t.Run(update, func(t *testing.T) {
			root := t.TempDir()
			files := map[string]string{"package.yml": "name: demo\n", "values.able": "package values\ncount := 1\n",
				"main.able": "package main\nimport demo.values\nimport demo.values.{count}\nfn main() { " + update + " }\n"}
			for name, source := range files {
				if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := compileFile(filepath.Join(root, "main.able")); err == nil || !strings.Contains(err.Error(), "read-only") {
				t.Fatalf("import update: %v", err)
			}
		})
	}
}

func TestDynamicModuleInitialization(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
  pkg := dyn.def_package("initialized.demo")!
  pkg.def("value:i64 := start()
fn start()->i64 {print(\"initialized\"); 7}
fn read(n:i64)->i64 {value+n}")!
  dynimport initialized.demo.{read}
  print(read(1)); print(read(2))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_globals.able", source)); got != "initialized\n8\n9\n" {
		t.Fatalf("dynamic initialization: %q", got)
	}
}

func TestModuleGlobalsMatchesInterpreter(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping interpreter parity in short mode")
	}
	source := `value:i64 := 3
fn bump()->i64 {value += 2; value}
fn main() { print(value); print(bump()); print(value) }`
	got := runJar(t, graalJava(t), compileJar(t, "global_parity.able", source))
	if want := runReferenceInterpreter(t, source); got != want {
		t.Fatalf("JVM %q, Go %q", got, want)
	}
}

func TestPackageGlobalInitialization(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"package.yml": "name: demo\n",
		"values.able": `package values
count:i64 := init_count()
fn init_count()->i64 { print("dependency initialized"); 4 }
fn bump()->i64 { count += 1; count }
fn main() { print("dependency main") }
`,
		"middle.able": `package middle
import demo.values.{count, bump}
import demo.values
snapshot := count
fn read()->i64 { bump() }
`,
		"main.able": `package main
import demo.values.{count, bump}
import demo.values
import demo.middle.{snapshot, read}
value := bump()
fn main() { print(count); print(snapshot); print(value); print(read()); print(values.count) }
`,
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	jar, err := compileFile(filepath.Join(root, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "globals.jar")
	if err := os.WriteFile(path, jar, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "dependency initialized\n5\n4\n5\n6\n6\n" {
		t.Fatalf("output %q", got)
	}
}
