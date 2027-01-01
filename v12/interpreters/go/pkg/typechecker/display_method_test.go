package typechecker

import (
	"strings"
	"testing"
)

func TestWarnsAtTextMethodWithoutDisplay(t *testing.T) {
	diags := checkLiteralSource(t, `
interface Display for T { fn to_string(self: Self) -> String }
struct Cat { n: i32 }
methods Cat { fn to_string(self: Self) -> String { "cat" } }
struct Box T { v: T }
methods Box T { fn #to_string() -> String { "box" } }
struct Dog { n: i32 }
methods Dog { fn to_string(self: Self) -> String { "dog" } }
impl Display for Dog { fn to_string(self: Self) -> String { "Dog" } }
struct Pig { n: i32 }
methods Pig { fn to_string(self: Self, width: i32) -> String { "pig" } }
struct Cow { n: i32 }
methods Cow { fn to_string() -> String { "cow" } }
struct Hen { n: i32 }
methods Hen { fn to_string(self: Self) -> i32 { 1 } }
`)
	var got []string
	for _, diag := range diags {
		if diag.Severity != SeverityWarning {
			t.Errorf("unexpected error: %s", diag.Message)
			continue
		}
		_, advice, _ := strings.Cut(diag.Message, "; ")
		got = append(got, advice)
	}
	want := "write `impl Display for Cat`|write `impl Display for Box T`"
	if text := strings.Join(got, "|"); text != want {
		t.Fatalf("warnings = %s, want %s", text, want)
	}
}
