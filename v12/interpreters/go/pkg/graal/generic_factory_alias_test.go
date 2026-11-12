package graal

import "testing"

const factoryAliasDefinitions = `struct Pair A B {left:A,right:B}
methods Pair A B {
 fn create(left:A,right:B)->Self {Pair {left:left,right:right}}
}
type Flipped A B = Pair B A;
type ByteFirst T = Pair u8 T;
type Phantom T = Pair u8 i64;
struct Crate T {value:T}
methods Crate T {fn from(value:T,extra:?T)->Self {Crate {value:value}}}
`

func TestGenericFactoryAliasesRetainArgumentOrderAndFixedTypes(t *testing.T) {
	source := factoryAliasDefinitions + `fn main() {
 flipped:Flipped u8 i64:=Flipped.create(7_i64,255);print(flipped.left);print(flipped.right)
 explicit:=Flipped.create<u8,i64>(8_i64,254_u8);print(explicit.left);print(explicit.right)
 fixed:ByteFirst i64:=ByteFirst.create(253,9_i64);print(fixed.left);print(fixed.right)
 phantom:=Phantom.create<String>(252_u8,10_i64);print(phantom.left);print(phantom.right)
 tail:=Crate.from(11_i64);print(tail.value)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "factory_aliases.able", source)); got != "7\n255\n8\n254\n253\n9\n252\n10\n11\n" {
		t.Fatalf("alias factories: %q", got)
	}
}

func TestGenericFactoryAliasRejectsFixedArgumentConflict(t *testing.T) {
	source := factoryAliasDefinitions + `fn invalid()->ByteFirst i64 {ByteFirst.create(1_i64,2_i64)};fn main() {}`
	if _, err := compileSource("factory_alias_conflict.able", []byte(source)); err == nil {
		t.Fatal("a fixed u8 alias argument accepted a concrete i64")
	}
}
