package graal

import "testing"

const structFieldContextSource = `struct Packet {data:Array u8,apply:(i64)->i64}
struct Pair {Array i64,Array bool}
struct Box T {value:T}
fn empty()->Box (Array u8) {Box {value:Array.new()}}
fn make()->Packet {Packet {data:Array.new(),apply:{value=>value+1_i64}}}
fn collected()->Packet {values:=Array.new();values.push(98_u8);Packet {data:values,apply:{n=>n}}}
fn main() {
 packet:=make();packet.data.push(97_u8);print(packet.data[0]);print(packet.apply(7_i64))
 pair:=Pair {Array.new(),Array.new()};print(pair.0.len());print(pair.1.len())
 print(empty().value.len());copy:=Packet {...packet,data:Array.new()};print(copy.data.len());print(packet.data.len());print(collected().data[0])
}`

func TestStructFieldsSupplyContextDuringScanning(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "struct_field_context.able", structFieldContextSource)); got != "97\n8\n0\n0\n0\n0\n1\n98\n" {
		t.Fatalf("struct field context: %q", got)
	}
}
