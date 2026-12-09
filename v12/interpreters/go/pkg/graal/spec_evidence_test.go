package graal

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Generic code that cannot observe a value's evidence is compiled once for
// it: hashed and ordered give the entry's key and value different
// dictionaries, which put, add, Array.push and the Describe impl never use.
func TestSpecializationIgnoresEvidenceTheTemplateCannotUse(t *testing.T) {
	source := `struct Entry K V { key: K, value: V }
struct Bag T { items: Array T }
methods Bag T {
  fn put(self: Self, item: T) -> void { self.items.push(item) }
}
interface Describe { fn describe(self: Self) -> String }
impl Describe for Bag T {
  fn describe(self: Self) -> String { ` + "`bag of ${self.items.len()}`" + ` }
}
fn add<T>(xs: Array T, x: T) -> void { xs.push(x) }
fn hashed<K: Hash + Eq, V>(bag: Bag (Entry K V), xs: Array (Entry K V), key: K, value: V) -> String {
  bag.put(Entry { key: key, value: value })
  add(xs, Entry { key: key, value: value })
  bag.describe()
}
fn ordered<K: Ord, V: Clone>(bag: Bag (Entry K V), xs: Array (Entry K V), key: K, value: V) -> String {
  bag.put(Entry { key: key, value: value.clone() })
  add(xs, Entry { key: key, value: value })
  bag.describe()
}
fn main() -> void {
  bag: Bag (Entry i32 String) := Bag { items: [] }
  xs: Array (Entry i32 String) := []
  bag.put(Entry { key: 1, value: "one" })
  add(xs, Entry { key: 1, value: "one" })
  print(hashed(bag, xs, 2, "two"))
  print(ordered(bag, xs, 3, "three"))
  print(bag.describe())
  print(xs.len())
}`
	compiled, err := compileEntrySource(t, source)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "spec_evidence.jar")
	if err := os.WriteFile(jar, compiled, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "bag of 2\nbag of 3\nbag of 3\n3\n" {
		t.Fatalf("output: %q", got)
	}
	javap := filepath.Join(filepath.Dir(graalJava(t)), "javap")
	dump, err := exec.Command(javap, "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil {
		t.Fatalf("javap: %v\n%s", err, dump)
	}
	method := regexp.MustCompile(`\s(\w+)\(`)
	evidence := regexp.MustCompile(`_dict_[0-9a-f]+`)
	seen := map[string]string{}
	counted := 0
	for _, line := range strings.Split(string(dump), "\n") {
		match := method.FindStringSubmatch(line)
		if match == nil || !strings.Contains(line, "Entry_i32_String") {
			continue
		}
		stem := evidence.ReplaceAllString(match[1], "")
		if prior, ok := seen[stem]; ok {
			t.Errorf("compiled twice for evidence it cannot use:\n  %s\n  %s", prior, match[1])
		}
		seen[stem] = match[1]
		if strings.HasPrefix(stem, "add_") || strings.Contains(stem, "_describe_") || strings.Contains(line, "(able.prog.S_Bag_able_prog_S_Entry_i32_String, able.prog.S_Entry_i32_String)") {
			counted++
		}
	}
	if counted != 3 {
		t.Fatalf("expected add, put and describe once each, found %d:\n%s", counted, dump)
	}
}
