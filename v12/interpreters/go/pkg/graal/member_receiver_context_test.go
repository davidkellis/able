package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestChainedGenericFactoryReceiverContext(t *testing.T) {
	source := `struct Unrelated T {item:T}
methods Unrelated T {fn push(self:Self,value:T)->Self {self}}
struct Chain T {items:Array T}
methods Chain T {
 fn empty()->Self {Chain {items:[]}}
 fn push(self:Self,value:T)->Self {self.items.push(value);self}
 fn map<U>(self:Self,apply:T->U)->Chain U {
  values:Array U:=[];for item in self.items {values.push(apply(item))};Chain {items:values}
 }
}
fn main() {
 values:=Chain.empty().push(3).push(4);print((values.items[0] or {err=>raise err})+(values.items[1] or {err=>raise err}))
 wide:=Chain.empty().push(7_i64);print((wide.items[0] or {err=>raise err}))
 mapped:Chain u8:=wide.map({n=>255});print((mapped.items[0] or {err=>raise err}))
}`
	body, err := compileSource("chain.able", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "chain.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "7\n7\n255\n" {
		t.Fatalf("chained factories: %q", got)
	}
}

func TestChainedFactoryKeepsConcreteArguments(t *testing.T) {
	source := `struct Chain T {value:?T}
methods Chain T {
 fn empty()->Self {Chain {value:nil}}
 fn push(self:Self,value:T)->Self {Chain {value:value}}
}
fn invalid()->Chain u8 {Chain.empty().push(1_i64)}
fn main() {}`
	if _, err := compileSource("concrete_chain.able", []byte(source)); err == nil {
		t.Fatal("a concrete i64 receiver was narrowed to the result context")
	}
}
