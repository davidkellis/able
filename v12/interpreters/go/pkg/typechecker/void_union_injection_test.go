package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

// Spec 4.1/11.2: discard coercion applies only where exactly `void` is
// expected; a union, including `!void` and `?void`, takes a value only when
// it fits a member as is. `void` and `nil` may not implement Error.
func TestVoidUnionInjection(t *testing.T) {
	const errImpl = `struct Fault {};impl Error for Fault{fn message(self:Self)->String{"f"};fn cause(self:Self)->?Error{nil}};`
	for _, tc := range []struct{ name, source, want string }{
		{"discard_plain_void", `fn f()->void{42};fn g()->void{return 42}`, ""},
		{"string_member", `fn f()->String|void{"x"}`, ""},
		{"void_member", `fn f()->String|void{void}`, ""},
		{"completion", `fn f()->!void{void}`, ""},
		{"completion_error", errImpl + `fn f()->!void{Fault{}};fn g(k:i32)->!void{if k>0{return Fault{}};void}`, ""},
		{"optional_void", `fn f()->?void{void};fn g()->?void{nil}`, ""},
		{"union_arguments", `fn show(x:String|void)->void{};fn main()->void{show("a");show(void)}`, ""},
		{"union_branches", `fn f(k:i32)->String|void{if k>0{"a"}else{void}};fn g(k:i32)->String|void{k match{case 1=>"a",case _=>void}}`, ""},
		{"trailing", `fn f()->String|void{42}`, "body returns i32, expected String | void"},
		{"explicit_return", `fn f(k:bool)->String|void{if k{return 42};"x"}`, "return expects String | void, got i32"},
		{"completion_trailing", `fn f()->!void{42}`, "body returns i32"},
		{"completion_return", `fn f(k:bool)->!void{if k{return 5};void}`, "return expects"},
		{"completion_nil", `fn f()->!void{return nil}`, "return expects"},
		{"optional_void_value", `fn f()->?void{42}`, "body returns i32"},
		{"annotation", `fn main()->void{x:String|void=42}`, "can never have type String | void"},
		{"completion_annotation", `fn main()->void{x:!void:=42}`, "does not match every value"},
		{"reassignment", `fn main()->void{x:String|void="a";x=42}`, "cannot assign i32"},
		{"argument", `fn show(x:String|void)->void{};fn main()->void{show(42)}`, "argument 1 has type i32"},
		{"completion_argument", `fn take(x:!void)->void{};fn main()->void{take(42)}`, "argument 1 has type i32"},
		{"struct_field", `struct Box{v:String|void};fn main()->void{b:=Box{v:42}}`, "struct field 'v' expects String | void, got i32"},
		{"array_element", `fn main()->void{a:Array (String|void):=["a",42]}`, "can never have type Array String | void"},
		{"completion_array_element", `fn main()->void{a:Array !void:=[42]}`, "can never have type Array Result void"},
		{"completion_array_upcast", errImpl + `fn main()->void{a:Array !void:=[Fault{},void];b:Array Error:=[Fault{}]}`, ""},
		{"if_arm", `fn f(k:i32)->String|void{if k>0{42}else{void}}`, "expected String | void"},
		{"match_arm", `fn main()->void{n:String|void:=3 match{case 3=>42,case _=>"s"}}`, "does not match every value"},
		{"match_arm_return", `fn f(k:i32)->String|void{k match{case 1=>42,case _=>"s"}}`, "expected String | void"},
		{"lambda", `fn main()->void{f:=fn(k:i32)->String|void{42}}`, "lambda body returns i32, expected String | void"},
		{"completion_lambda", `fn main()->void{f:=fn(k:i32)->!void{k}}`, "lambda body returns i32"},
		{"array_merge", `fn main()->void{a:=[42,void];b:Array void:=a}`, "can never have type Array void"},
		{"impl_error_void", `impl Error for void{fn message(self:Self)->String{"v"};fn cause(self:Self)->?Error{nil}}`, "impl Error for void is not allowed"},
		{"impl_error_nil", `impl Error for nil{fn message(self:Self)->String{"n"};fn cause(self:Self)->?Error{nil}}`, "impl Error for nil is not allowed"},
		{"named_impl_error_void", `Quiet = impl Error for void{fn message(self:Self)->String{"v"};fn cause(self:Self)->?Error{nil}}`, "impl Error for void is not allowed"},
		{"alias_impl_error_void", `type Unit=void;impl Error for Unit{fn message(self:Self)->String{"v"};fn cause(self:Self)->?Error{nil}}`, "is not allowed"},
		{"generic_impl_error_void", `impl<T> Error for void{fn message(self:Self)->String{"v"};fn cause(self:Self)->?Error{nil}}`, "impl Error for void is not allowed"},
		{"impl_error_struct", errImpl, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte(tc.source))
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
			for _, d := range diags {
				if strings.Contains(d.Message, tc.want) {
					return
				}
			}
			t.Fatalf("missing %q: %v", tc.want, diags)
		})
	}
}
