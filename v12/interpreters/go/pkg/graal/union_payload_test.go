package graal

import "testing"

func TestUnionPayloadIdentityTruthAndAliasing(t *testing.T) {
	source := `struct Cell {value:i64}
union Value = i32 | i64 | f32 | f64 | bool | String | nil | i128 | char | Cell
union Small = i64 | bool
union Larger = String | bool | i64
fn label(value:Value)->String {
 value match {
  case _:i32=>"i32",case _:i64=>"i64",case _:f32=>"f32",case _:f64=>"f64",
  case _:bool=>"bool",case _:String=>"String",case nil=>"nil",case _:i128=>"i128",
  case _:char=>"char",case Cell {value}=>` + "`" + `${value}` + "`" + `
 }
}
fn truth(value:Value)->bool {if value {true} else {false}}
fn larger(value:Small)->Larger {value}
fn show(value:Larger)->String {` + "`" + `${value}` + "`" + `}
fn main() {
 print(label(7_i32));print(label(7_i64));print(label(1.5_f32));print(label(1.5_f64))
 print(label(false));print(label("hello"));print(label(nil));print(label(18446744073709551616_i128));print(label('x'))
 cell:=Cell {value:4_i64};wrapped:Value:=cell;cell.value=9_i64;print(label(wrapped))
 print(truth(false));print(truth(true));print(truth(nil));print(truth(0_i64));print(truth(""))
 print(show(larger(12_i64)));print(show(larger(false)))
 saved:Value:=17_i64;print(label((spawn {saved}).value()!!))
}`
	// Numeric widths must remain distinct even when their JVM carriers match.
	// The mutable Cell must retain identity through the union and the spawn.
	want := "i32\ni64\nf32\nf64\nbool\nString\nnil\ni128\nchar\n9\nfalse\ntrue\nfalse\ntrue\ntrue\n12\nfalse\ni64\n"
	if got := runJar(t, graalJava(t), compileJar(t, "union_payload_identity.able", source)); got != want {
		t.Fatalf("union payloads: %q, want %q", got, want)
	}
}
