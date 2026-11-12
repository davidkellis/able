package graal

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func TestDynamicTypedIntegerAndCharacterArgumentsAndResults(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	cases := []struct{ name, typ, literal, output string }{
		{"signed8", "i8", "-128_i8", "-128"},
		{"signed16", "i16", "-32768_i16", "-32768"},
		{"signed32", "i32", "-2147483648_i32", "-2147483648"},
		{"signed64", "i64", "-9223372036854775808_i64", "-9223372036854775808"},
		{"unsigned8", "u8", "255_u8", "255"},
		{"unsigned16", "u16", "65535_u16", "65535"},
		{"unsigned32", "u32", "4294967295_u32", "4294967295"},
		{"unsigned64", "u64", "18446744073709551615_u64", "18446744073709551615"},
		{"signed128", "i128", "-170141183460469231731687303715884105728_i128", "-170141183460469231731687303715884105728"},
		{"signed128_max", "i128", "170141183460469231731687303715884105727_i128", "170141183460469231731687303715884105727"},
		{"unsigned128", "u128", "340282366920938463463374607431768211455_u128", "340282366920938463463374607431768211455"},
		{"letter", "char", "'😀'", "😀"},
	}
	var definitions, wrappers, calls, want strings.Builder
	for _, test := range cases {
		fmt.Fprintf(&definitions, "fn %s(value:%s)->%s {value}\n", test.name, test.typ, test.typ)
		fmt.Fprintf(&wrappers, "fn get_%s()->%s {dynimport typed.widths.{%s};%s(%s)}\n", test.name, test.typ, test.name, test.name, test.literal)
		// Typed result context, direct formatting, interpolation and discard
		// must all validate the same semantic parameter vector.
		fmt.Fprintf(&calls, "print(get_%s());print(%s(%s));print(`value ${%s(%s)}`);%s(%s)\n", test.name, test.name, test.literal, test.name, test.literal, test.name, test.literal)
		fmt.Fprintf(&want, "%s\n%s\nvalue %s\n", test.output, test.output, test.output)
	}
	source := wrappers.String() + "fn main() {pkg:=dyn.def_package(\"typed.widths\")!;pkg.def(" + strconv.Quote(definitions.String()) + ")!\ndynimport typed.widths\n"
	// Selective names also exercise the same tags through package imports.
	for _, test := range cases {
		source += "dynimport typed.widths.{" + test.name + "}\n"
	}
	source += calls.String() + "}"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_typed_integers.able", source)); got != want.String() {
		t.Fatalf("typed primitive dynamic calls: got %q, want %q", got, want.String())
	}
}

func TestDynamicIntegerWideningAndBoundaryRejections(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn widened()->i64 {dynimport typed.boundary.{small};small(-7_i8)}
fn unsigned_widened()->i64 {dynimport typed.boundary.{unsigned};unsigned(255_u8)}
fn narrow()->i8 {dynimport typed.boundary.{integer};integer()}
fn sign()->i64 {dynimport typed.boundary.{unsigned64};unsigned64()}
fn character()->char {dynimport typed.boundary.{integer};integer()}
fn number()->u32 {dynimport typed.boundary.{letter};letter()}
fn tiny()->i8 {dynimport typed.boundary.{unsigned};unsigned(7_u8)}
fn argument()->i64 {print("argument");7_i64}
fn main() {
 pkg:=dyn.def_package("typed.boundary")!
 pkg.def("fn small(v:i16)->i32 {v as i32}\nfn unsigned(v:u8)->u32 {v as u32}\nfn integer()->i64 {7_i64}\nfn unsigned64()->u64 {7_u64}\nfn letter()->char {'A'}\nfn limited(v:i8)->void {print(\"wrong\")}\nfn signed(v:i8)->void {print(\"wrong\")}\nfn unsigned_arg(v:u8)->void {print(\"wrong\")}\nfn char_arg(v:char)->void {print(\"wrong\")}\nfn numeric_arg(v:u32)->void {print(\"wrong\")}")!
 dynimport typed.boundary.{limited,signed,unsigned_arg,char_arg,numeric_arg}
 print(widened());print(unsigned_widened())
 print(narrow() rescue {case _:Error=>-99_i8})
 print(sign() rescue {case _:Error=>-99_i64})
 print(character() rescue {case _:Error=>'?'})
 print(number() rescue {case _:Error=>99_u32})
 print(tiny() rescue {case _:Error=>-99_i8})
 do {limited(argument())} rescue {case _:Error=>print("narrow rejected")}
 do {signed(7_u8)} rescue {case _:Error=>print("unsigned to signed rejected")}
 do {unsigned_arg(7_i8)} rescue {case _:Error=>print("signed to unsigned rejected")}
 do {char_arg(65_u32)} rescue {case _:Error=>print("integer to char rejected")}
 do {numeric_arg('A')} rescue {case _:Error=>print("char to integer rejected")}
}`
	want := "-7\n255\n-99\n-99\n?\n99\n-99\nargument\nnarrow rejected\nunsigned to signed rejected\nsigned to unsigned rejected\ninteger to char rejected\nchar to integer rejected\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_integer_boundary.able", source)); got != want {
		t.Fatalf("dynamic widening and boundary checks: got %q, want %q", got, want)
	}
}

func TestDynamicSameCarrierRedefinitionRetainsSemanticTypes(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn letter()->char {dynimport typed.redefine.{value};value('A')}
fn byte()->u8 {dynimport typed.redefine.{value};value(255_u8)}
fn main() {
 pkg:=dyn.def_package("typed.redefine")!
 pkg.def("fn value(v:char)->char {v}")!;print(letter())
 print(byte() rescue {case _:Error=>0_u8})
 pkg.def("fn value(v:u8)->u8 {v}")!;print(byte())
 print(letter() rescue {case _:Error=>'?'})
 pkg.def("fn value(v:char)->char {'😀'}")!;print(letter())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_same_carrier.able", source)); got != "A\n0\n255\n?\n😀\n" {
		t.Fatalf("same-carrier redefinition: %q", got)
	}
}
