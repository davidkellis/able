package graal

import (
	"strings"
	"testing"
)

func TestIndexReadsUseTypedProtocolsAndCapturedViews(t *testing.T) {
	source := `interface Index Key Value {fn get(self:Self,key:Key)->!Value}
struct Problem {code:i32}
impl Error for Problem {fn message(self:Self)->String {"missing"};fn cause(self:Self)->?Error {nil}}
struct Box {value:i64}
impl Index u8 i64 for Box {fn get(self:Self,key:u8)->!i64 {
 if key==255 {return Problem {code:17}}
 self.value+(key as i64)
}}
fn next(value:Index u8 i64)->!i64 {value[2]! + 1}
fn main() {
 b:=Box {value:7};view:Index u8 i64 := b
 print(b[3]);print(view[4]);print(next(view))
 print(b[255] match {case _:Error=>true,case _=>false});print(b[255] or {99_i64})
 b[255] match {case p:Problem=>print(p.code),case _=>print("bad")}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "index_protocol.able", source)); got != "10\n11\n10\ntrue\n99\n17\n" {
		t.Fatalf("index protocol: %q", got)
	}
}

func TestIndexReadEvaluatesReceiverAndKeyOnce(t *testing.T) {
	source := `interface Index Key Value {fn get(self:Self,key:Key)->!Value}
struct Box {value:i32}
impl Index i32 i32 for Box {fn get(self:Self,key:i32)->!i32 {print("get");self.value+=key;self.value}}
fn receiver(value:Box)->Box {print("object");value}
fn key()->i32 {print("key");2}
fn main() {b:=Box {value:3};print(receiver(b)[key()]);print(b.value)}`
	if got := runJar(t, graalJava(t), compileJar(t, "index_order.able", source)); got != "object\nkey\nget\n5\n5\n" {
		t.Fatalf("index evaluation: %q", got)
	}
}

func TestIndexKeysReceiveCallableContext(t *testing.T) {
	source := `interface Index Key Value {fn get(self:Self,key:Key)->!Value}
struct Box {value:i32}
impl Index ((i32)->i32) i32 for Box {fn get(self:Self,key:(i32)->i32)->!i32 {key(self.value)}}
fn main() {b:=Box {value:4};offset:=3;print(b[{x=>x+offset}]);print(b[(@1*2)])}`
	if got := runJar(t, graalJava(t), compileJar(t, "index_callable_key.able", source)); got != "7\n8\n" {
		t.Fatalf("callable index: %q", got)
	}
}

func TestIndexRequiresScopedProtocolAndResultContract(t *testing.T) {
	for _, definition := range []string{
		`fn get(value:Box,key:i32)->!i32 {key}`,
		`methods Box {fn get(self:Self,key:i32)->!i32 {key}}`,
		`Named = impl Index i32 i32 for Box {fn get(self:Self,key:i32)->!i32 {key}}`,
	} {
		source := `interface Index Key Value {fn get(self:Self,key:Key)->!Value};struct Box {}
` + definition + "\n" + `fn main() {b:=Box {};print(b[1])}`
		if _, err := compileSource("invalid_index.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "Index") {
			t.Fatalf("invalid index protocol: %v", err)
		}
	}
	if _, err := compileSource("invalid_index_result.able", []byte(`interface Index {fn get(self:Self,key:i32)->i32};struct Box {};impl Index for Box {fn get(self:Self,key:i32)->i32 {key}};fn main() {b:=Box {};print(b[1])}`)); err == nil || !strings.Contains(err.Error(), "!Value") {
		t.Fatalf("invalid index result: %v", err)
	}
}

func TestIndexMutationStatementsRespectSetterFailure(t *testing.T) {
	source := `interface Index Key Value {fn get(self:Self,key:Key)->!Value}
interface IndexMut Key Value {fn set(self:Self,key:Key,value:Value)->!void}
struct Problem {}
impl Error for Problem {fn message(self:Self)->String {"denied"};fn cause(self:Self)->?Error {nil}}
struct Box {value:i32}
impl Index i32 i32 for Box {fn get(self:Self,key:i32)->!i32 {self.value}}
impl IndexMut i32 i32 for Box {fn set(self:Self,key:i32,value:i32)->!void {if key==255 {return Problem {}};self.value=value+key;return void}}
fn main() {b:=Box {value:3};(b[255]=10) or {};print(b[0]);b[2]=10;print(b[0])}`
	if got := runJar(t, graalJava(t), compileJar(t, "index_write_statement.able", source)); got != "3\n12\n" {
		t.Fatalf("index mutation: %q", got)
	}
}
