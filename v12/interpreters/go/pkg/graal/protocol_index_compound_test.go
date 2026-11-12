package graal

import "testing"

func TestIndexCompoundSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_index_compound_results/main.able",
		"rhs\nreceiver\nkey\nget\nadd\nset\n100\n10\n11\nrhs\nreceiver\nkey\nget\n200\n17\n18\n7\nrhs\nreceiver\nkey\nget\n200\n18\n19\n7\nrhs\nreceiver\nkey\nget\nadd\nset\n300\n-2\n7\n")
}

func TestIndexCompoundContextualKeysAndGenericSpecializations(t *testing.T) {
	source := `interface Index Key Value {fn get(self:Self,key:Key)->!Value}
interface IndexMut Key Value {fn set(self:Self,key:Key,value:Value)->!void}
struct Tiny {value:u8}
impl Index u8 u8 for Tiny {fn get(self:Self,key:u8)->!u8 {self.value}}
impl IndexMut u8 u8 for Tiny {fn set(self:Self,key:u8,value:u8)->!void {self.value=value;return void}}
struct Functional {value:i32}
impl Index ((i32)->i32) i32 for Functional {fn get(self:Self,key:(i32)->i32)->!i32 {key(self.value)}}
impl IndexMut ((i32)->i32) i32 for Functional {fn set(self:Self,key:(i32)->i32,value:i32)->!void {self.value=value;return void}}
struct Cell {value:i32}
impl Index i32 i32 for Cell {fn get(self:Self,key:i32)->!i32 {self.value}}
impl IndexMut i32 i32 for Cell {fn set(self:Self,key:i32,value:i32)->!void {self.value=value;return void}}
fn update<T>(value:T) {value[0]+=1}
fn main(){
 tiny:=Tiny {value:7_u8};print(tiny[255]+=1)
 callback:=Functional {value:3};print(callback[{x=>x+1}]+=2)
 array:=[10];cell:=Cell {value:20}
 print(update(array));print(update(cell));print(update(array));print(update(cell))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "compound_key_context.able", source)); got != "8\n6\n11\n21\n12\n22\n" {
		t.Fatalf("compound key contexts: %q", got)
	}
}

func TestIndexCompoundOperatorSuppliesCallableRHSContext(t *testing.T) {
	source := `interface Index Key Value {fn get(self:Self,key:Key)->!Value}
interface IndexMut Key Value {fn set(self:Self,key:Key,value:Value)->!void}
interface Add Rhs Output {fn add(self:Self,rhs:Rhs)->Output}
struct Accumulator {value:i32}
impl Add ((i32)->i32) Accumulator for Accumulator {
 fn add(self:Self,rhs:(i32)->i32)->Accumulator {Accumulator {value:rhs(self.value)}}
}
struct Cell {value:Accumulator}
impl Index i32 Accumulator for Cell {fn get(self:Self,key:i32)->!Accumulator {self.value}}
impl IndexMut i32 Accumulator for Cell {fn set(self:Self,key:i32,value:Accumulator)->!void {self.value=value;return void}}
fn main(){cell:=Cell {value:Accumulator {value:3}}
 result:=(cell[0]+={x=>x+2})
 result match {case value:Accumulator=>print(value.value),case _=>print("bad")}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "compound_rhs_context.able", source)); got != "5\n" {
		t.Fatalf("compound callable RHS: %q", got)
	}
}
