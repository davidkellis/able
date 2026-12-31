package graal

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func compileNative(t *testing.T, source string) ([]byte, error) {
	t.Helper()
	nativeImage = true
	t.Cleanup(func() { nativeImage = false })
	path := filepath.Join(t.TempDir(), "app.able")
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	return compileFileUnit(path, path)
}

func TestNativeRefusals(t *testing.T) {
	for name, test := range map[string]struct{ source, want string }{
		"evaluation": {"fn main() {\n  dyn.eval(\"1\")\n}\n", "app.able:2:3 uses dyn.eval, which needs the compiler at run time."},
		"kernel is loaded for it": {"fn main() {\n  high: u32 := 4\n  r := high...5_u64\n  print(r.end)\n  dyn.eval(\"1\")\n}\n",
			"app.able:5:3 uses dyn.eval, which needs the compiler at run time."},
		"open value": {"fn wrap<T>(x: T, k: i32) -> i32 {\n  if k == 0 { 0 } else { 1 + wrap([x], k - 1) }\n}\nfn main() { print(wrap(1, 3)) }\n",
			"app.able:2:30 uses a value whose type is known only at run time."},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := compileNative(t, test.source)
			var refused *notNativeError
			if !errors.As(err, &refused) {
				t.Fatalf("%v, want a refusal", err)
			}
			if !strings.HasSuffix(err.Error(), test.want+"\nA native executable cannot load code. Build without --native.") {
				t.Errorf("%v, want %s", err, test.want)
			}
		})
	}
}

// Code that main does not reach may load code.
func TestNativeIgnoresUnreachedDynamicCode(t *testing.T) {
	jar, err := compileNative(t, `
struct Lost { why: String }
impl Error for Lost {
  fn message(self: Self) -> String { self.why }
  fn cause(self: Self) -> ?Error { nil }
}
struct None {}
fn unused() { dyn.eval("1") }
fn main() -> !void {
  print(same(None {}, None {}))
  raise Lost { why: "key" }
}
`)
	if err != nil {
		t.Fatal(err)
	}
	var listed tracedMetadata
	if err := json.Unmarshal([]byte(jarEntry(t, jar, nativeMetadataPath)), &listed); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"able.prog.S_Lost.message()", "java.lang.Thread$FieldHolder.stackSize"} {
		if !listed.lists(name) {
			t.Errorf("metadata lacks %s", name)
		}
	}
	names := strings.Split(jarEntry(t, jar, nativeFieldlessPath), "\n")
	fieldless := map[string]bool{}
	for _, name := range names {
		fieldless[name] = true
	}
	if !fieldless["able.prog.S_None"] || fieldless["able.prog.S_Lost"] {
		t.Errorf("structs without fields: %v", names)
	}
	if options := jarEntry(t, jar, nativeOptionsPath); !strings.Contains(options, "able.prog.NativeImage") {
		t.Errorf("options %q", options)
	}
}

func TestJavaParameterNames(t *testing.T) {
	got := strings.Join(javaParameterNames("(I[J[[Ljava/lang/String;Lable/prog/A$B;Z)V"), " ")
	if got != "int long[] java.lang.String[][] able.prog.A$B boolean" {
		t.Error(got)
	}
}
