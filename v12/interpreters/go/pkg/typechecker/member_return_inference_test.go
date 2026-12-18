package typechecker

import "testing"

// Spec 7.1.1 (Recursion) for methods and named local functions.
func TestMemberRecursiveReturnInference(t *testing.T) {
	prelude := "struct Marker {}\nstruct C { k: i32 }\n"
	for name, tc := range map[string]struct{ source, want string }{
		"method_mutual":     {"methods C {\n fn even(self: Self, n: i32) { if n == 0 { true } else { self.odd(n - 1) } }\n fn odd(self: Self, n: i32) { if n == 0 { false } else { self.even(n - 1) } }\n}\nfn main() { m: Marker = C { k: 1 }.odd(3) }", "type bool can never have type Marker"},
		"method_one_base":   {"methods C {\n fn pong(self: Self, n: i32) { self.ping(n - 1) }\n fn ping(self: Self, n: i32) { if n <= 0 { \"x\" } else { self.pong(n - 1) } }\n}\nfn main() { m: Marker = C { k: 1 }.pong(3) }", "type String can never have type Marker"},
		"method_plain":      {"methods C {\n fn twice(self: Self) { self.k * 2 }\n}\nfn main() { m: Marker = C { k: 1 }.twice() }", "type i32 can never have type Marker"},
		"method_static":     {"methods C {\n fn count(n: i32) { if n == 0 { 0_i64 } else { C.count(n - 1) + 1_i64 } }\n}\nfn main() { m: Marker = C.count(3) }", "type i64 can never have type Marker"},
		"method_void":       {"methods C {\n fn a(self: Self, n: i32) { self.b(n) }\n fn b(self: Self, n: i32) { self.a(n) }\n}\nfn main() { m: Marker = C { k: 1 }.a(0) }", "type void can never have type Marker"},
		"method_generic":    {"methods C {\n fn pick<U>(self: Self, l: U, r: U, n: i32) { if n == 0 { l } else { self.pick(r, l, n - 1) } }\n}\nfn main() { m: Marker = C { k: 1 }.pick(\"a\", \"b\", 1) }", "type String can never have type Marker"},
		"impl_method":       {"interface W for Self { fn walk(self: Self, n: i32) -> String }\nimpl W for C {\n fn walk(self: Self, n: i32) { if n == 0 { \"home\" } else { self.walk(n - 1) } }\n}\nfn main() { m: Marker = C { k: 1 }.walk(1) }", "type String can never have type Marker"},
		"method_uncalled":   {"methods C {\n fn a(self: Self, n: i32) { if n == 0 { 1 } else { self.b(n - 1) } }\n fn b(self: Self, n: i32) { self.a(n - 1) }\n}\nfn main() {}", "mutually recursive functions a, b are never called from outside their cycle"},
		"implicit_mutual":   {"methods C {\n fn #even(n: i32) { if n == 0 { true } else { #odd(n - 1) } }\n fn #odd(n: i32) { if n == 0 { false } else { #even(n - 1) } }\n}\nfn main() { m: Marker = C { k: 1 }.odd(3) }", "type bool can never have type Marker"},
		"implicit_field":    {"methods C {\n fn #up(n: i32) { if n == 0 { #k } else { self.up(n - 1) } }\n}\nfn main() { m: Marker = C { k: 1 }.up(3) }", "type i32 can never have type Marker"},
		"implicit_uncalled": {"methods C {\n fn #a(n: i32) { #b(n) }\n fn #b(n: i32) { if n == 0 { 1 } else { #a(n - 1) } }\n}\nfn main() {}", "mutually recursive functions a, b are never called from outside their cycle"},
		"implicit_missing":  {"methods C {\n fn #bad() { #nope + 1 }\n}\nfn main() {}", "has no member 'nope'"},
		"local_mutual":      {"fn main() {\n fn even(n: i32) { if n == 0 { true } else { odd(n - 1) } }\n fn odd(n: i32) { if n == 0 { false } else { even(n - 1) } }\n m: Marker = odd(3)\n}", "type bool can never have type Marker"},
		"local_one_base":    {"fn main() {\n fn pong(n: i32) { ping(n - 1) }\n fn ping(n: i32) { if n <= 0 { \"x\" } else { pong(n - 1) } }\n m: Marker = pong(3)\n}", "type String can never have type Marker"},
		"local_void":        {"fn main() {\n fn a(n: i32) { b(n + 1) }\n fn b(n: i32) { a(n + 1) }\n m: Marker = a(0)\n}", "type void can never have type Marker"},
		"local_generic":     {"fn main() {\n fn l<T>(v: T, n: i32) { if n == 0 { v } else { r(v, n - 1) } }\n fn r<T>(v: T, n: i32) { l(v, n - 1) }\n m: Marker = r(2.5, 3)\n}", "type f64 can never have type Marker"},
		"local_capture":     {"fn main() {\n base := 2_i64\n fn up(n: i32) { if n == 0 { base } else { up(n - 1) } }\n m: Marker = up(3)\n}", "type i64 can never have type Marker"},
		"local_uncalled":    {"fn main() {\n fn down(n: i32) { if n == 0 { 1 } else { down(n - 1) } }\n}", "recursive function down is never called from outside itself"},
		"local_unbounded":   {"fn main() {\n fn grow(n: i32) { if n == 0 { 0 } else { [grow(n - 1)] } }\n grow(2)\n}", "return type of recursive function grow grows without bound"},
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+tc.source); !diagnosticsContain(diags, tc.want) {
				t.Fatalf("want %q, got %v", tc.want, diags)
			}
		})
	}
	for name, source := range map[string]string{
		"method_called":       "methods C {\n fn down(self: Self, n: i32) { if n == 0 { 1 } else { self.down(n - 1) } }\n}\nfn main() { x: i32 = C { k: 1 }.down(3) }",
		"method_shared_name":  "struct D { inner: C }\nmethods C {\n fn size(self: Self) { self.k }\n}\nmethods D {\n fn size(self: Self) { self.inner.size() }\n}\nfn main() {}",
		"method_declared":     "methods C {\n fn up(self: Self, n: i32) -> i32 { if n == 0 { 1 } else { self.down(n - 1) } }\n fn down(self: Self, n: i32) { self.up(n - 1) }\n}\nfn main() {}",
		"method_delegating":   "methods C {\n fn size(self: Self) -> i32 { self.k }\n}\nstruct D { c: C }\nmethods D {\n fn #size() { #c.size() }\n}\nfn main() { x: i32 = D { c: C { k: 1 } }.size() }",
		"shorthand_self":      "methods C {\n fn #twice() -> i32 { self.k * 2 }\n fn #me() -> C { self }\n}\nfn main() { x: i32 = C { k: 1 }.me().twice() }",
		"local_called":        "fn main() {\n fn down(n: i32) { if n == 0 { 1 } else { down(n - 1) } }\n x: i32 = down(3)\n}",
		"local_called_nested": "fn main() {\n fn down(n: i32) { if n == 0 { 1 } else { down(n - 1) } }\n if true { x: i32 = down(3) }\n}",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, prelude+source); len(diags) != 0 {
				t.Fatalf("unexpected: %v", diags)
			}
		})
	}
}
