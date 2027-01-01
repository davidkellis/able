package parser

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func parseSource(t *testing.T, source string) (*ast.Module, error) {
	t.Helper()
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	return p.ParseModule([]byte(source))
}

func TestRejectedSyntax(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"fn main() { a == b == c }", "do not chain"},
		{"fn main() { a < b < c }", "do not chain"},
		{"fn main() { f(1,) }", "syntax error"},
		{"fn main() { match := 1 }", "syntax error"},
		{"fn f(in: i32) {}", "syntax error"},
		{"fn main() { for as in xs {} }", "syntax error"},
		{"fn main() { package Foo; 1 }", "package statement"},
		{"fn main() { x := Self }", "a type is not a value"},
		{"fn main() { x := (Array i32) }", "a type is not a value"},
		{"fn main() { P { x: f(1), y } := p }", "`field: Type` annotates a field"},
		{"import a.{T.make::mk}\nfn mk() {}", "both imported and declared"},
	} {
		if _, err := parseSource(t, tc.source); err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Errorf("%q: got %v, want an error with %q", tc.source, err, tc.message)
		}
	}
	if _, err := parseSource(t, "fn main() { (a == b) == c\n x.match(1).union(y)\n x as i32 != 3\n (a != b) }"); err != nil {
		t.Error(err)
	}
}

func TestStatementsAreNotMerged(t *testing.T) {
	for _, source := range []string{
		"fn main() { f(1)\n { x => x } }",
		"fn main() { f(1); { x => x } }",
		"fn main() { y := 1\n { x => x } }",
		"fn main() { break; f(1) }",
		"fn main() { { a => f(1); { x => x } }(1); 2 }",
	} {
		module, err := parseSource(t, source)
		if err != nil {
			t.Fatalf("%q: %v", source, err)
		}
		if body := module.Body[0].(*ast.FunctionDefinition).Body.Body; len(body) != 2 {
			t.Errorf("%q: got %d statements, want 2", source, len(body))
		}
	}
}

// `S { mk }` stays a shorthand field: a positional struct rereads it by order.
func TestStaticImportKeepsShorthand(t *testing.T) {
	module, err := parseSource(t, "import a.{T.make::mk}\nfn f() { S { mk } }")
	if err != nil {
		t.Fatal(err)
	}
	field := module.Body[0].(*ast.FunctionDefinition).Body.Body[0].(*ast.StructLiteral).Fields[0]
	if _, ok := field.Value.(*ast.MemberAccessExpression); !ok || !field.IsShorthand {
		t.Errorf("got value %T, shorthand %v", field.Value, field.IsShorthand)
	}
}

// Free uses of an imported `Type.fn` go through the hidden import; bindings of
// the same name shadow it.
func TestStaticImportScopes(t *testing.T) {
	uses := func(source string) int {
		module, err := parseSource(t, "import a.b.{T.make::mk, U.of}\n"+source)
		if err != nil {
			t.Fatalf("%q: %v", source, err)
		}
		count := 0
		ast.Walk(module, func(node ast.Node) bool {
			if member, ok := node.(*ast.MemberAccessExpression); ok {
				if owner, ok := member.Object.(*ast.Identifier); ok && strings.Contains(owner.Name, "$static") {
					count++
				}
			}
			return true
		})
		return count
	}
	for _, tc := range []struct {
		source string
		want   int
	}{
		{"fn f() { mk(1); g(mk); x |> mk; S { mk }; S { mk: mk } }", 5},
		{"fn f() { U.of(1); U.other(1); x.mk }", 1},
		{"fn f(mk: i32) { mk }", 0},
		{"fn f() { mk := mk(1); mk }", 1},
		{"fn f() { g({ mk => mk }); mk }", 1},
		{"fn f() { for mk in mk() { mk } }", 1},
		{"fn f() { v match { case mk if mk > 1 => mk, case { mk::other } => mk } }", 1},
		{"fn f() { if mk := g() { mk } else { mk } }", 1},
		{"fn f() { while [mk, ...r] := g() { mk }; mk }", 1},
		{"fn f() { g() or { mk => mk }; do { fn mk() {}; mk }; mk }", 1},
		{"fn f() { U := 1; U.of(1) }", 0},
		{"interface I for S { fn d(mk: i32) -> i32 { mk } }", 0},
	} {
		if got := uses(tc.source); got != tc.want {
			t.Errorf("%q: %d uses of the import, want %d", tc.source, got, tc.want)
		}
	}
}

