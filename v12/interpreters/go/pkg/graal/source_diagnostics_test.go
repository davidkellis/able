package graal

import (
	"strings"
	"testing"
)

// Every error in the program that the compiler finds itself reads like one of
// the source checker's: it names a file, a line and a column.
func TestCompileErrorsNameTheirPlace(t *testing.T) {
	for _, test := range []struct{ source, want string }{
		{"struct P { x: i32 }\n  derive Display for P\nfn main() {}", "typechecker: errors.able:2:3 Display is not derivable"},
		{"struct Box T { v: T }\nmethods Box T { fn tag() -> i32 { 1 } }\nfn main() -> void {\n  print(Box.tag())\n}", "typechecker: errors.able:4:9 cannot infer type parameter T of Box"},
		{"fn mk<T>() -> i32 { 3 }\nfn main() -> void { mk() }", "typechecker: errors.able:2:21 cannot infer type argument T of this call to mk"},
	} {
		_, err := compileSource("errors.able", []byte(test.source))
		if err == nil {
			t.Errorf("%q compiled", test.source)
		} else if got := describeCompileFailure(err); !strings.HasPrefix(got, test.want) {
			t.Errorf("%q: got %q, want %q", test.source, got, test.want)
		}
	}
}
