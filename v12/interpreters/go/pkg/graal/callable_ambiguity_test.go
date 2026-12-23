package graal

import (
	"strings"
	"testing"
)

func TestAmbiguityNamesCandidatesAndCallLine(t *testing.T) {
	const shapes = `struct P { x: i32 }
interface Sh { fn show(self: Self) -> i32 }
impl Sh for P { fn show(self: Self) -> i32 { 1 } }
fn show(p: P) -> i32 { 2 }
`
	for _, test := range []struct{ name, source, want string }{
		{"function", "fn f<T>(a: T, b: i32) -> i32 { 1 }\nfn f<T>(a: i32, b: T) -> i32 { 2 }\nfn main() {\n  print(f(1, 2))\n}",
			".able:4:9: ambiguous overload; candidates: f<T>(T, i32) -> i32, f<T>(i32, T) -> i32"},
		{"member", shapes + "fn main() {\n  p := P { x: 4 }\n  print(p.show())\n}",
			".able:7:9: ambiguous overload; candidates: Sh.show(Self) -> i32, show(P) -> i32"},
		{"member_in_lambda", shapes + "fn main() {\n  f := { p: P =>\n    p.show() }\n  print(f(P { x: 4 }))\n}",
			".able:7:5: ambiguous overload; candidates: Sh.show(Self) -> i32, show(P) -> i32"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := compileSource(test.name+".able", []byte(test.source))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want %s", err, test.want)
			}
		})
	}
}

func TestMethodShorthandNeedsMethodsBlock(t *testing.T) {
	for _, source := range []string{"fn #a() -> i32 { 1 }\nfn main() {}", "fn main() {\n  fn #a() -> i32 { 1 } }"} {
		if _, err := compileSource("shorthand.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "'fn #a' is only allowed") {
			t.Fatalf("accepted misplaced shorthand: %v", err)
		}
	}
}
