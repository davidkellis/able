package graal

import "testing"

func TestPlaceholderExpressionFormsSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/07_06_placeholder_expression_forms/main.able",
		"true\nfalse\n-3\n8\na!\nhi bo\n3\n2\n7\nshow 3\ntrue\nfalse\n2\n")
}

// An argument whose parameter expects a function is its own placeholder
// boundary (spec 7.6.3), for methods as well as free functions.
func TestPlaceholderArgumentBoundaries(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, row := range []struct{ name, source, want string }{
		{"method", "struct Box { items: Array i32 }\nmethods Box {\n  fn count(self: Self, keep: i32 -> bool) -> i32 {\n    n := 0\n    for item in self.items { if keep(item) { n = n + 1 } }\n    n\n  }\n}\nfn main() {\n  box := Box { items: [1, 5, 9] }\n  print(box.count(@ > 4))\n  print(box.count(@ == 5))\n}\n", "2\n1\n"},
		{"interpolation", "fn apply(f: i32 -> String, v: i32) -> String { f(v) }\nfn main() { print(apply(`n=${@}`, 4)) }\n", "n=4\n"},
		{"cast", "fn main() {\n  to_f := @ as f64\n  print(to_f(3) / 2.0)\n}\n", "1.5\n"},
		{"comparison_order", "fn main() {\n  limit: i64 := 4\n  below := limit > @\n  print(below(3))\n  print(below(9))\n}\n", "true\nfalse\n"},
	} {
		t.Run(row.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, "placeholder_forms.able", row.source)); got != row.want {
				t.Fatalf("got %q, want %q", got, row.want)
			}
		})
	}
}
