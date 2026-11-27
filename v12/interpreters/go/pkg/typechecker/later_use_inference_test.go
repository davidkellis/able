package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

const laterUsePrelude = `struct Box T { value: ?T }
methods Box T {
  fn new() -> Box T { Box { value: nil } }
  fn put(self: Self, v: T) -> void { self.value = v }
}
fn take(b: Box String) -> void {}
`

// Spec §5.1.2: an unannotated local bound to an empty constructor takes its
// type arguments from later uses; disagreeing uses and undetermined locals are
// errors.
func TestTypesFromLaterUse(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{name: "method_call", body: `fn f() -> void { b := Box.new(); b.put("x") }`},
		{name: "untyped_literal_then_return", body: `fn f() -> Box u8 { b := Box.new(); b.put(7); b }`},
		{name: "argument", body: `fn f() -> void { b := Box.new(); take(b) }`},
		{name: "returned", body: `fn f() -> Box String { b := Box.new(); b }`},
		{name: "nested_block", body: `fn f(words: Array String) -> void { b := Box.new(); for w in words { b.put(w) } }`},
		{name: "conflicting_uses", body: `fn f() -> void { b := Box.new(); b.put("x"); b.put(true) }`, want: "argument 1 has type bool, expected String"},
		{name: "undetermined", body: `fn f() -> void { b := Box.new() }`, want: "cannot infer the type of b"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte(laterUsePrelude + tc.body + "\n"))
			if err != nil {
				t.Fatal(err)
			}
			diags, err := New().CheckModule(module)
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" {
				if len(diags) != 0 {
					t.Fatalf("unexpected diagnostics: %v", diags)
				}
				return
			}
			for _, diag := range diags {
				if strings.Contains(diag.Message, tc.want) {
					return
				}
			}
			t.Fatalf("expected %q, got %v", tc.want, diags)
		})
	}
}

// Uses inside loop and if bodies determine the type, and the checker records
// it for the declaration (compilers read it from LaterUseTypes).
func TestTypesFromLaterUseInNestedBlocks(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"for_literal", `fn f() -> void { b := Box.new(); for v in [1, 2] { b.put(v) } }`, "Box i32"},
		{"for_typed", `fn f() -> void { b := Box.new(); for v in [1_i64, 2_i64] { b.put(v) } }`, "Box i64"},
		{"for_range", `fn f() -> void { b := Box.new(); for v in 0..2 { b.put(v) } }`, "Box i32"},
		{"while", `fn f() -> void { b := Box.new(); i := 0_u8; while i < 2 { b.put(i); i = i + 1 } }`, "Box u8"},
		{"if", `fn f(ok: bool) -> void { b := Box.new(); if ok { b.put("s") } }`, "Box String"},
		{"nested", `fn f(ok: bool) -> void { b := Box.new(); for v in ["a"] { if ok { b.put(v) } } }`, "Box String"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte(laterUsePrelude + tc.body + "\n"))
			if err != nil {
				t.Fatal(err)
			}
			checker := New()
			diags, err := checker.CheckModule(module)
			if err != nil || len(diags) != 0 {
				t.Fatalf("unexpected diagnostics: %v %v", err, diags)
			}
			var got []string
			for _, typ := range checker.LaterUseTypes() {
				got = append(got, typeName(typ))
			}
			if len(got) != 1 || got[0] != tc.want {
				t.Fatalf("later-use types %v, want [%s]", got, tc.want)
			}
		})
	}
}

// An undefined constructor owner is reported once, not also as a binding
// whose later uses determine nothing.
func TestLaterUseSkipsUndefinedConstructorOwner(t *testing.T) {
	diags := checkLiteralSource(t, `fn f() -> void { values := Missing.new(); for v in [1, 2] { values.push(v) } }`)
	for _, diag := range diags {
		if strings.Contains(diag.Message, "cannot infer the type of values") {
			t.Fatalf("cascading later-use diagnostic: %v", diags)
		}
	}
	if len(diags) == 0 {
		t.Fatal("expected an undefined identifier diagnostic")
	}
}
