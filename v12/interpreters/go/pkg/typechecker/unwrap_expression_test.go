package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

// `x!!` has the operand's success type and, unlike `!`, places no requirement
// on the enclosing return type (spec §11.2.3).
func TestUnwrapExpression(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{name: "void_function", body: `fn f(x: ?i32) -> void { y: i32 := x!!; print(y) }`},
		{name: "value_function", body: `fn f(x: !i32) -> i32 { x!! + 1 }`},
		{name: "success_type", body: `fn f(x: ?i32) -> String { x!! }`, want: "returns i32, expected String"},
		{name: "propagate_still_checked", body: `fn f(x: ?i32) -> i32 { x! }`, want: "must accept propagated nil"},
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
			t.Fatalf("expected diagnostic containing %q, got %v", tc.want, diags)
		})
	}
}
