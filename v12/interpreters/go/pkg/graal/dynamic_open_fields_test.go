package graal

import (
	"fmt"
	"strings"
	"testing"
)

func TestDynamicOpenFieldReads(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, body, main, want string }{
		{"scalar", `struct Cell {value:i8}
fn read(h:i64)->i64 {__able_channel_receive(h).value}
fn run()->i64 {h:=__able_channel_new(1);__able_channel_send(h,Cell {value:7_i8});read(h)}`,
			`print(run())`, "7\n"},
		{"nested", `struct Inner {name:String};struct Outer {inner:Inner}
fn run()->String {h:=__able_channel_new(1);__able_channel_send(h,Outer {inner:Inner {name:"nested"}});__able_channel_receive(h).inner.name}`,
			`print(run())`, "nested\n"},
		{"positional", `struct Pair {i64,String}
fn run()->String {h:=__able_channel_new(1);__able_channel_send(h,Pair {7_i64,"second"});v:=__able_channel_receive(h);print(v.0);v.1}`,
			`print(run())`, "7\nsecond\n"},
		{"identity", `struct Cell {value:i64};struct Outer {inner:Cell}
fn run()->i64 {h:=__able_channel_new(1);cell:=Cell {value:1_i64};__able_channel_send(h,Outer {inner:cell});v:=__able_channel_receive(h);copy:Cell:=v.inner;copy.value=9_i64;cell.value}`,
			`print(run())`, "9\n"},
		{"snapshot", `struct Cell {value:i64}
fn run()->i64 {h:=__able_channel_new(1);cell:=Cell {value:1_i64};__able_channel_send(h,cell);v:=__able_channel_receive(h);before:i64:=v.value;cell.value=9_i64;after:i64:=v.value;before*10_i64+after}`,
			`print(run())`, "19\n"},
		{"wrappers", `struct Stop {};impl Error for Stop {fn message(self:Self)->String {"stop"};fn cause(self:Self)->?Error {nil}}
struct Cell {empty:?i64,failed:!i64,ok:!i64}
fn run()->i64 {h:=__able_channel_new(1);__able_channel_send(h,Cell {empty:nil,failed:Stop {},ok:7_i64});v:=__able_channel_receive(h);print(v.empty==nil);v.failed match {case _:Error=>print("error"),case _=>print("wrong")};v.ok}`,
			`print(run())`, "true\nerror\n7\n"},
		{"safe", `struct Cell {value:i64}
fn read(h:i64)->?i64 {__able_channel_receive(h)?.value}
fn run()->i64 {h:=__able_channel_new(1);__able_channel_send(h,Cell {value:7_i64});print(read(h));__able_channel_close(h);read(h) or {-1_i64}}`,
			`print(run())`, "7\n-1\n"},
		{"missing", `struct Cell {value:i64}
fn run()->i64 {h:=__able_channel_new(1);__able_channel_send(h,Cell {value:7_i64});do {print(__able_channel_receive(h).missing)} rescue {case _=>print("missing")};0_i64}`,
			`print(run())`, "missing\n0\n"},
		{"invalid_receiver", `fn run()->i64 {h:=__able_channel_new(1);__able_channel_send(h,7_i64);do {print(__able_channel_receive(h).value)} rescue {case _=>print("scalar")};__able_channel_close(h);do {print(__able_channel_receive(h).value)} rescue {case _=>print("nil")};0_i64}`,
			`print(run())`, "scalar\nnil\n0\n"},
		{"widths", `struct Cell {value:i64,code:char}
fn run()->i64 {h:=__able_channel_new(1);__able_channel_send(h,Cell {value:7_i64,code:'A'});v:=__able_channel_receive(h);result:=(n:i8:=v.value);result match {case _:Error=>print("width"),case _=>print("wrong")};v.code match {case _:i64=>print("wrong"),case c:char=>print(c),case _=>print("missing")};0_i64}`,
			`print(run())`, "width\nA\n0\n"},
		{"receiver_once", `struct Cell {value:i64}
fn run()->i64 {h:=__able_channel_new(2);__able_channel_send(h,Cell {value:3_i64});__able_channel_send(h,Cell {value:4_i64});value:i64:=__able_channel_receive(h).value;next:i64:=__able_channel_receive(h).value;value*10_i64+next}`,
			`print(run())`, "34\n"},
		{"callable", `struct Cell {callback:fn(i64)->i64}
fn run()->i64 {h:=__able_channel_new(1);__able_channel_send(h,Cell {callback:fn(n:i64)->i64 {n+1_i64}});v:=__able_channel_receive(h);callback:fn(i64)->i64:=v.callback;callback(7_i64)}`,
			`print(run())`, "8\n"},
		{"mixed", `struct First {value:i8};struct Second {value:i64}
fn read(h:i64)->i64 {__able_channel_receive(h).value}
fn run()->i64 {h:=__able_channel_new(2);__able_channel_send(h,First {value:3_i8});__able_channel_send(h,Second {value:4_i64});read(h)*10_i64+read(h)}`,
			`print(run())`, "34\n"},
		{"prefix", `struct Cell {value:f64}
fn read(h:i64)->f64 {__able_channel_receive(h).value}
fn run()->i64 {h:=__able_channel_new(1);__able_channel_send(h,Cell {value:1.5});print(100.0+read(h));0_i64}`,
			`print(run())`, "101.5\n0\n"},
		{"generic", `struct Cell T {value:T}
fn run()->i64 {h:=__able_channel_new(2);__able_channel_send(h,Cell {value:7_i8});__able_channel_send(h,Cell {value:"generic"});__able_channel_receive(h).value match {case _:i8=>print("i8"),case _=>print("wrong")};print(__able_channel_receive(h).value);0_i64}`,
			`print(run())`, "i8\ngeneric\n0\n"},
		{"nullable", `struct Cell {value:?i64}
fn read(h:i64)->?i64 {__able_channel_receive(h)?.value}
fn run()->i64 {h:=__able_channel_new(2);__able_channel_send(h,Cell {value:nil});__able_channel_send(h,Cell {value:7_i64});print(read(h)==nil);print(read(h));__able_channel_close(h);read(h) or {-1_i64}}`,
			`print(run())`, "true\n7\n-1\n"},
		{"optional_receiver", `struct Cell {value:i64}
fn read(h:i64,present:bool)->?i64 {receiver:=if present {__able_channel_receive(h)} else {nil};receiver?.value}
fn run()->i64 {h:=__able_channel_new(1);__able_channel_send(h,Cell {value:7_i64});print(read(h,false)==nil);print(read(h,true));__able_channel_close(h);read(h,true) or {-1_i64}}`,
			`print(run())`, "true\n7\n-1\n"},
		{"future_receiver", `struct Cell {value:i64}
fn read(h:i64)->?i64 {task:=spawn {__able_channel_receive(h)};task.value()?.value}
fn run()->i64 {h:=__able_channel_new(1);__able_channel_send(h,Cell {value:7_i64});print(read(h));__able_channel_close(h);read(h) or {-1_i64}}`,
			`print(run())`, "7\n-1\n"},
		{"union_receiver", `struct Cell {value:i64}
fn read(h:i64,raw:bool)->i64 {receiver:=if raw {__able_channel_receive(h)} else {Cell {value:4_i64}};receiver.value}
fn run()->i64 {h:=__able_channel_new(1);__able_channel_send(h,Cell {value:3_i64});read(h,true)*10_i64+read(h,false)}`,
			`print(run())`, "34\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := fmt.Sprintf("fn main(){p:=dyn.def_package(\"open.fields.%s\")!;p.def(%q)!;dynimport open.fields.%s.{run};%s}", test.name, test.body, test.name, test.main)
			if got := runJar(t, graalJava(t), compileJar(t, "open_fields_"+test.name+".able", source)); got != test.want {
				t.Fatalf("stdout=%q want=%q", got, test.want)
			}
		})
	}
}

