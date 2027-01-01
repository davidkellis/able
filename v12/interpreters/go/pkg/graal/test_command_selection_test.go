package graal

import (
	"path/filepath"
	"strings"
	"testing"
)

func testSelectionWorkspace(t *testing.T, files map[string]string) string {
	t.Helper()
	files["package.yml"] = "name: test_selection\n"
	files["main.able"] = "fn main() -> void {}\n"
	return filepath.Dir(testProfileEntry(t, files))
}

// Tests with the same full name, in one file or in several, all run and are
// reported on their own; so do the hooks of suites with the same name.
func TestGraalTestCommandDuplicateNames(t *testing.T) {
	root := testSelectionWorkspace(t, map[string]string{
		"a.test.able": `import able.spec.*
describe("sum") { s => s.before_all({ _c => print("A") }); s.it("works") { _c => void } }
describe("twice") { s => s.it("same") { _c => void }; s.it("same") { _c => expect(1).to(eq(2)) } }
`,
		"sub/b.test.able": `import able.spec.*
describe("sum") { s => s.before_all({ _c => print("B") }); s.it("works") { _c => expect(1).to(eq(2)) } }
`,
	})
	out, stderr, code := executeTestCommand(t, root)
	if code != 1 {
		t.Fatalf("exit %d: %s\n%s", code, out, stderr)
	}
	for _, want := range []string{"A\nsum works … ok\n", "B\nsum works … FAIL", "twice same … ok\ntwice same … FAIL"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if out = requireTestCommand(t, root, "--list", "--format", "json"); strings.Count(out, `"test_id":"twice::same"`) != 1 || strings.Count(out, `"test_id":"twice::same#2"`) != 1 {
		t.Errorf("test ids: %s", out)
	}
}

func TestGraalTestCommandSelection(t *testing.T) {
	root := testSelectionWorkspace(t, map[string]string{
		"a.test.able":     "import able.spec.*\ndescribe(\"top\") { s => s.context(\"inner\") { i => i.it(\"nested\") { _c => void } } }\n",
		"b.test.able":     "import able.spec.*\ndescribe(\"sibling\") { s => s.module_path(\"label\"); s.it(\"b\") { _c => void } }\n",
		"sub/c.spec.able": "import able.spec.*\ndescribe(\"below\") { s => s.it(\"c\") { _c => void } }\n",
	})
	path := func(name string) string { return filepath.Join(root, name) }
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"--path", path("sub")}, "below c … ok\n"},
		{[]string{"--path", path("sub/c.spec.able"), "--path", path("b.test.able")}, "sibling b … ok\nbelow c … ok\n"},
		{[]string{"--exclude-path", path("sub"), "--exclude-path", path("b.test.able")}, "top inner nested … ok\n"},
		{[]string{"--name", "er nes"}, "top inner nested … ok\n"},
		{[]string{"--exclude-name", "nested", "--exclude-name", "below"}, "sibling b … ok\n"},
	} {
		if out := requireTestCommand(t, root, test.args...); out != test.want {
			t.Errorf("%v: %q, want %q", test.args, out, test.want)
		}
	}
	for _, args := range [][]string{{"--name", "absent"}, {"--name", "absent", "--list"}, {"--path", path("main.able")}} {
		out, stderr, code := executeTestCommand(t, root, args...)
		if code != 3 || out != "" || stderr != "able test: no tests match the filters (--allow-empty accepts that)\n" {
			t.Errorf("%v: exit %d, %q, %q", args, code, out, stderr)
		}
	}
	if out, stderr, code := executeTestCommand(t, root, "--name", "absent", "--allow-empty"); code != 0 || out != "" || stderr != "able test: no tests match the filters\n" {
		t.Errorf("--allow-empty: exit %d, %q, %q", code, out, stderr)
	}
	if _, stderr, code := executeTestCommand(t, root, "--path", path("absent")); code != 2 || !strings.Contains(stderr, "no such test file or directory") {
		t.Errorf("missing path: exit %d, %q", code, stderr)
	}
	// A test file named as the target runs without its package's other tests.
	out, stderr, code := executeTestCommand(t, path("b.test.able"))
	if code != 0 || out != "sibling b … ok\n" {
		t.Errorf("file target: exit %d, %q, %q", code, out, stderr)
	}
}
