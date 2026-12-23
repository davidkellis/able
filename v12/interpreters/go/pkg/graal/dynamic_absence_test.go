package graal

import "testing"

func TestDynamicNilAndUnitArgumentsAndResults(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn fetch()->nil {dynimport absence.values.{give_nil};give_nil()}
fn nil_argument()->nil {print("nil argument");nil}
fn unit_argument()->void {print("unit argument")}
fn integer_argument()->i64 {print("integer argument");17_i64}
fn exercise()->!void {
 p:=dyn.def_package("absence.values")!
 p.def("fn give_nil()->nil {nil}\nfn give_unit()->void {}\nfn take_nil(value:nil)->bool {value==nil}\nfn take_unit(value:void)->bool {value!=nil}\nfn mix(a:nil,b:void,c:i64)->String {` + "`" + `${a}:${b}:${c}` + "`" + `}\nfn inferred_nil(){nil}\nfn identity(value:void){value}\nfn relay(value:void)->bool {dynimport absence.values.{take_unit};take_unit(value)}")!
 dynimport absence.values.{give_nil,give_unit,take_nil,take_unit,mix,inferred_nil,identity,relay}
 n:nil:=give_nil()
 v:void:=give_unit()
 print(n);print(v);print(n==nil);print(v==nil);print(!n);print(!v)
 print(fetch());print(take_nil(n));print(take_unit(v));print(relay(v))
 print(identity(v))
 same:void:=identity(v);print(same==v)
 print(mix(nil_argument(),unit_argument(),3_i64))
 print(inferred_nil())
 print(do {take_nil(v);"wrong"} rescue {case _:Error=>"unit rejected"})
 print(take_unit(n));print(take_unit(17_i64));print(take_unit(false));print(take_unit("discarded"))
 print(take_unit(integer_argument()))
 void
}
fn main()->void {exercise() or {err=>raise err}}
`
	want := "nil\nvoid\ntrue\nfalse\ntrue\nfalse\nnil\ntrue\ntrue\ntrue\nvoid\ntrue\nnil argument\nunit argument\nnil:void:3\nnil\nunit rejected\ntrue\ntrue\ntrue\ntrue\ninteger argument\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_absence.able", source)); got != want {
		t.Fatalf("dynamic absence values: got %q, want %q", got, want)
	}
}

func TestAbsenceAnnotationsPreserveRefutableMatching(t *testing.T) {
	source := `fn main() {
 print(((n:nil:=7_i64) match {case _=>"wrong"}) rescue {case _:Error=>"nil mismatch"})
 print((v:void:=9_i64) match {case _:void=>"void coerced",case _=>"wrong"})
 n=nil;v=void
 print(n);print(v)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "absence_annotations.able", source)); got != "nil mismatch\nvoid coerced\nnil\nvoid\n" {
		t.Fatalf("absence assertions: %q", got)
	}
}

func TestDynamicAbsenceRedefinitionAndRecovery(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn typed_nil()->nil {dynimport absence.changes.{moving};moving()}
fn exercise()->!void {
 p:=dyn.def_package("absence.changes")!
 p.def("fn moving()->nil {nil}\nfn take(value:nil)->bool {true}")!
 dynimport absence.changes.{moving,take}
 i:i64:=0
 while i < 20000_i64 {typed_nil();take(nil);i=i+1}
 p.def("fn moving()->void {print(\"unit effect\")}\nfn take(value:i64)->bool {print(\"wrong effect\");true}")!
 print(do {typed_nil();"wrong"} rescue {case _:Error=>"result rejected"})
 print(do {take(nil);"wrong"} rescue {case _:Error=>"argument rejected"})
 print(moving())
 p.def("fn moving()->nil {nil}\nfn take(value:nil)->bool {true}")!
 print(typed_nil());print(take(nil))
 p.def("fn moving()->i64 {7_i64}")!
 print(do {typed_nil();"wrong"} rescue {case _:Error=>"integer rejected"})
 print(moving())
 p.def("fn moving()->nil {nil}")!
 print(typed_nil())
 void
}
fn main()->void {exercise() or {err=>raise err}}
`
	want := "unit effect\nresult rejected\nargument rejected\nunit effect\nvoid\nnil\ntrue\ninteger rejected\n7\nnil\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_absence_changes.able", source)); got != want {
		t.Fatalf("dynamic absence redefinition: got %q, want %q", got, want)
	}
}

func TestDynamicTruthinessConsumersFollowResultShape(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn truth()->bool {dynimport absence.truth.{value};if value() {true}else{false}}
fn negated()->bool {dynimport absence.truth.{value};!value()}
fn exercise()->!void {
 p:=dyn.def_package("absence.truth")!
 p.def("fn value()->nil {nil}")!
 print(truth());print(negated())
 p.def("fn value()->void {print(\"void effect\")}")!
 print(truth());print(negated())
 p.def("fn value()->bool {false}")!
 print(truth());print(negated())
 p.def("fn value()->i64 {0_i64}")!
 print(truth());print(negated())
 p.def("fn value()->String {\"\"}")!
 print(truth());print(negated())
 p.def("fn value()->u128 {0_u128}")!
 print(truth());print(negated())
 p.def("fn value()->bool {true}")!
 print(truth());print(negated())
 void
}
fn main()->void {exercise() or {err=>raise err}}
`
	want := "false\ntrue\nvoid effect\ntrue\nvoid effect\nfalse\nfalse\ntrue\ntrue\nfalse\ntrue\nfalse\ntrue\nfalse\ntrue\nfalse\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_absence_truth.able", source)); got != want {
		t.Fatalf("dynamic truth consumers: got %q, want %q", got, want)
	}
}