func TestDynamicOpenFieldsCrossCompiledRealmAndRedefinition(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `struct StaticRecord {first:i64,second:i64}
fn main(){h:=__able_channel_new(1);record:=StaticRecord {first:7_i64,second:9_i64}
 p:=dyn.def_package("open.cross")!
 p.def("fn read(h:i64)->i64 {__able_channel_receive(h).first}")!
 dynimport open.cross.{read}
 __able_channel_send(h,record);print(read(h))
 p.def("fn read(h:i64)->i64 {__able_channel_receive(h).second}")!
 record.second=11_i64;__able_channel_send(h,record);print(read(h))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "open_cross.able", source)); got != "7\n11\n" {
		t.Fatalf("cross realm: %q", got)
	}
}

func TestStaticOpenFieldRequiresCheckedProjection(t *testing.T) {
	source := `fn main(){h:=__able_channel_new(1);print(__able_channel_receive(h).value)}`
	if _, err := compileSource("static_open_field.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "field access requires a struct") {
		t.Fatalf("static open field diagnostic: %v", err)
	}
}

func TestRawSemanticTypedAssignmentReturnsMismatch(t *testing.T) {
	source := `fn main(){h:=__able_channel_new(1);number:i16:=3_i16
 __able_channel_send(h,7_i64)
 result:=(number:i16=__able_channel_receive(h))
 result match {case _:Error=>print("mismatch"),case _=>print("wrong")}
 print(number)
 __able_channel_send(h,9_i8)
 success:=(number:i16=__able_channel_receive(h))
 print(number);success match {case _:i8=>print("wrong width"),case n:i16=>print(n),case _=>print("wrong")}
 __able_channel_send(h,true)
 missing:=(fresh:i64:=__able_channel_receive(h))
 missing match {case _:Error=>print("fresh mismatch"),case _=>print("wrong")}
 print(fresh rescue {case _:Error=>-1_i64})
 __able_channel_send(h,7_i64)
 discarded:void:=__able_channel_receive(h);print(discarded==void)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "raw_typed_assertion.able", source)); got != "mismatch\n3\n9\n9\nfresh mismatch\n-1\ntrue\n" {
		t.Fatalf("raw typed assertion: %q", got)
	}
}