// A syntax error says where it is and what it could not read.
func TestSyntaxErrorsNameTheirPlace(t *testing.T) {
	for _, check := range []struct{ source, want string }{
		{"fn main() {\n  a := [1]\n  b := [...a, 2]\n}\n", "parser: syntax error: an array literal takes no `...`; join arrays with `xs.concat(ys)` (line 3, column 3)"},
		{"fn main() {\n  t := spawn 40 + 2\n}\n", "parser: syntax error: `spawn` starts a call or a block: `spawn f(x)` or `spawn do { ... }` (line 2, column 8)"},
		{"fn main() {\n  ts := [spawn { => 3 }]\n}\n", "parser: syntax error: `spawn` starts a call or a block: `spawn f(x)` or `spawn do { ... }` (line 2, column 10)"},
		{"fn main() {\n  t := spawn f(1\n}\n", "parser: syntax error: expected ')' (line 3, column 1)"},
		{"union State = Waiting | Done { value: String }\n", "parser: syntax error: a union lists types; declare `struct Done { ... }` by itself and name it here (line 1, column 25)"},
		{"union State =\n  Waiting\n  | Done { value: String }\n", "parser: syntax error: a union lists types; declare `struct Done { ... }` by itself and name it here (line 3, column 5)"},
		{"fn f(a: i64, b := 3) { a + b }\n", "parser: syntax error: a parameter has no default value; let `b` be a `?T`, which a call may omit at the end, or write a second `fn` without it (line 1, column 14)"},
		{"fn f(a: i64, b: i64 = 3) { a + b }\n", "parser: syntax error: a parameter has no default value; let `b` be a `?T`, which a call may omit at the end, or write a second `fn` without it (line 1, column 14)"},
		{"fn f(s: String) {\n  s match { case \"a\" | \"b\" => 1, case _ => 2 }\n}\n", "parser: syntax error: a pattern has no alternatives with `|`; write a clause for each, or a guard: `case x if x == a || x == b => ...` (line 2, column 22)"},
		{"fn f(a: i64) { a + }\n", "parser: syntax error: near `+ }` (line 1, column 18)"},
		{"union Kind =\n  | String\n  | i32\n", "parser: syntax error: no `|` stands before the first member of a union (line 2, column 3)"},
		{"fn main() {\n  y := x +* 2\n}\n", "parser: syntax error: expected identifier (line 2, column 11)"},
		{"fn main() {\n  c := 'ab'\n}\n", "parser: syntax error: '...' holds one character; a String stands in double quotes (line 2, column 8)"},
		{"fn main() {\n  a := 1\n  x := `a${1`\n}\n", "parser: syntax error: near `1`` (line 3, column 12)"},
		{"fn main() {\n  a := (1 + 2\n  b := 2\n}\n", "parser: syntax error: near `1 + 2`; expected ')' (line 2, column 9)"},
		{"fn main() {\n  print(1\n}\n", "parser: syntax error: expected ')' (line 3, column 1)"},
		{"fn main() {\n  a := (\n    add(1)\n    { n => n + 1 }\n  )\n}\n", "parser: syntax error: a trailing lambda starts on the line where its call ends: `xs.map(...) { x => ... }` (line 4, column 5)"},
		{"fn main() {\n  for i in 1..3 {\n    continue 'a\n  }\n}\n", "parser: syntax error: Labeled continue not supported: `continue` goes on with the innermost loop; `break 'name` leaves a block `breakpoint 'name { ... }` (line 3, column 14)"},
	} {
		p, err := NewModuleParser()
		if err != nil {
			t.Fatal(err)
		}
		_, err = p.ParseModule([]byte(check.source))
		p.Close()
		if err == nil || err.Error() != check.want {
			t.Errorf("%q: got %v, want %s", check.source, err, check.want)
		}
	}
}

func TestPrivateExtern(t *testing.T) {
	module, err := parseSource(t, "private extern java fn one() -> i32 { return 1; }\nextern java fn two() -> i32 { return 2; }")
	if err != nil {
		t.Fatal(err)
	}
	for i, private := range []bool{true, false} {
		external, ok := module.Body[i].(*ast.ExternFunctionBody)
		if !ok || external.Signature.IsPrivate != private {
			t.Fatalf("statement %d: %#v, want an extern with private=%v", i, module.Body[i], private)
		}
	}
}
