package graal

import "testing"

// Errors only the compiler finds print as the checker's do, at the written
// operation.
func TestCompileFailuresNameTheirPosition(t *testing.T) {
	for name, test := range map[string]struct{ source, want string }{
		"piped placeholder":  {"fn main() -> void {\n  print(\"a\" |> (@ + 1))\n}", "typechecker: position.able:2:16 '+' has no implementation for String and i32"},
		"called placeholder": {"fn main() -> void {\n  print((@ + @2)(\"a\", 1))\n}", "typechecker: position.able:2:9 '+' has no implementation for String and i32"},
		"type parameter":     {"fn mk<T>() -> Array T { [] }\nfn main() -> void {\n  mk()\n}", "typechecker: position.able:3:3 cannot infer type argument T of this call to mk; write it explicitly, as in mk<...>(...)"},
		"empty iterator":     {"fn main() -> void {\n  it := Iterator { g => g.stop() }\n}", "typechecker: position.able:2:9 cannot infer the element type of this iterator, which yields nothing; write `Iterator T { ... }`"},
		"repeated parameter": {"fn g(x: i32, x: i32) -> i32 { x }\nfn main() -> void { print(g(1, 2)) }", "typechecker: position.able:1:14 parameter 'x' is declared twice"},
	} {
		_, err := compileSource("position.able", []byte(test.source))
		if err == nil || describeCompileFailure(err) != test.want {
			t.Errorf("%s: got %v, want %s", name, err, test.want)
		}
	}
}
