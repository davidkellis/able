package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

func diagnosticsContain(diags []Diagnostic, text string) bool {
	for _, diag := range diags {
		if strings.Contains(diag.Message, text) {
			return true
		}
	}
	return false
}

// Spec 5.2.8 and 8.1.2 item 6.
func TestImpossibleAndUnreachableClauses(t *testing.T) {
	prelude := "struct Red\nstruct Green\nunion Color = Red | Green\nstruct Point { x: i32 }\n"
	for name, tc := range map[string]struct{ source, want string }{
		"nil_against_non_nullable":   {"fn f(c: u8 | IteratorEnd) -> i32 { c match { case nil => 0, case _: u8 => 1, case _: IteratorEnd => 2 } }", "pattern can never match"},
		"string_literal_against_i32": {`fn f(n: i32) -> i32 { n match { case "a" => 0, case _ => 1 } }`, "pattern can never match"},
		"after_catch_all":            {"fn f(n: i32) -> i32 { n match { case _ => 0, case 1 => 1 } }", "an earlier clause matches every value"},
		"covered_members":            {"fn f(c: Color) -> i32 { c match { case Red => 0, case Green => 1, case Red => 2 } }", "earlier clauses already match"},
		"rescue_after_error":         {"fn f() -> i32 { do { 1 } rescue { case _: Error => 0, case _ => 2 } }", "unreachable clause"},
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+tc.source); !diagnosticsContain(diags, tc.want) {
				t.Fatalf("want %q, got %v", tc.want, diags)
			}
		})
	}
	for name, source := range map[string]string{
		"interface_subject":    "fn f(d: Display) -> i32 { d match { case p: Point => 0, case _ => 1 } }",
		"type_parameter":       "fn f<T>(v: T) -> i32 { v match { case s: String => 0, case _ => 1 } }",
		"result_type_param":    "fn f<T>(v: !T) -> bool { v match { case _: Error => true, case _ => false } }",
		"void_member":          "fn f(v: void | i64) -> i32 { v match { case void => 0, case n: i64 => 1 } }",
		"generic_applications": "struct Box T { value: T }\nfn f(b: Box i32 | Box String) -> i32 { b match { case _: Box i32 => 0, case _: Box String => 1 } }",
		"array_length":         "fn f(xs: Array i32) -> i32 { xs match { case [a, b] => 0, case _ => 1 } }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+source); diagnosticsContain(diags, "never match") || diagnosticsContain(diags, "unreachable") {
				t.Fatalf("unexpected: %v", diags)
			}
		})
	}
}

// Spec 5.1.3: a binding keeps the type it was declared with.
func TestBindingTypesAreFixed(t *testing.T) {
	prelude := "struct Circle { r: i32 }\nstruct Square { side: i32 }\nunion Shape = Circle | Square\n"
	for name, tc := range map[string]struct{ source, want string }{
		"string_into_i32":   {`fn f() -> void { count := 0; count = 5; count = "3" }`, "cannot assign String to 'count'"},
		"other_struct":      {"fn f() -> void { s := Circle { r: 1 }; s = Square { side: 2 } }", "cannot assign Square to 's'"},
		"nil_into_i32":      {"fn f() -> void { n := 5; n = nil }", "cannot assign nil to 'n'"},
		"lambda_assignment": {`fn f() -> void { fut := spawn { 7 }; set := fn() -> void { fut = "late" } }`, "cannot assign String to 'fut'"},
		"destructured":      {`fn f() -> void { a := 1; b := 2; [a, b] = ["x", "y"] }`, "cannot assign String to 'a'"},
		"nil_declaration":   {"fn f() -> void { found := nil }", "cannot infer the type of 'found': it starts as nil"},
		"suffixed_compound": {"fn f() -> void { n := 1_i8; n += 2_i32 }", "cannot be assigned back to i8"},
		"variable_compound": {"fn f(i: i32) -> void { n := i; n += 7_i64 }", "cannot be assigned back to i32"},
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+tc.source); !diagnosticsContain(diags, tc.want) {
				t.Fatalf("want %q, got %v", tc.want, diags)
			}
		})
	}
	for name, source := range map[string]string{
		"union_annotation":   "fn f() -> void { s: Shape := Circle { r: 1 }; s = Square { side: 2 } }",
		"nullable_widening":  "fn f() -> void { m: ?i32 := 5; m = nil }",
		"numeric_widening":   "fn f(v: ?i32) -> void { o: ?i64 := 0_i64; o = v }",
		"union_initializer":  `fn f(c: bool) -> void { l := if c { 1 } else { "one" }; l = 2 }`,
		"literal_compound":   "fn f() -> i64 { n := 0; n += 7_i64; n }",
		"literal_assignment": "fn f(v: i64) -> i64 { n := 0; n = v; n }",
		"annotated_nil":      "fn f() -> void { found: ?i32 := nil; found = 3 }",
		"fitting_in_lambda":  "struct Failure { m: String }\nfn f() -> void { failure: ?Failure := nil; set := fn() -> void { failure = Failure { m: \"x\" } }; failure match { case nil => 0, case _: Failure => 1 } }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+source); len(diags) != 0 {
				t.Fatalf("unexpected: %v", diags)
			}
		})
	}
}

// Spec 5.1.3: the runtimes convert a value assigned to an unannotated binding
// to the binding's type, from the type the checker records for the target.
func TestBindingConversionFacts(t *testing.T) {
	for name, tc := range map[string]struct {
		source string
		want   string // the recorded binding type, "" for none
	}{
		"narrower_value":   {"fn f() -> void { n := 0_i64; n = 7_i32 }", "i64"},
		"same_type":        {"fn f() -> void { n := 0_i64; n = 7_i64 }", ""},
		"literal_adoption": {"fn f() -> void { n := 0; n = 7_i64 }", ""},
		"nullable_binding": {"fn f(v: ?i64, w: i32) -> void { m := v; m = w }", "?i64"},
		"destructured":     {"fn f() -> void { a := 0_i64; [a] = [7_i32] }", "i64"},
	} {
		t.Run(name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte(tc.source + "\n"))
			if err != nil {
				t.Fatal(err)
			}
			checker := New()
			if diags, err := checker.CheckModule(module); err != nil || len(diags) != 0 {
				t.Fatalf("check: %v %v", err, diags)
			}
			got := ""
			for node, typ := range checker.Inference() {
				if _, ok := node.(BindingTarget); ok {
					got = typeName(typ)
				}
			}
			if got != tc.want {
				t.Fatalf("binding fact = %q, want %q", got, tc.want)
			}
		})
	}
}
