package typechecker

import "testing"

// Spec 7.1.1 (Recursion): cycles of omitted return types are inferred together.
func TestRecursiveCycleReturnInference(t *testing.T) {
	prelude := "struct Marker {}\n"
	for name, tc := range map[string]struct{ source, want string }{
		"mutual_bool":     {"fn even(n: i32) { if n == 0 { true } else { odd(n - 1) } }\nfn odd(n: i32) { if n == 0 { false } else { even(n - 1) } }\nfn main() { m: Marker = odd(3) }", "type bool can never have type Marker"},
		"one_base_case":   {"fn ping(n: i32) { if n <= 0 { \"x\" } else { pong(n - 1) } }\nfn pong(n: i32) { ping(n - 1) }\nfn main() { m: Marker = pong(3) }", "type String can never have type Marker"},
		"self":            {"fn fact(n: i64) { if n <= 1 { 1_i64 } else { n * fact(n - 1) } }\nfn main() { m: Marker = fact(3) }", "type i64 can never have type Marker"},
		"forward_callee":  {"fn main() { m: Marker = later(3) }\nfn later(n: i32) { n > 1 }", "type bool can never have type Marker"},
		"generic":         {"fn l<T>(v: T, n: i32) { if n == 0 { v } else { r(v, n - 1) } }\nfn r<T>(v: T, n: i32) { l(v, n - 1) }\nfn main() { m: Marker = r(\"s\", 3) }", "type String can never have type Marker"},
		"every_path_void": {"fn a(n: i32) { b(n + 1) }\nfn b(n: i32) { a(n + 1) }\nfn main() { m: Marker = a(0) }", "type void can never have type Marker"},
		"uncalled_cycle":  {"fn a(n: i32) { if n == 0 { 1 } else { b(n - 1) } }\nfn b(n: i32) { a(n - 1) }\nfn main() {}", "mutually recursive functions a, b are never called from outside their cycle"},
		"uncalled_self":   {"fn down(n: i32) { if n == 0 { 1 } else { down(n - 1) } }\nfn main() {}", "recursive function down is never called from outside itself"},
		"unbounded":       {"fn grow(n: i32) { if n == 0 { 0 } else { [grow(n - 1)] } }\nfn main() { grow(2) }", "return type of recursive function grow grows without bound"},
		"growing_union":   {"fn a(n: i32) { if n == 0 { 0 } else { b(n - 1) } }\nfn b(n: i32) { if n == 0 { \"b\" } else { a(n - 1) } }\nfn main() { m: i32 = a(2) }", "i32 | String"},
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+tc.source); !diagnosticsContain(diags, tc.want) {
				t.Fatalf("want %q, got %v", tc.want, diags)
			}
		})
	}
	for name, source := range map[string]string{
		"declared_member": "fn c(n: i32) -> i32 { if n == 0 { 1 } else { d(n - 1) } }\nfn d(n: i32) { c(n - 1) }\nfn main() {}",
		"called_cycle":    "fn even(n: i32) { if n == 0 { true } else { odd(n - 1) } }\nfn odd(n: i32) { if n == 0 { false } else { even(n - 1) } }\nfn main() { b: bool = even(4) }",
		"called_self":     "fn helper(n: i32) { if n == 0 { 1 } else { helper(n - 1) } }\nfn use_it() -> i32 { helper(3) }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+source); len(diags) != 0 {
				t.Fatalf("unexpected: %v", diags)
			}
		})
	}
}
