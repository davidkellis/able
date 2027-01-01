package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

func TestCallUsingChecksSelectedObligations(t *testing.T) {
	const declarations = `
interface Rank { fn rank(self: Self) -> i32; }
struct Item { value: i32 }
ByItem = impl Rank for Item { fn rank(self: Self) -> i32 { self.value } }
Another = impl Rank for Item { fn rank(self: Self) -> i32 { 8 } }
Delegating = impl<T> Rank for T where T: Rank { fn rank(self: Self) -> i32 { 9 } }
struct Box T { value: T }
impl Rank for Box T where T: Rank { fn rank(self: Self) -> i32 { self.value.rank() } }
fn score<T: Rank>(value: T) -> i32 { value.rank() }
fn plain(value: i32) -> i32 { value }
fn prefer(value: Item) -> i32 { value.value }
fn prefer<T: Rank>(value: T) -> i32 { value.rank() }
`
	tests := []struct {
		name string
		call string
		want string
	}{
		{name: "direct", call: "score(Item { value: 4 }) using ByItem"},
		{name: "transitive", call: "score(Box Item { value: Item { value: 4 } }) using ByItem"},
		{name: "unused", call: "plain(4) using ByItem", want: "is not used by this call"},
		{name: "overload chosen without using", call: "prefer(Item { value: 4 }) using ByItem", want: "is not used by this call"},
		{name: "unknown", call: "score(Item { value: 4 }) using Missing", want: "does not name a visible implementation"},
		{name: "overlap", call: "score(Item { value: 4 }) using ByItem, Another", want: "ByItem and Another both implement Rank for Item"},
		{name: "self dependency", call: "score(Item { value: 4 }) using Delegating", want: "Delegating selected by using requires Item"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte(declarations + "fn main() -> i32 { " + test.call + " }\n"))
			if err != nil {
				t.Fatal(err)
			}
			diags, err := New().CheckModule(module)
			if err != nil {
				t.Fatal(err)
			}
			if test.want == "" {
				if len(diags) != 0 {
					t.Fatalf("unexpected diagnostics: %v", diags)
				}
				return
			}
			if len(diags) != 1 || !strings.Contains(diags[0].Message, test.want) {
				t.Fatalf("expected a diagnostic containing %q, got %v", test.want, diags)
			}
		})
	}
}