func TestSemanticUnionTypedPatterns(t *testing.T) {
	source := `struct Token {label:String}
fn mixed(h:i64,raw:bool) {if raw {__able_channel_receive(h)} else {4_i16}}
fn main(){h:=__able_channel_new(1)
 __able_channel_send(h,7_i8)
 mixed(h,true) match {case n:i8=>print(n),case _:i16=>print("wrong width"),case _=>print("wrong")}
 mixed(h,false) match {case _:i8=>print("wrong width"),case n:i16=>print(n),case _=>print("wrong")}
 __able_channel_send(h,Token {label:"token"})
 mixed(h,true) match {case value:Token=>print(value.label),case _=>print("wrong")}
 __able_channel_send(h,DivisionByZeroError {})
 mixed(h,true) match {case _:Error=>print("error"),case _=>print("wrong")}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "semantic_union_pattern.able", source)); got != "7\n4\ntoken\nerror\n" {
		t.Fatalf("semantic union pattern: %q", got)
	}
}

func TestDynamicOpenFieldsSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_27_dynamic_open_fields/main.able", "7\nnested\n7\nsecond\n9\n19\ntrue\nerror\n7\n7\n-1\n34\n8\n34\n101.5\n0\ni8\ngeneric\n0\ntrue\n7\n-1\n7\n11\ntrue\n7\n-1\n7\n-1\n34\n")
}

func TestDynamicSafeNilFieldKeepsValueSemantics(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `fn run()->i64 {
 h:=__able_channel_new(1);__able_channel_close(h)
 value:=__able_channel_receive(h)?.missing
 print(value)
 value match {case nil=>print("nil"),case _=>print("wrong")}
 print(value==nil);print(!value)
 carry:=__able_channel_new(1);__able_channel_send(carry,value);__able_channel_close(carry)
 print(__able_channel_receive(carry)?.again==nil)
 0_i64
}`
	source := fmt.Sprintf(`fn main(){p:=dyn.def_package("open.empty.snapshot")!;p.def(%q)!;dynimport open.empty.snapshot.{run};print(run())}`, body)
	if got := runJar(t, graalJava(t), compileJar(t, "open_nil_snapshot.able", source)); got != "nil\nnil\ntrue\ntrue\ntrue\n0\n" {
		t.Fatalf("nil field snapshot: %q", got)
	}
}
