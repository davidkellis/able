package graal

import (
	"strconv"
	"strings"
	"testing"
)

// A type parameter that inference leaves open is named with its call and place,
// never reported as a type that cannot be resolved.
func TestUninferredTypeArgumentDiagnostic(t *testing.T) {
	for _, tc := range []struct{ name, declarations, call, parameter, callee string }{
		{"function", "fn mk<T>(n: i32) -> Array T { [] }", "mk(3)", "T", "mk"},
		{"method", "struct Bx T { v: T }\nmethods Bx A { fn #conv<B>() -> Array B { [] } }", "Bx { v: 1 }.conv()", "B", "conv"},
		{"owner", "struct Bx T { v: T }\nmethods Bx T { fn tag(n: i32) -> i32 { n } }", "Bx.tag(1)", "T", "tag"},
		{"interface", "interface Mk T for S { fn conv<B>(self: Self, x: T) -> Array B }\nimpl Mk i32 for String { fn conv<B>(self: String, x: i32) -> Array B { [] } }", `"a".conv(1)`, "B", "conv"},
		{"bound", "interface Src V for T { fn src(self: Self) -> V }\nstruct S {}\nimpl Src i32 for S { fn src(self: Self) -> i32 { 4 } }\nimpl Src String for S { fn src(self: Self) -> String { \"s\" } }\nfn pull<V, C>(c: C) -> V where C: Src V { c.src() }", "pull(S {})", "V", "pull"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := compileSource("open.able", []byte(tc.declarations+"\nfn main() { print("+tc.call+") }"))
			want := "cannot infer type argument " + tc.parameter + " of this call to " + tc.callee + "; write it explicitly"
			if tc.name == "owner" { // the type before the dot takes the argument
				want = "cannot infer type parameter T of Bx: nothing in this call of Bx.tag determines it"
			}
			if err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "cannot resolve type") {
				t.Fatalf("expected %q, got %v", want, err)
			}
			place := "open.able:" + strconv.Itoa(strings.Count(tc.declarations, "\n")+2) + ":"
			if rest, ok := strings.CutPrefix(err.Error(), place); !ok || rest[0] < '1' || rest[0] > '9' {
				t.Fatalf("expected a line and column, got %v", err)
			}
		})
	}
}
