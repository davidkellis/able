package graal

import (
	"strings"
	"testing"
)

func TestDynamicScalarContextsAndFormattingRedefinition(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := strings.ReplaceAll(`fn text(value:String)->String {dynimport scalar.context.{item};item(value)}
fn flag(value:bool)->bool {dynimport scalar.context.{negate};negate(value)}
fn number(value:f64)->f64 {dynimport scalar.context.{double};double(value)}
fn single(value:f32)->f32 {dynimport scalar.context.{half};half(value)}
fn truth()->bool {dynimport scalar.context.{zero};if zero() {true}else{false}}
fn negated()->bool {dynimport scalar.context.{zero};!zero()}
fn exercise()->!void {
 pkg:=dyn.def_package("scalar.context")!
 pkg.def("fn item(value:String)->String {value + \"!\"}\nfn negate(value:bool)->bool {!value}\nfn double(value:f64)->f64 {value * 2.0}\nfn half(value:f32)->f32 {value * 0.5_f32}\nfn notify(value:String)->void {print(value)}\nfn zero()->i64 {0}")!
 dynimport scalar.context.{item,negate,double,half,notify}
 selected:String:=item("typed");print(selected)
 selected_flag:bool:=negate(true);print(selected_flag)
 selected_number:f64:=double(1.25);print(selected_number)
 selected_single:f32:=half(3.0_f32);print(selected_single)
 print(text("call"));print(flag(false));print(number(2.0));print(single(5.0_f32))
 print(truth());print(negated())
 print(item("printed"));print(negate(false));print(double(2.5));print(half(-0.0_f32))
 notify("discarded");print(notify("formatted"))
 pkg.def("fn item(value:String)->i64 {9}")!
 print(item("integer"))
 print(text("invalid") rescue {case _:Error=>"incompatible"})
 pkg.def("fn item(value:String)->f64 {1.25}")!
 print(@float ${item("value")}@)
 pkg.def("fn item(value:String)->bool {false}")!
 print(item("boolean"))
 pkg.def("fn item(value:String)->void {print(\"effect\")}")!
 print(item("unit"))
 pkg.def("fn item(value:String)->String {\"restored\"}")!
 print(text("again"))
 void
}
fn main()->void {exercise() or {err=>raise err}}
`, "@", "`")
	want := "typed!\nfalse\n2.5\n1.5\ncall!\ntrue\n4.0\n2.5\ntrue\nfalse\nprinted!\ntrue\n5.0\n-0.0\ndiscarded\nformatted\nvoid\n9\nincompatible\nfloat 1.25\nfalse\neffect\nvoid\nrestored\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_scalars.able", source)); got != want {
		t.Fatalf("dynamic scalar contexts: got %q, want %q", got, want)
	}
}

func TestDynamicMixedScalarArgumentEvaluationOrder(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := strings.ReplaceAll(`fn word()->String {print("word");"a"}
fn flag()->bool {print("flag");true}
fn single()->f32 {print("single");1.5_f32}
fn double()->f64 {print("double");2.5}
fn integer()->i64 {print("integer");9}
fn exercise()->!void {
 pkg:=dyn.def_package("scalar.arguments")!
 pkg.def("fn combine(a:String,b:bool,c:f32,d:f64,e:i64)->String {@${a}:${b}:${c}:${d}:${e}@}")!
 dynimport scalar.arguments.{combine}
 result:String:=combine(word(),flag(),single(),double(),integer())
 print(result)
 void
}
fn main()->void {exercise() or {err=>raise err}}
`, "@", "`")
	want := "word\nflag\nsingle\ndouble\ninteger\na:true:1.5:2.5:9\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_scalar_arguments.able", source)); got != want {
		t.Fatalf("dynamic argument order: got %q, want %q", got, want)
	}
}
