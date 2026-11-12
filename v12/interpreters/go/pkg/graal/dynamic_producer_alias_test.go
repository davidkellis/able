package graal

import (
	"fmt"
	"strings"
	"testing"
)

func TestImportedProducerAliasCallsAndCaptures(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `print("initialized")
type Amount = i64
type Identity T = T
type Total = Identity Amount
private fn helper(a:Total,b:Identity Amount)->Amount {a+b}
interface Actions {
 fn direct(self:Self)->Amount {helper(7_i64,3_i64)}
 fn ufcs(self:Self)->Amount {(7_i64).helper(3_i64)}
 fn bound(self:Self)->(Amount->Amount) {(7_i64).helper}
 fn partial(self:Self)->(Amount->Amount) {helper(7_i64)}
}
struct Item {n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make}
type Amount = String
type Total = f64
fn helper(a:i64,b:i64)->i64 {999_i64}
impl Actions for Item {}
fn read()->void {
 item:=make();saved:=item.bound();prefix:=item.partial()
 print(item.direct());print(item.ufcs())
 p:=dyn.package("ufcs.private.owner") or{e=>raise e}
 p.def("private fn helper(a:i64,b:i64)->i64 {a*b}") or{e=>raise e}
 print(saved(3_i64));print(prefix(3_i64));print(item.direct());print(item.ufcs())
 print(item.bound()(3_i64))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "producer_alias_calls.able", producerUFCSProgram(producer, consumer, "read()"))); got != "initialized\n10\n10\n10\n10\n21\n21\n21\n" {
		t.Fatalf("producer alias scope/capture: %q", got)
	}
}

func TestImportedProducerAliasScalarContracts(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	var declarations, methods, calls strings.Builder
	for _, tc := range []struct{ typ, value string }{
		{"i8", "-128_i8"}, {"u8", "255_u8"}, {"i16", "-32768_i16"}, {"u16", "65535_u16"},
		{"i32", "-2147483648_i32"}, {"u32", "4294967295_u32"},
		{"i64", "-9223372036854775808_i64"}, {"u64", "18446744073709551615_u64"},
		{"i128", "-170141183460469231731687303715884105728_i128"},
		{"u128", "340282366920938463463374607431768211455_u128"},
		{"f32", "1.25_f32"}, {"f64", "2.5_f64"}, {"char", "'😀'"}, {"String", `"kept"`}, {"bool", "false"},
	} {
		fmt.Fprintf(&declarations, "type Alias_%s = %s\nprivate fn keep_%s(v:Alias_%s)->Alias_%s {v}\n", tc.typ, tc.typ, tc.typ, tc.typ, tc.typ)
		fmt.Fprintf(&methods, "fn check_%s(self:Self)->bool {keep_%s(%s)==%s}\n", tc.typ, tc.typ, tc.value, tc.value)
		fmt.Fprintf(&calls, "print(item.check_%s())\n", tc.typ)
	}
	producer := declarations.String() + `type Done = void;type Absent = nil
private fn done()->Done {void}
private fn absent()->Absent {nil}
private fn decision(v:Alias_bool)->Alias_bool {v}
interface Actions {` + methods.String() + `
 fn finish(self:Self)->void {saved:()->void:=done;saved();print("continued")}
 fn empty(self:Self)->bool {absent()==nil}
 fn ordinary_false(self:Self)->bool {decision(false) or{raise "false handled as failure"}}
}
struct Item{n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make};impl Actions for Item {}
fn read()->void {item:=make();` + calls.String() + `item.finish();print(item.empty());print(item.ordinary_false())}`
	want := strings.Repeat("true\n", 15) + "continued\ntrue\nfalse\n"
	if got := runJar(t, graalJava(t), compileJar(t, "producer_alias_scalars.able", producerUFCSProgram(producer, consumer, "read()"))); got != want {
		t.Fatalf("aliased scalar ABI: %q, want %q", got, want)
	}
}

func TestImportedProducerAliasReplacementChecks(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `type Byte = u8
private fn helper(v:Byte)->Byte {v}
interface Actions {fn getter(self:Self)->(Byte->Byte) {helper};fn direct(self:Self,v:Byte)->Byte {helper(v)}}
struct Item{n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make};impl Actions for Item {}
fn read()->void {
 item:=make();saved:=item.getter();print(saved(255_u8)==255_u8)
 p:=dyn.package("ufcs.private.owner") or{e=>raise e};p.def("private fn helper(v:i8)->i8{v}") or{e=>raise e}
 do {item.getter();print("unexpected value")} rescue {case _:Error=>print("incompatible value")}
 do {item.direct(255_u8);print("unexpected call")} rescue {case _:Error=>print("incompatible call")}
 print(saved(255_u8)==255_u8)
 p.def("private fn helper(v:Byte)->Byte{v-1_u8}") or{e=>raise e}
 print(item.getter()(255_u8)==254_u8);print(item.direct(255_u8)==254_u8)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "producer_alias_replacement.able", producerUFCSProgram(producer, consumer, "read()"))); got != "true\nincompatible value\nincompatible call\ntrue\ntrue\ntrue\n" {
		t.Fatalf("aliased replacement boundary: %q", got)
	}
}

