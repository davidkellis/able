package typechecker

import (
	"strings"
	"testing"
)

// Spec 14.1.5: `==` requires PartialEq/Eq, with member comparisons, unions
// whose members compare, and singleton structs needing no implementation.
func TestEqualityRequiresPartialEq(t *testing.T) {
	const prelude = "interface PartialEq Rhs for T { fn eq(self: Self, other: Rhs) -> bool }\n" +
		"interface Eq for T : PartialEq T { fn eq(self: Self, other: Self) -> bool }\n" +
		"struct Point { x: i64, y: i64 }\n" +
		"struct Cell { v: i64 }\n" +
		"impl Eq for Cell { fn eq(self: Self, other: Self) -> bool { true } }\n" +
		"struct Red\nstruct Green\nunion Color = Red | Green\n"
	for _, tc := range []struct{ name, source, want string }{
		{"struct_without_eq", `fn f(a: Point, b: Point) -> bool { a == b }`, "Point does not implement PartialEq"},
		{"struct_without_eq_ne", `fn f(a: Point, b: Point) -> bool { a != b }`, "Point does not implement PartialEq"},
		{"struct_with_eq", `fn f(a: Cell, b: Cell) -> bool { a == b }`, ""},
		{"primitives", `fn f(a: i64, b: String, c: bool) -> bool { a == 1 && b == "x" && c == true }`, ""},
		{"absence", `fn f(a: ?Point) -> bool { a == nil }`, ""},
		{"nullable_of_eq", `fn f(a: ?i64, b: ?i64) -> bool { a == b }`, ""},
		{"nullable_of_struct", `fn f(a: ?Point, b: ?Point) -> bool { a == b }`, "Point does not implement PartialEq"},
		{"member_comparison", `fn f(a: ?Point, b: i64, c: ?i64) -> bool { c == b }`, ""},
		{"singleton", `fn f(c: Color) -> bool { c == Red }`, ""},
		{"union_of_singletons", `fn f(a: Color, b: Color) -> bool { a == b }`, ""},
		{"array_of_eq", `fn f(a: Array i64, b: Array i64) -> bool { a == b }`, ""},
		{"array_of_struct", `fn f(a: Array Point, b: Array Point) -> bool { a == b }`, "Point does not implement PartialEq"},
		{"bounded_type_param", `fn f<T: Eq>(a: T, b: T) -> bool { a == b }`, ""},
		{"unbounded_type_param", `fn f<T>(a: T, b: T) -> bool { a == b }`, "T does not implement PartialEq"},
		{"identity", `fn f(a: Point, b: Point) -> bool { same(a, b) }`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diags := checkLiteralSource(t, prelude+tc.source)
			var equality []string
			for _, diag := range diags {
				if strings.Contains(diag.Message, "requires PartialEq") {
					equality = append(equality, diag.Message)
				}
			}
			if tc.want == "" {
				if len(equality) != 0 {
					t.Fatalf("unexpected diagnostics: %v", equality)
				}
				return
			}
			for _, msg := range equality {
				if strings.Contains(msg, tc.want) {
					return
				}
			}
			t.Fatalf("expected %q, got %v", tc.want, diags)
		})
	}
}
