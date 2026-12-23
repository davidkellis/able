package typechecker

import "testing"

// Spec 8.1.2 (match?) and 5.4 (declaration else).
func TestOptionalMatchAndDeclarationElse(t *testing.T) {
	prelude := "struct Red\nstruct Green\nunion Color = Red | Green\n"
	for name, source := range map[string]string{
		"optional_match_type": `fn f(c: Color) -> ?String { c match? { case Red => "red" } }`,
		"else_returns":        "fn f(p: Array i32) -> i32 { [a, b] := p else { return 0 }\n a + b }",
		"else_raises":         "fn f(p: Array i32, e: Error) -> i32 { [a] := p else { raise e }\n a }",
		"else_in_loop":        "fn f(ps: Array (Array i32)) -> i32 { t := 0\n for p in ps { [a] := p else { continue }\n t = t + a }\n t }",
		"else_if_both_exit":   "fn f(p: Array i32, q: bool) -> i32 { [a] := p else { if q { return 1 } else { return 2 } }\n a }",
		"else_never_runs":     "fn f(v: ?String) -> ?String { s: ?String := v else { return \"x\" }\n s }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+source); len(diags) != 0 {
				t.Fatalf("unexpected: %v", diags)
			}
		})
	}
	for name, tc := range map[string]struct{ source, want string }{
		"else_completes":   {"fn f(p: Array i32) -> i32 { [a] := p else { print(\"x\") }\n a }", "must not complete normally"},
		"else_if_one_path": {"fn f(p: Array i32, q: bool) -> i32 { [a] := p else { if q { return 1 } }\n a }", "must not complete normally"},
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+tc.source); !diagnosticsContain(diags, tc.want) {
				t.Fatalf("want %q, got %v", tc.want, diags)
			}
		})
	}
}