func TestImportedProducerUnusedNominalHelperStaysUnavailable(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `struct Box{n:i64};type Hidden=Box
private fn helper(v:Hidden)->i64 {v.n}
interface Actions {fn keep(self:Self,helper:i64)->i64 {helper}}
struct Item{n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make};impl Actions for Item {}
fn read()->void {print(make().keep(7_i64))}`
	if got := runJar(t, graalJava(t), compileJar(t, "producer_unused_nominal.able", producerUFCSProgram(producer, consumer, "read()"))); got != "7\n" {
		t.Fatalf("unused nominal signature blocked a valid default: %q", got)
	}
}

func TestImportedProducerNonScalarAliasCannotCaptureConsumerHelper(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `struct Box{n:i64};type Hidden=Box
private fn helper(v:Hidden)->i64 {v.n}
interface Actions {fn direct(self:Self)->i64 {helper(Box{n:7_i64})}}
struct Item{n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make,Box}
fn helper(v:Box)->i64 {print("wrong consumer");999_i64}
impl Actions for Item {};fn read()->void {print(make().direct())}`
	source := producerUFCSProgram(producer, consumer, "read()")
	source = strings.Replace(source, "fn main()->void {", "fn install()->void {", 1) + `
fn main()->void {do {install();print("unexpected success")} rescue {case error=>print(error)}}`
	got := runJar(t, graalJava(t), compileJar(t, "producer_alias_reserved.able", source))
	if !strings.Contains(got, "unavailable producer binding helper") || strings.Contains(got, "wrong consumer") || strings.Contains(got, "unexpected success") {
		t.Fatalf("unsupported producer alias escaped its scope: %q", got)
	}
}

func TestImportedProducerAliasIndependentTask(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `import able.kernel.{Channel}
type Count = i64;type Identity T = T
gate:Channel i64:=Channel.new(0)
private fn wait(value:Identity Count)->Count {gate.receive() or{e=>raise e};value}
interface Actions {fn task(self:Self)->Future i64 {spawn (7_i64).wait()}}
struct Item{n:i64};fn make()->Item {Item{n:0_i64}}
fn release()->void {gate.send(3_i64);void}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make,release};impl Actions for Item {}
fn read()->void {job:=make().task();release();print(job.value())}`
	runSingleCarrier(t, "producer_alias_task", producerUFCSProgram(producer, consumer, "read()"), "7\n")
}

func TestImportedProducerAliasSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_55_dynamic_producer_alias_signatures/main.able", "initialized\n10\n10\n10\n10\n21\n21\n21\n")
}
