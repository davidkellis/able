package graal

import "testing"

func TestPrimitiveChannelStoragePreservesWidthsAndReferencePayloads(t *testing.T) {
	source := `struct Box {value:i32}
fn main() {
 signed:Channel i8:=Channel.new(1)
 signed.send(-128_i8)
 print(signed.receive() match {case v:i8=>v == -128_i8,case _=>false})
 unsigned:Channel u64:=Channel.new(1)
 unsigned.send(18446744073709551615_u64)
 print(unsigned.receive() match {case v:u64=>v == 18446744073709551615_u64,case _=>false})
 character:Channel char:=Channel.new(1)
 character.send('𝄞')
 print(character.receive() match {case v:char=>v == '𝄞',case _=>false})
 floating:Channel f64:=Channel.new(1)
 floating.send(2.5_f64)
 print((floating.receive() or {0.0_f64}) == 2.5_f64)
 nominal:Channel Box:=Channel.new(1)
 box:=Box {value:7_i32}
 nominal.send(box);box.value=9_i32
 received:=nominal.receive() or {Box {value:0_i32}}
 print(received.value == 9_i32)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "channel_storage.able", source)); got != "true\ntrue\ntrue\ntrue\ntrue\n" {
		t.Fatalf("primitive/reference channel storage: %q", got)
	}
}

func TestChannelSendUsesOrdinaryOptionalAndInterfaceCoercions(t *testing.T) {
	source := `interface Read {fn read(self:Self)->i32}
struct Box {value:i32}
impl Read for Box {fn read(self:Self)->i32 {self.value}}
fn main() {
 optional:Channel (?i64):=Channel.new(2)
 optional.send(nil);optional.send(7_i64)
 print((optional.receive() or {-1_i64}) == -1_i64)
 print((optional.receive() or {-1_i64}) == 7_i64)
 values:Channel Read:=Channel.new(1)
 values.send(Box {value:9_i32})
 received:=values.receive() or {raise "closed"}
 print(received.read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "channel_send_coercion.able", source)); got != "true\ntrue\n9\n" {
		t.Fatalf("channel payload coercion: %q", got)
	}
}
