package graal

import "testing"

func TestAssignmentReturnsConvertedValue(t *testing.T) {
	for _, test := range []struct{ name, body, want string }{
		{"binding", `x:i64:=0_i64;r:=(x=13_i32);print(width(x));print(width(r))`, "64\n64\n"},
		{"typed_lhs", `r:=(x:i64:=13_i32);print(width(x));print(width(r))`, "64\n64\n"},
		{"field", `box:=Box{value:0_i64};r:=(box.value=13_i32);print(width(box.value));print(width(r))`, "64\n64\n"},
		{"wide_field", `box:=Wide{value:0_i128};r:=(box.value=13_i32);print(width(box.value));print(width(r))`, "128\n128\n"},
		{"index", `items:Array i64:=[0_i64];r:=(items[0]=13_i32);print(width(items[0]!));print(width(r!))`, "64\n64\n"},
		{"union_leaf", `x:i64|String:=0_i64;r:=(x=13_i32);print(width(r));print(x match{case _:i32=>32,case _:i64=>64,case _=>0})`, "64\n64\n"},
		{"union_source", `source:i32|String:=13_i32;x:i64|String:=0_i64;r:=(x=source);print(r match{case _:i32=>32,case _:i64=>64,case _=>0});print(x match{case _:i32=>32,case _:i64=>64,case _=>0})`, "64\n64\n"},
		{"nullable", `source:?i32:=13_i32;x:?i64:=0_i64;r:=(x=source);print(width(r!));print(width(x!))`, "64\n64\n"},
		{"result", `source:!i32:=13_i32;x:!i64:=0_i64;r:=(x=source);print(width(r!));print(width(x!))`, "64\n64\n"},
		{"captured", `x:i64:=0_i64;update:=fn(){x=13_i32};r:=update();print(width(x));print(width(r))`, "64\n64\n"},
		{"float", `x:f64:=0.0_f64;r:=(x=1.25_f32);print(floatWidth(x));print(floatWidth(r))`, "64\n64\n"},
		{"optional_float", `source:?f32:=1.25_f32;x:?f64:=0.0_f64;r:=(x=source);print(floatWidth(x!));print(floatWidth(r!))`, "64\n64\n"},
		{"typed_guard", `x:i64:=0_i64;r:=(x:i32=13_i32);print(width(x));print(width(r!))`, "64\n64\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := `struct Box{value:i64};struct Wide{value:i128};fn width(value:i32|i64|i128)->i32{value match{case _:i32=>32,case _:i64=>64,case _=>128}};fn floatWidth(value:f32|f64)->i32{value match{case _:f32=>32,case _=>64}};fn main(){` + test.body + `}`
			if got := runJar(t, graalJava(t), compileJar(t, "assignment_conversion.able", source)); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestAssignmentConversionFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_assignment_conversions/main.able", "64\n64\n2147483648\n64\n64\n64\n64\n128\n128\n64\n64\n64\n64\n64\n64\n64\n64\n64\n64\n64\n32\n64\n64\n32\n64\n64\n64\n64\nbox\nbox\nbox\nbox\n64\n64\n64\n64\ntrue\n13\nserial\nparameter\ncaptured\n")
}

func TestAssignmentRejectsImplicitNarrowing(t *testing.T) {
	for _, source := range []string{
		`fn main(){x:i32:=0_i32;x=13_i64}`,
		`fn main(){x:f32:=0.0_f32;x=1.25_f64}`,
	} {
		if _, err := compileSource("assignment_narrowing.able", []byte(source)); err == nil {
			t.Fatalf("accepted narrowing: %s", source)
		}
	}
}
