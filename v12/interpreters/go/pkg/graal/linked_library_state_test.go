package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const linkedStatePackage = `package shared_state

struct Mark { n: i32 }

fn start() -> i32 { print("init"); 0 }

count := start()
last := Mark { n: 0 }

fn bump() -> i32 { count = count + 1; last = Mark { n: count }; count }
fn peek() -> i32 { count }
fn newest() -> Mark { last }

private fn advance(by: i32) -> i32 { count = count + by; count }
fn skip() -> i32 { advance(10) }
`

// A library package has one set of variables in an execution, also when a
// definition links to one of its functions and lowers another itself.
func TestLinkedLibrariesSharePackageVariables(t *testing.T) {
	root := os.Getenv("ABLE_STDLIB_ROOT")
	if root == "" {
		t.Skip("needs ABLE_STDLIB_ROOT")
	}
	if source := filepath.Join(root, "src"); isDirectory(source) {
		root = source // the variable may name the repository
	}
	compiler := os.Getenv("ABLEGRAAL")
	if compiler == "" {
		compiler = buildAblegraal(t)
	}
	t.Setenv("ABLEGRAAL", compiler)
	library := filepath.Join(t.TempDir(), "src")
	if err := os.CopyFS(library, os.DirFS(root)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(library, "shared_state.able"), []byte(linkedStatePackage), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLE_STDLIB_ROOT", library)
	t.Setenv("ABLE_HOME", t.TempDir()) // no override that names another copy

	const define = `
  dyn.def_package("first")!!.def {
    import able.shared_state.{bump}
    fn one() -> i32 { bump() }
  }!!
  dyn.def_package("second")!!.def {
    import able.shared_state.{bump, peek, newest}
    fn two() -> String { n := bump(); ` + "`${n} ${peek()} ${newest().n}`" + ` }
  }!!
  dynimport first.{one}
  dynimport second.{two}
  print(one()); print(two()); print(one()); print(two())
`
	for _, tc := range []struct{ name, source, want string }{
		{"definitions", "fn main() -> void {" + define + "}\n",
			"init\n1\n2 2 2\n3\n4 4 4\n"},
		{"static_program", "import able.shared_state.{peek}\nfn main() -> void {\n  print(peek())" + define + "  print(peek())\n}\n",
			"init\n0\n1\n2 2 2\n3\n4 4 4\n4\n"},
		// Loaded as runtime source, the package has variables of its own; its
		// private function must not be linked into a program that uses the others.
		{"dynamic_package", `fn main() -> void {
  dynimport able.shared_state.{skip}
  print(skip())
  dyn.def_package("second")!!.def {
    import able.shared_state.{skip::jump, peek}
    fn two() -> String { n := jump(); ` + "`${n} ${peek()}`" + ` }
  }!!
  dynimport second.{two}
  print(two()); print(skip()); print(two())
}
`, "init\n10\ninit\n10 10\n20\n20 20\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			entry := filepath.Join(dir, "main.able")
			if err := os.WriteFile(entry, []byte(tc.source), 0o644); err != nil {
				t.Fatal(err)
			}
			jar := filepath.Join(dir, "main.jar")
			if code := Run([]string{"-quiet", "-typecheck", "off", "-o", jar, entry}); code != 0 {
				t.Fatalf("exit %d", code)
			}
			if got := runJar(t, graalJava(t), jar); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	// The first case is only a test of linking if bump is linked.
	dir := t.TempDir()
	compile := func(name, source string, flags ...string) (string, []byte) {
		t.Helper()
		input, output := filepath.Join(dir, name+".able"), filepath.Join(dir, name+".jar")
		if err := os.WriteFile(input, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		args := append([]string{"-quiet", "-dynamic-source", "-context-entry", input, "-o", output}, flags...)
		if code := Run(append(args, input)); code != 0 {
			t.Fatalf("%s: exit %d", name, code)
		}
		jar, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		return output, jar
	}
	first, _ := compile("first", "import able.shared_state.{bump}\nfn one() -> i32 { bump() }\n")
	_, second := compile("second", "import able.shared_state.{bump, peek}\nfn two() -> i32 { bump() + peek() }\n", "-linked-library", first)
	linked := map[string]bool{}
	for _, line := range strings.Split(jarEntry(t, second, lateBodiesPath), "\n") {
		if row := strings.Split(line, "\t"); len(row) == 4 {
			linked[row[1]] = row[3] == "linked"
		}
	}
	if !linked["bump"] || linked["peek"] {
		t.Errorf("bump linked: %v, peek linked: %v", linked["bump"], linked["peek"])
	}
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
