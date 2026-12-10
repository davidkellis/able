package graal

import (
	"os"
	"path/filepath"
	"testing"
)

// Programs whose spec result the Go runtimes do not produce yet, so they
// cannot be shared exec fixtures. Each expected output is derived from the
// spec section named in the case.
var languageGapCases = []compileRunCase{
	{
		// 10.2.6: a derived union Hash hashes a nil member as one fixed value.
		name: "union_nil_member_key",
		src: `import able.collections.hash_map.{HashMap}
union Slot = nil | String
derive Hash for Slot
fn main() {
  s: HashMap Slot i32 := HashMap.new()
  s.set(nil, 0)
  s.set("x", 1)
  s.set(nil, 2)
  print(s.get(nil))
  print(s.get("x"))
  print(s.len())
}
`,
		want: "2\n1\n2\n",
	},
	{
		// 8.2.5: a range is a value; it can be returned, annotated and assigned.
		name: "range_values",
		src: `struct Span { r: Range i32 }
fn upto(n: i32) -> Range i32 { 1...n }
fn total(r: Range i32) -> i32 {
  t := 0
  for i in r { t = t + i }
  t
}
fn main() {
  r: Range i32 := 2..3
  print(total(r))
  print(total(upto(4)))
  s := Span { r: 1..2 }
  s.r = 10..11
  print(total(s.r))
}
`,
		want: "5\n6\n21\n",
	},
	{
		// 7.6.3: the placeholder argument of map is its own lambda over u8.
		name: "placeholder_map_u8",
		src: `import able.collections.array.*
fn main() {
  xs: Array i32 := [1, 2]
  ys: Array i32 := xs.map(@ * 2)
  print(ys)
  ws: Array u8 := [1_u8, 2_u8]
  print(ws.map(@ + 1_u8))
}
`,
		want: "[2, 4]\n[2, 3]\n",
	},
}

func TestLanguageGapPrograms(t *testing.T) {
	java := graalJava(t)
	for _, test := range languageGapCases {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			entry := filepath.Join(dir, "main.able")
			if err := os.WriteFile(entry, []byte(test.src), 0o600); err != nil {
				t.Fatal(err)
			}
			jar := filepath.Join(dir, "main.jar")
			if code := Run([]string{"-quiet", "-o", jar, entry}); code != 0 {
				t.Fatalf("compile failed: %d", code)
			}
			if got := runJar(t, java, jar); got != test.want {
				t.Fatalf("output %q, want %q", got, test.want)
			}
		})
	}
}
