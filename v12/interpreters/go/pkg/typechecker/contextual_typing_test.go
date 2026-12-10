package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

// Untyped numeric literals in an array literal adopt the expected element type
// (spec 6.1.1 contextual adoption), wherever the expectation comes from.
func TestArrayLiteralElementsAdoptExpectedType(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"argument", `fn take(xs: Array i64) -> void {}
fn f() -> void { take([1, 2]) }`},
		{"struct_field", `struct Nums { xs: Array i64 }
fn f() -> Nums { Nums { xs: [3, 9, 4] } }`},
		{"nested", `fn take(xs: Array (Array u8)) -> void {}
fn f() -> void { take([[1], [2, 3]]) }`},
		{"return", `fn f() -> Array f64 { [1, 2] }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte(tc.body + "\n"))
			if err != nil {
				t.Fatal(err)
			}
			diags, err := New().CheckModule(module)
			if err != nil {
				t.Fatal(err)
			}
			if len(diags) != 0 {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
		})
	}
}

func TestArrayLiteralElementsMustFitExpectedType(t *testing.T) {
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte("fn take(xs: Array u8) -> void {}\nfn f() -> void { take([1, 300]) }\n"))
	if err != nil {
		t.Fatal(err)
	}
	diags, err := New().CheckModule(module)
	if err != nil {
		t.Fatal(err)
	}
	if len(diags) == 0 {
		t.Fatal("expected a diagnostic for 300 in Array u8")
	}
}

// An interface default method's where-clause on the interface's own type
// parameter is checked at each call against the implementation's binding.
func TestInterfaceDefaultWhereOnInterfaceParameterIsChecked(t *testing.T) {
	const prelude = `interface Show for T { fn show_it(self: Self) -> String }
impl Show for i64 { fn show_it(self: Self) -> String { "n" } }
interface Walk T for Self {
  fn first_item(self: Self) -> T;
  fn shown(self: Self) -> String where T: Show { self.first_item().show_it() }
}
struct Nums { x: i64 }
impl Walk i64 for Nums { fn first_item(self: Self) -> i64 { self.x } }
struct Blob {}
struct Blobs { x: Blob }
impl Walk Blob for Blobs { fn first_item(self: Self) -> Blob { self.x } }
`
	for _, tc := range []struct{ name, body, want string }{
		{"satisfied", `fn f() -> String { n := Nums { x: 1 }
  n.shown() }`, ""},
		{"unsatisfied", `fn f() -> String { b := Blobs { x: Blob {} }
  b.shown() }`, "Blob does not implement Show"},
		{"unsatisfied_not_called", `fn f() -> Blob { b := Blobs { x: Blob {} }
  b.first_item() }`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte(prelude + tc.body + "\n"))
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

// A callback returning an optional through an `if` with a nil branch binds the
// optional's inner type parameter from the non-nil branch (`filter_map`).
func TestOptionalCallbackInfersFromNonNilBranch(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"value_first", "fn g() -> i32 { fm { x => if x > 2 { x } else { nil } } }", ""},
		{"nil_first", "fn g() -> i32 { fm { x => if x > 2 { nil } else { x } } }", ""},
		{"mismatch", "fn g() -> String { fm { x => if x > 2 { nil } else { x } } }", "expected ?String"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte("fn fm<U>(f: i32 -> ?U) -> U { f(1)!! }\n" + tc.body + "\n"))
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
